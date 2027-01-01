package collectorfleet

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingAuditor struct {
	mu     sync.Mutex
	events []audittypes.AuditEvent
}

var _ auditor.Auditor = (*recordingAuditor)(nil)

func (r *recordingAuditor) Start(context.Context) error { return nil }
func (r *recordingAuditor) Stop(context.Context) error  { return nil }
func (r *recordingAuditor) Healthy() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
func (r *recordingAuditor) Audit(_ context.Context, ev audittypes.AuditEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, ev)
}
func (r *recordingAuditor) list() []audittypes.AuditEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]audittypes.AuditEvent, len(r.events))
	copy(out, r.events)
	return out
}

func authedReq(method, path string, orgID, userID valuer.UUID, body any, vars map[string]string) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req = req.WithContext(authtypes.NewContextWithClaims(req.Context(), authtypes.Claims{
		UserID:    userID.StringValue(),
		Email:     "admin@example.com",
		OrgID:     orgID.StringValue(),
		Principal: authtypes.PrincipalUser,
	}))
	if len(vars) > 0 {
		req = mux.SetURLVars(req, vars)
	}
	return req
}

func TestCollectorFleetAudit_MutationsAndNoSecretLeak(t *testing.T) {
	svc, _, orgA, _ := newTestFleet(t)
	cipher, err := NewSecretCipher(bytes.Repeat([]byte{0x42}, 32))
	require.NoError(t, err)
	svc.SetSecretCipher(cipher)

	rec := &recordingAuditor{}
	svc.SetAuditor(rec)
	h := NewHandlerWithAuditor(svc, rec)
	userID := valuer.GenerateUUID()

	// 1. Create cluster
	rr := httptest.NewRecorder()
	h.CreateCluster(rr, authedReq(http.MethodPost, "/api/v1/collectors/clusters", orgA, userID, collectorfleettypes.PostableCluster{
		Name:         "prod-eu",
		DataEndpoint: "https://ingest.example.com:4318",
	}, nil))
	require.Equal(t, http.StatusCreated, rr.Code)

	var createdCluster struct {
		Data collectorfleettypes.GettableClusterWithToken `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &createdCluster))
	require.NotEmpty(t, createdCluster.Data.Token)

	// 2. Rotate cluster token
	rr = httptest.NewRecorder()
	h.RotateClusterToken(rr, authedReq(http.MethodPost, "/api/v1/collectors/clusters/"+createdCluster.Data.ID.StringValue()+"/token", orgA, userID, nil, map[string]string{"id": createdCluster.Data.ID.StringValue()}))
	require.Equal(t, http.StatusOK, rr.Code)

	var rotatedCluster struct {
		Data collectorfleettypes.GettableClusterWithToken `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &rotatedCluster))
	require.NotEmpty(t, rotatedCluster.Data.Token)

	// 3. Create + replace + delete secret (never log secret plaintext)
	secretPlaintext := "super-secret-db-password-99999"
	rr = httptest.NewRecorder()
	h.CreateSecret(rr, authedReq(http.MethodPost, "/api/v1/collectors/secrets", orgA, userID, collectorfleettypes.PostableSecret{
		Name:  "db_pass",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: secretPlaintext,
	}, nil))
	require.Equal(t, http.StatusCreated, rr.Code)

	var createdSecret struct {
		Data collectorfleettypes.GettableSecret `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &createdSecret))

	newPlaintext := "rotated-secret-password-88888"
	rr = httptest.NewRecorder()
	h.ReplaceSecret(rr, authedReq(http.MethodPut, "/api/v1/collectors/secrets/"+createdSecret.Data.ID.StringValue(), orgA, userID, collectorfleettypes.UpdatableSecret{
		Value: newPlaintext,
	}, map[string]string{"id": createdSecret.Data.ID.StringValue()}))
	require.Equal(t, http.StatusOK, rr.Code)

	rr = httptest.NewRecorder()
	h.DeleteSecret(rr, authedReq(http.MethodDelete, "/api/v1/collectors/secrets/"+createdSecret.Data.ID.StringValue(), orgA, userID, nil, map[string]string{"id": createdSecret.Data.ID.StringValue()}))
	require.Equal(t, http.StatusNoContent, rr.Code)

	// 4. Failed source create emits failure event
	rr = httptest.NewRecorder()
	h.CreateSource(rr, authedReq(http.MethodPost, "/api/v1/collectors/sources", orgA, userID, collectorfleettypes.PostableSource{
		Name: "",
	}, nil))
	require.Equal(t, http.StatusBadRequest, rr.Code)

	// 5. Failed OpAMP bearer auth emits access_control failure without leaking token
	badToken := "bad-bearer-token-do-not-leak"
	opampReq := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets", nil)
	opampReq.Header.Set("Authorization", "Bearer "+badToken)
	rr = httptest.NewRecorder()
	h.FetchClusterSecrets(rr, opampReq)
	require.Equal(t, http.StatusUnauthorized, rr.Code)

	// 6. Export valid YAML; dry-run import emits no event, real import emits one.
	exported, err := svc.ExportSettings(t.Context(), orgA, "")
	require.NoError(t, err)

	rr = httptest.NewRecorder()
	h.ImportSettings(rr, authedReq(http.MethodPost, "/api/v1/collectors/settings", orgA, userID, collectorfleettypes.SettingsImportRequest{
		YAML:   exported.YAML,
		DryRun: true,
	}, nil))
	require.Equal(t, http.StatusOK, rr.Code)

	rr = httptest.NewRecorder()
	h.ImportSettings(rr, authedReq(http.MethodPost, "/api/v1/collectors/settings", orgA, userID, collectorfleettypes.SettingsImportRequest{
		YAML:   exported.YAML,
		DryRun: false,
	}, nil))
	require.Equal(t, http.StatusOK, rr.Code)

	events := rec.list()
	require.Len(t, events, 8)

	assert.Equal(t, coretypes.VerbCreate, events[0].AuditAttributes.Action)
	assert.Equal(t, "collector-cluster", events[0].ResourceAttributes.Resource.Kind().String())
	assert.Equal(t, createdCluster.Data.ID.StringValue(), events[0].ResourceAttributes.ResourceID)
	assert.Equal(t, audittypes.OutcomeSuccess, events[0].AuditAttributes.Outcome)

	assert.Equal(t, coretypes.VerbUpdate, events[1].AuditAttributes.Action)
	assert.Equal(t, coretypes.ActionCategoryAccessControl, events[1].AuditAttributes.ActionCategory)

	assert.Equal(t, "collector-secret", events[2].ResourceAttributes.Resource.Kind().String())
	assert.Equal(t, coretypes.ActionCategoryAccessControl, events[2].AuditAttributes.ActionCategory)
	assert.Equal(t, coretypes.VerbUpdate, events[3].AuditAttributes.Action)
	assert.Equal(t, coretypes.VerbDelete, events[4].AuditAttributes.Action)

	assert.Equal(t, "collector-source", events[5].ResourceAttributes.Resource.Kind().String())
	assert.Equal(t, audittypes.OutcomeFailure, events[5].AuditAttributes.Outcome)

	assert.Equal(t, "collector-cluster", events[6].ResourceAttributes.Resource.Kind().String())
	assert.Equal(t, audittypes.OutcomeFailure, events[6].AuditAttributes.Outcome)
	assert.Equal(t, coretypes.ActionCategoryAccessControl, events[6].AuditAttributes.ActionCategory)

	assert.Equal(t, "collector-settings", events[7].ResourceAttributes.Resource.Kind().String())
	assert.Equal(t, audittypes.OutcomeSuccess, events[7].AuditAttributes.Outcome)

	// Ensure no sensitive credential ever appears in any serialized audit event.
	for _, ev := range events {
		raw, err := json.Marshal(ev)
		require.NoError(t, err)
		s := string(raw)
		assert.NotContains(t, s, createdCluster.Data.Token)
		assert.NotContains(t, s, rotatedCluster.Data.Token)
		assert.NotContains(t, s, secretPlaintext)
		assert.NotContains(t, s, newPlaintext)
		assert.NotContains(t, s, badToken)
	}
}
