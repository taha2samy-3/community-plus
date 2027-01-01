package collectorfleet

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testCipher(t *testing.T) *SecretCipher {
	t.Helper()
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	c, err := NewSecretCipher(key)
	require.NoError(t, err)
	return c
}

func TestSecretCipher_RoundTripAndTamperDetection(t *testing.T) {
	c1 := testCipher(t)
	c2 := testCipher(t)

	enc, err := c1.Encrypt("s3cr3t-token")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(enc, "k1:"))
	assert.NotContains(t, enc, "s3cr3t-token")

	dec, err := c1.Decrypt(enc)
	require.NoError(t, err)
	assert.Equal(t, "s3cr3t-token", dec)

	_, err = c2.Decrypt(enc)
	assert.Error(t, err)

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, "k1:"))
	require.NoError(t, err)
	raw[len(raw)-1] ^= 0xff
	_, err = c1.Decrypt("k1:" + base64.StdEncoding.EncodeToString(raw))
	assert.Error(t, err)

	var nilCipher *SecretCipher
	_, err = nilCipher.Encrypt("x")
	assert.Error(t, err)
}

func TestSecretCipherFromEnv_Base64AndFile(t *testing.T) {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	require.NoError(t, err)
	t.Setenv(EnvSecretsKey, base64.StdEncoding.EncodeToString(key))
	c, err := NewSecretCipherFromEnv()
	require.NoError(t, err)
	require.NotNil(t, c)
	enc, err := c.Encrypt("hello")
	require.NoError(t, err)
	dec, err := c.Decrypt(enc)
	require.NoError(t, err)
	assert.Equal(t, "hello", dec)
}

func TestUISecrets_EncryptedNeverReturnedAndScopedPerCluster(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	clusterA, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "cluster-a"})
	require.NoError(t, err)
	clusterB, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "cluster-b"})
	require.NoError(t, err)

	secA, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "pay-token",
		Kind:  "ui",
		Value: "top-secret-a",
	})
	require.NoError(t, err)
	assert.True(t, secA.HasValue)
	secAJSON, _ := json.Marshal(secA)
	assert.NotContains(t, string(secAJSON), "top-secret-a")

	_, err = svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "other-token",
		Kind:  "ui",
		Value: "top-secret-b",
	})
	require.NoError(t, err)

	enabled := true
	disabled := false
	srcA, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:    "prometheus",
		Name:    "payments",
		Enabled: &enabled,
		Spec: collectorfleettypes.SourceSpec{
			Targets:    []string{"payments:9090"},
			AuthKind:   "bearer",
			SecretName: "pay-token",
		},
		ClusterIDs: []string{clusterA.ID.StringValue()},
	})
	require.NoError(t, err)
	assert.Contains(t, srcA.YAML, "credentials_file: /etc/signoz-secrets/pay-token")
	assert.NotContains(t, srcA.YAML, "top-secret-a")

	_, err = svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:    "prometheus",
		Name:    "disabled-job",
		Enabled: &disabled,
		Spec: collectorfleettypes.SourceSpec{
			Targets:    []string{"other:9090"},
			AuthKind:   "bearer",
			SecretName: "other-token",
		},
		ClusterIDs: []string{clusterA.ID.StringValue()},
	})
	require.NoError(t, err)

	// Deleting a secret in use fails with conflict.
	err = svc.DeleteSecret(ctx, orgA, secA.ID)
	assert.True(t, errors.Ast(err, errors.TypeAlreadyExists))

	bundleA, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Empty(t, bundleA.Secrets, "nothing is applied yet")
	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", clusterA.ID)
	require.NoError(t, err)

	// Cluster A receives only pay-token; disabled-job's other-token is excluded.
	bundleA, err = svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"pay-token": "top-secret-a"}, bundleA.Secrets)

	// Cluster B has no sources, so it receives zero secrets.
	bundleB, err := svc.FetchClusterSecrets(ctx, "Bearer "+clusterB.Token)
	require.NoError(t, err)
	assert.Empty(t, bundleB.Secrets)

	// Replace updates encrypted value without ever returning it.
	replaced, err := svc.ReplaceSecret(ctx, orgA, secA.ID, &collectorfleettypes.UpdatableSecret{Value: "rotated-secret-a"})
	require.NoError(t, err)
	replacedJSON, _ := json.Marshal(replaced)
	assert.NotContains(t, string(replacedJSON), "rotated-secret-a")

	bundleA, err = svc.FetchClusterSecrets(ctx, "Bearer "+clusterA.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"pay-token": "rotated-secret-a"}, bundleA.Secrets)

	// Cluster secret HTTP endpoint refuses wrong token and sets Cache-Control: no-store.
	rrBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets", bytes.NewReader(nil))
	reqBad.Header.Set("Authorization", "Bearer bad")
	h.FetchClusterSecrets(rrBad, reqBad)
	assert.Equal(t, http.StatusUnauthorized, rrBad.Code)

	rrOK := httptest.NewRecorder()
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets", nil)
	reqOK.Header.Set("Authorization", "Bearer "+clusterA.Token)
	h.FetchClusterSecrets(rrOK, reqOK)
	assert.Equal(t, http.StatusOK, rrOK.Code)
	assert.Equal(t, "no-store", rrOK.Header().Get("Cache-Control"))

	rrTar := httptest.NewRecorder()
	reqTar := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/opamp/secrets?format=tar", nil)
	reqTar.Header.Set("Authorization", "Bearer "+clusterA.Token)
	h.FetchClusterSecrets(rrTar, reqTar)
	archive := tar.NewReader(rrTar.Body)
	header, err := archive.Next()
	require.NoError(t, err)
	assert.Equal(t, "pay-token", header.Name)
	content, err := io.ReadAll(archive)
	require.NoError(t, err)
	assert.Equal(t, "rotated-secret-a", string(content))
	_, err = archive.Next()
	assert.ErrorIs(t, err, io.EOF)
}

