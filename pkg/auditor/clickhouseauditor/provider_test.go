package clickhouseauditor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/querybuilder"
	"github.com/SigNoz/signoz/pkg/telemetrystore"
	"github.com/SigNoz/signoz/pkg/telemetrystore/telemetrystoretest"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func testAuditEvent(orgID, userID valuer.UUID, ts time.Time) audittypes.AuditEvent {
	req := httptest.NewRequest(http.MethodPost, "https://signoz.local/api/v1/dashboards", nil)
	req.RemoteAddr = "10.0.0.5:41234"
	req.Header.Set("User-Agent", "signoz-test")

	ev := audittypes.NewAuditEventFromHTTPRequest(
		req,
		"/api/v1/dashboards",
		http.StatusCreated,
		oteltrace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		oteltrace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		coretypes.VerbCreate,
		coretypes.ActionCategoryConfigurationChange,
		authtypes.Claims{
			UserID:    userID.StringValue(),
			Email:     "admin@example.com",
			OrgID:     orgID.StringValue(),
			Principal: authtypes.PrincipalUser,
		},
		audittypes.NewResourceAttributes(coretypes.ResourceMetaResourceDashboard, "dash-42"),
		audittypes.TargetAttributes{},
		"",
	)
	ev.Timestamp = ts
	return ev
}

func TestNew_RequiresTelemetryStore(t *testing.T) {
	cfg := auditor.Config{BufferSize: 10, BatchSize: 5, FlushInterval: time.Second}
	_, err := New(context.Background(), instrumentationtest.New().ToProviderSettings(), cfg, nil)
	require.Error(t, err)
}

func TestEncodeEvent_MatchesAuditSchema(t *testing.T) {
	orgID := valuer.GenerateUUID()
	userID := valuer.GenerateUUID()
	ts := time.Date(2026, 6, 15, 10, 47, 12, 123456000, time.UTC)

	p := &provider{serviceVersion: "0.158.0-plus"}
	scopeJSON, err := marshalJSON(map[string]any{
		"name":       auditScopeName,
		"version":    p.serviceVersion,
		"attributes": map[string]any{},
	})
	require.NoError(t, err)

	row, res, err := p.encodeEvent(testAuditEvent(orgID, userID, ts), scopeJSON)
	require.NoError(t, err)

	expectedBucket := uint64(ts.Unix()) - (uint64(ts.Unix()) % querybuilder.BucketAdjustment)
	assert.Equal(t, expectedBucket, row.tsBucketStart)
	assert.Equal(t, expectedBucket, res.bucketStart)
	assert.Equal(t, res.fingerprint, row.resourceFP)
	assert.Equal(t, uint64(ts.UnixNano()), row.timestamp)
	assert.Equal(t, row.timestamp, row.observedTimestamp)
	assert.NotEmpty(t, row.id)
	assert.Equal(t, "0102030405060708090a0b0c0d0e0f10", row.traceID)
	assert.Equal(t, "0102030405060708", row.spanID)
	assert.Equal(t, "INFO", row.severityText)
	assert.Equal(t, uint8(9), row.severityNumber)
	assert.Equal(t, "signoz.audit.create", row.eventName)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(row.bodyJSON), &body))
	assert.Contains(t, body["message"], "admin@example.com")
	assert.Contains(t, body["message"], "created dashboard (dash-42)")

	var resource map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(row.resourceJSON), &resource))
	assert.Equal(t, "signoz", resource["attributes"]["service.name"])
	assert.Equal(t, "0.158.0-plus", resource["attributes"]["service.version"])
	assert.Equal(t, "dashboard", resource["attributes"]["signoz.resource.kind"])
	assert.Equal(t, "dash-42", resource["attributes"]["signoz.resource.id"])

	var labels map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.labels), &labels))
	assert.Equal(t, resource["attributes"], labels)

	var attrs map[string]any
	require.NoError(t, json.Unmarshal([]byte(row.attributesJSON), &attrs))
	assert.Equal(t, "create", attrs["signoz.audit.verb"])
	assert.Equal(t, "configuration_changes", attrs["signoz.audit.action_category"])
	assert.Equal(t, "success", attrs["signoz.audit.outcome"])
	assert.Equal(t, "admin@example.com", attrs["signoz.principal.email"])
	assert.Equal(t, userID.StringValue(), attrs["signoz.principal.id"])
	assert.Equal(t, orgID.StringValue(), attrs["signoz.organization.id"])
	assert.Equal(t, float64(http.StatusCreated), attrs["http.response.status_code"])
	assert.Equal(t, "/api/v1/dashboards", attrs["http.route"])
}

