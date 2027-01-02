package collectorfleet

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCipher(t *testing.T) *SecretCipher {
	t.Helper()
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	cipher, err := NewSecretCipher(key)
	require.NoError(t, err)
	return cipher
}

func TestSnapshots_EncryptedCRUDAndReplay(t *testing.T) {
	svc, h, orgA, orgB := newTestFleet(t)
	cipher := newTestCipher(t)
	svc.SetSecretCipher(cipher)
	rec := &recordingAuditor{}
	svc.SetAuditor(rec)
	h = NewHandlerWithAuditor(svc, rec)

	ctx := t.Context()
	secretPayload := "super-sensitive-sample-payload-abc"
	created, err := svc.CreateSnapshot(ctx, orgA, "admin@example.com", &collectorfleettypes.PostableSnapshot{
		Signal: collectorfleettypes.PipelineSignalLogs,
		Name:   "baseline-logs",
		Samples: []collectorfleettypes.Record{
			{Timestamp: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC), Body: secretPayload, SeverityNumber: 17, SeverityText: "ERROR", Attributes: map[string]any{"env": "prod"}},
			{Timestamp: time.Date(2026, 6, 1, 12, 0, 5, 0, time.UTC), Body: "noise", SeverityNumber: 5, SeverityText: "DEBUG", Attributes: map[string]any{"env": "prod"}},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 2, created.SampleCount)
	assert.Equal(t, "baseline-logs", created.Name)

	// Confirm plaintext is encrypted at rest inside the store.
	rawRow, err := svc.(*service).store.GetSnapshot(ctx, orgA, created.ID)
	require.NoError(t, err)
	assert.NotContains(t, rawRow.Ciphertext, secretPayload)
	assert.NotContains(t, rawRow.Ciphertext, "noise")

	// List returns metadata only.
	list, err := svc.ListSnapshots(ctx, orgA, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, created.ID, list[0].ID)

	// Org isolation.
	otherOrgList, err := svc.ListSnapshots(ctx, orgB, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	assert.Empty(t, otherOrgList)
	_, err = svc.GetSnapshot(ctx, orgB, created.ID)
	assert.Error(t, err)

	// Decrypt round-trip.
	loaded, err := svc.GetSnapshot(ctx, orgA, created.ID)
	require.NoError(t, err)
	require.Len(t, loaded.Samples, 2)
	assert.Equal(t, secretPayload, loaded.Samples[0].Body)

	// Wrong signal rejected on preview.
	_, err = svc.PreviewPipeline(ctx, orgA, collectorfleettypes.PipelineSignalTraces, &collectorfleettypes.PreviewRequest{
		SnapshotID: created.ID.StringValue(),
	})
	assert.ErrorContains(t, err, "logs, not traces")

	// Preview replays encrypted snapshot with search filter.
	previewResp, err := svc.PreviewPipeline(ctx, orgA, collectorfleettypes.PipelineSignalLogs, &collectorfleettypes.PreviewRequest{
		SnapshotID: created.ID.StringValue(),
		Search:     "severity_number >= 13",
		PipelineSpec: collectorfleettypes.PipelineSpec{
			Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepMask, Data: []string{collectorfleettypes.LogDataEmail}}},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceSnapshot, previewResp.SampleSource)
	assert.InDelta(t, 1, previewResp.Total, 0)
	assert.Equal(t, secretPayload, previewResp.Samples[0].Before.Body)

	// Non-admin HTTP caller cannot preview a saved snapshot.
	claims := authtypes.Claims{OrgID: orgA.StringValue(), Email: "viewer@example.com"}
	body, err := json.Marshal(collectorfleettypes.PreviewRequest{SnapshotID: created.ID.StringValue()})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/collectors/preview/logs", bytes.NewReader(body))
	req = req.WithContext(ContextWithIsAdmin(authtypes.NewContextWithClaims(req.Context(), claims), false))
	rw := httptest.NewRecorder()
	h.PreviewPipeline(collectorfleettypes.PipelineSignalLogs, rw, req)
	assert.Equal(t, http.StatusForbidden, rw.Code)

	// Caller without admin context flag must be denied (fail-closed).
	noFlagReq := httptest.NewRequest(http.MethodPost, "/api/v1/collectors/preview/logs", bytes.NewReader(body))
	noFlagReq = noFlagReq.WithContext(authtypes.NewContextWithClaims(noFlagReq.Context(), claims))
	noFlagRW := httptest.NewRecorder()
	h.PreviewPipeline(collectorfleettypes.PipelineSignalLogs, noFlagRW, noFlagReq)
	assert.Equal(t, http.StatusForbidden, noFlagRW.Code)

	// Explicit admin context flag allows previewing a saved snapshot.
	adminReq := httptest.NewRequest(http.MethodPost, "/api/v1/collectors/preview/logs", bytes.NewReader(body))
	adminReq = adminReq.WithContext(ContextWithIsAdmin(authtypes.NewContextWithClaims(adminReq.Context(), claims), true))
	adminRW := httptest.NewRecorder()
	h.PreviewPipeline(collectorfleettypes.PipelineSignalLogs, adminRW, adminReq)
	assert.Equal(t, http.StatusOK, adminRW.Code)

	// Admin HTTP delete emits audit event without leaking payload.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/collectors/snapshots/"+created.ID.StringValue(), nil)
	delReq = mux.SetURLVars(delReq, map[string]string{"id": created.ID.StringValue()})
	delReq = delReq.WithContext(authtypes.NewContextWithClaims(delReq.Context(), claims))
	delRW := httptest.NewRecorder()
	h.DeleteSnapshot(delRW, delReq)
	assert.Equal(t, http.StatusNoContent, delRW.Code)

	events := rec.list()
	require.NotEmpty(t, events)
	assert.Equal(t, "collector-snapshot", events[len(events)-1].ResourceAttributes.Resource.Kind().String())
}

func TestSnapshots_RequiresEncryptionKey(t *testing.T) {
	svc, _, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(nil)

	_, err := svc.CreateSnapshot(t.Context(), orgA, "admin@example.com", &collectorfleettypes.PostableSnapshot{
		Signal:  collectorfleettypes.PipelineSignalLogs,
		Name:    "no-key",
		Samples: []collectorfleettypes.Record{{Body: "hello"}},
	})
	assert.ErrorContains(t, err, EnvSecretsKey)
}