func TestClusterView_ShowsUnappliedChanges(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	created, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	unapplied := func() bool {
		clusters, err := svc.ListClusters(ctx, orgA)
		require.NoError(t, err)
		return clusters[0].UnappliedChanges
	}
	assert.True(t, unapplied(), "a new cluster has no settings yet")

	_, err = svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       "prometheus",
		Name:       "payments",
		Spec:       collectorfleettypes.SourceSpec{Targets: []string{"payments:9090"}},
		ClusterIDs: []string{created.ID.StringValue()},
	})
	require.NoError(t, err)
	assert.True(t, unapplied())

	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", created.ID)
	require.NoError(t, err)
	assert.False(t, unapplied())

	_, err = svc.UpdateCluster(ctx, orgA, created.ID, &collectorfleettypes.UpdatableCluster{Name: "prod", Labels: map[string]string{"region": "eu"}})
	require.NoError(t, err)
	assert.True(t, unapplied())

	saved, err := svc.GetCluster(ctx, orgA, created.ID)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"region": "eu"}, saved.Labels)
}

func TestSecrets_FollowTheDeployedConfig(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))
	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	secret := func(name, file, value string) *collectorfleettypes.GettableSecret {
		sec, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: name, Kind: "ui", FileName: file, Value: value})
		require.NoError(t, err)
		return sec
	}
	fetch := func() map[string]string {
		bundle, err := svc.FetchClusterSecrets(ctx, "Bearer "+cluster.Token)
		require.NoError(t, err)
		return bundle.Secrets
	}
	first := secret("first", "first.txt", "1")
	secret("second", "second.txt", "2")
	secret("unrelated", "first", "not for this cluster")

	_, err = svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "other", Kind: "ui", FileName: "first.txt", Value: "x"})
	assert.True(t, errors.Ast(err, errors.TypeAlreadyExists), "two secrets cannot share a file")

	bearer := func(name string) collectorfleettypes.SourceSpec {
		return collectorfleettypes.SourceSpec{Targets: []string{"a:9090"}, AuthKind: "bearer", SecretName: name}
	}
	ids := []string{cluster.ID.StringValue()}
	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{Kind: "prometheus", Name: "a", Spec: bearer("first"), ClusterIDs: ids})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"first.txt": "1"}, fetch())

	_, err = svc.UpdateSource(ctx, orgA, src.ID, &collectorfleettypes.UpdatableSource{Name: "a", Spec: bearer("second"), ClusterIDs: ids})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"first.txt": "1"}, fetch(), "the change is not applied yet")
	assert.True(t, errors.Ast(svc.DeleteSecret(ctx, orgA, first.ID), errors.TypeAlreadyExists), "the cluster still runs with it")

	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"second.txt": "2"}, fetch())

	_, err = svc.RestoreClusterVersion(ctx, orgA, "admin", cluster.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"first.txt": "1"}, fetch())

	_, err = svc.RestoreClusterVersion(ctx, orgA, "admin", cluster.ID, 2)
	require.NoError(t, err)
	require.NoError(t, svc.DeleteSecret(ctx, orgA, first.ID))
	_, err = svc.RestoreClusterVersion(ctx, orgA, "admin", cluster.ID, 1)
	assert.ErrorContains(t, err, "first.txt")
}