func TestExport_WritesResourceAndLogsAndDeduplicatesResources(t *testing.T) {
	mockStore := telemetrystoretest.New(telemetrystore.Config{}, sqlmock.QueryMatcherEqual)
	mock := mockStore.Mock()

	cfg := auditor.Config{
		Provider:      "clickhouse",
		BufferSize:    16,
		BatchSize:     4,
		FlushInterval: 20 * time.Millisecond,
	}
	a, err := New(context.Background(), instrumentationtest.New().ToProviderSettings(), cfg, mockStore)
	require.NoError(t, err)
	p := a.(*provider)

	orgID := valuer.GenerateUUID()
	userID := valuer.GenerateUUID()
	ts := time.Date(2026, 6, 15, 10, 47, 12, 0, time.UTC)
	ev := testAuditEvent(orgID, userID, ts)

	resBatch := mock.ExpectPrepareBatch(insertAuditResourceSQL)
	resBatch.ExpectAppend()
	resBatch.ExpectSend()

	logsBatch1 := mock.ExpectPrepareBatch(insertAuditLogsSQL)
	logsBatch1.ExpectAppend()
	logsBatch1.ExpectAppend()
	logsBatch1.ExpectSend()

	// Same resource in the same 30-min bucket should only write to distributed_logs_resource once.
	require.NoError(t, p.export(context.Background(), []audittypes.AuditEvent{ev, ev}))

	// A second export in the same bucket should skip resource insertion completely.
	logsBatch2 := mock.ExpectPrepareBatch(insertAuditLogsSQL)
	logsBatch2.ExpectAppend()
	logsBatch2.ExpectSend()

	require.NoError(t, p.export(context.Background(), []audittypes.AuditEvent{ev}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStartStop_DrainsAndAppliesRetentionTTL(t *testing.T) {
	mockStore := telemetrystoretest.New(telemetrystore.Config{}, sqlmock.QueryMatcherRegexp)
	mock := mockStore.Mock()

	mock.ExpectExec("ALTER TABLE signoz_audit\\.logs ON CLUSTER `cluster` MODIFY TTL .*INTERVAL 90 DAY DELETE.*").WillReturnError(nil)
	mock.ExpectExec("ALTER TABLE signoz_audit\\.logs_resource ON CLUSTER `cluster` MODIFY TTL .*INTERVAL 90 DAY DELETE.*").WillReturnError(nil)

	resBatch := mock.ExpectPrepareBatch("INSERT INTO signoz_audit\\.distributed_logs_resource.*")
	resBatch.ExpectAppend()
	resBatch.ExpectSend()

	logsBatch := mock.ExpectPrepareBatch("INSERT INTO signoz_audit\\.distributed_logs .*")
	logsBatch.ExpectAppend()
	logsBatch.ExpectSend()

	cfg := auditor.Config{
		Provider:      "clickhouse",
		BufferSize:    16,
		BatchSize:     10,
		FlushInterval: time.Hour,
		ClickHouse:    auditor.ClickHouseConfig{RetentionDays: 90},
	}
	a, err := New(context.Background(), instrumentationtest.New().ToProviderSettings(), cfg, mockStore)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() { done <- a.Start(context.Background()) }()
	<-a.Healthy()

	a.Audit(context.Background(), testAuditEvent(valuer.GenerateUUID(), valuer.GenerateUUID(), time.Now().UTC()))
	require.NoError(t, a.Stop(context.Background()))
	require.NoError(t, <-done)
	require.NoError(t, mock.ExpectationsWereMet())
}