func TestApply_AtTheSameTimeMakesDistinctVersions(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", cluster.ID)
	require.NoError(t, err)

	const callers = 8
	results := make(chan error, callers)
	for range callers {
		go func() {
			_, err := svc.RestoreClusterVersion(ctx, orgA, "admin", cluster.ID, 1)
			results <- err
		}()
	}
	for range callers {
		assert.NoError(t, <-results)
	}
	versions, err := svc.ListClusterVersions(ctx, orgA, cluster.ID)
	require.NoError(t, err)
	assert.Len(t, versions, callers+1)
}

func makeTSResp(series []*qbtypes.TimeSeries) *qbtypes.QueryRangeResponse {
	return &qbtypes.QueryRangeResponse{
		Type: qbtypes.RequestTypeTimeSeries,
		Data: qbtypes.QueryData{
			Results: []any{
				&qbtypes.TimeSeriesData{
					QueryName:    "A",
					Aggregations: []*qbtypes.AggregationBucket{{Index: 0, Series: series}},
				},
			},
		},
	}
}

func promLabel(k, v string) *qbtypes.Label {
	return &qbtypes.Label{Key: telemetrytypes.TelemetryFieldKey{Name: k}, Value: v}
}

func TestGetSourceStatus_LiveMetricsAndDownAndEmpty(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind: "prometheus",
		Name: "payments",
		Spec: collectorfleettypes.SourceSpec{Targets: []string{"payments:9090"}},
	})
	require.NoError(t, err)

	nowMs := time.Now().UTC().UnixMilli()
	mockQ := &queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			expr := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			assert.Contains(t, expr, `"service.instance.id"="payments:9090"`)
			switch {
			case strings.HasPrefix(expr, "up{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("service.instance.id", "payments:9090"), promLabel("service.name", "renamed-by-pipeline")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
				}}), nil
			case strings.HasPrefix(expr, "scrape_duration_seconds{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("service.instance.id", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 0.042}},
				}}), nil
			case strings.HasPrefix(expr, "scrape_samples_scraped{"):
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("service.instance.id", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 420}},
				}}), nil
			default:
				return makeTSResp([]*qbtypes.TimeSeries{
					{
						Labels: []*qbtypes.Label{promLabel("__name__", "up"), promLabel("service.instance.id", "payments:9090")},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 1}},
					},
					{
						Labels: []*qbtypes.Label{promLabel("__name__", "http_requests_total"), promLabel("service.instance.id", "payments:9090"), promLabel("method", "GET")},
						Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 152}},
					},
				}), nil
			}
		},
	}
	svc.SetQuerier(mockQ)

	status, err := svc.GetSourceStatus(ctx, orgA, src.ID, "15m", "")
	require.NoError(t, err)
	assert.True(t, status.ReceivingData)
	assert.Equal(t, 1, status.TargetsUp)
	assert.Equal(t, 1, status.TargetsTotal)
	require.Len(t, status.Targets, 1)
	assert.Equal(t, collectorfleettypes.TargetStateUp, status.Targets[0].State)
	assert.Equal(t, float64(420), *status.Targets[0].SamplesScraped)
	assert.InDelta(t, 0.042, *status.Targets[0].ScrapeDurationSeconds, 0.0001)
	require.Len(t, status.SampleMetrics, 1)
	assert.Equal(t, "http_requests_total", status.SampleMetrics[0].Name)
	assert.Equal(t, float64(152), status.SampleMetrics[0].Value)

	// Invalid window is rejected.
	_, err = svc.GetSourceStatus(ctx, orgA, src.ID, "99y", "")
	assert.Error(t, err)

	// Down target returns receivingData=false and state=down.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			expr := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			if strings.HasPrefix(expr, "up{") {
				return makeTSResp([]*qbtypes.TimeSeries{{
					Labels: []*qbtypes.Label{promLabel("service.instance.id", "payments:9090")},
					Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 0}},
				}}), nil
			}
			return makeTSResp(nil), nil
		},
	})
	downStatus, err := svc.GetSourceStatus(ctx, orgA, src.ID, "1h", "")
	require.NoError(t, err)
	assert.False(t, downStatus.ReceivingData)
	assert.Equal(t, 0, downStatus.TargetsUp)
	assert.Equal(t, collectorfleettypes.TargetStateDown, downStatus.Targets[0].State)

	// Empty query result returns empty targets and receivingData=false.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, _ *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			return makeTSResp(nil), nil
		},
	})
	emptyStatus, err := svc.GetSourceStatus(ctx, orgA, src.ID, "6h", "")
	require.NoError(t, err)
	assert.False(t, emptyStatus.ReceivingData)
	assert.Empty(t, emptyStatus.Targets)
	assert.Empty(t, emptyStatus.SampleMetrics)
}

func TestDatabaseCAFile_TrackedInSecretsAndDelivered(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	passSec, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "pg-pass", Kind: "ui", Value: "pw"})
	require.NoError(t, err)
	caSec, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{Name: "pg-ca", Kind: "ui", FileName: "pg-ca.pem", Value: "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"})
	require.NoError(t, err)

	_, err = svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       "postgresql",
		Name:       "orders-db",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:            []string{"db-primary:5432"},
			Username:           "metrics",
			SecretName:         passSec.Name,
			TLS:                true,
			CAFile:             caSec.FilePath,
			InsecureSkipVerify: true,
			Labels:             map[string]string{"db.cluster.name": "orders"},
		},
	})
	require.NoError(t, err)

	secrets, err := svc.ListSecrets(ctx, orgA)
	require.NoError(t, err)
	byName := map[string][]string{}
	for _, s := range secrets {
		byName[s.Name] = s.UsedBy
	}
	assert.Equal(t, []string{"orders-db"}, byName["pg-pass"])
	assert.Equal(t, []string{"orders-db"}, byName["pg-ca"])
	assert.True(t, errors.Ast(svc.DeleteSecret(ctx, orgA, caSec.ID), errors.TypeAlreadyExists))

	_, err = svc.ApplyClusterConfig(ctx, orgA, "admin", cluster.ID)
	require.NoError(t, err)

	bundle, err := svc.FetchClusterSecrets(ctx, "Bearer "+cluster.Token)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"pg-pass":   "pw",
		"pg-ca.pem": "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
	}, bundle.Secrets)
}
