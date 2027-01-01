package otlphttpauditor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/plog"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func TestOTLPHTTPAuditor_SendsProtobufAndRetries(t *testing.T) {
	var attempts atomic.Int32
	var receivedBody []byte
	var receivedHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		receivedHeader = r.Header.Get("X-Audit-Token")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	cfg := auditor.Config{
		Provider:      "otlphttp",
		BufferSize:    16,
		BatchSize:     4,
		FlushInterval: 20 * time.Millisecond,
		OTLPHTTP: auditor.OTLPHTTPConfig{
			Endpoint: u,
			Insecure: true,
			Timeout:  2 * time.Second,
			Headers:  map[string]string{"X-Audit-Token": "tok-1"},
			Retry: auditor.RetryConfig{
				Enabled:         true,
				InitialInterval: 5 * time.Millisecond,
				MaxInterval:     10 * time.Millisecond,
				MaxElapsedTime:  time.Second,
			},
		},
	}

	a, err := New(context.Background(), instrumentationtest.New().ToProviderSettings(), cfg)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() { done <- a.Start(context.Background()) }()
	<-a.Healthy()

	req := httptest.NewRequest(http.MethodPut, "https://signoz.local/api/v1/dashboards/d1", nil)
	ev := audittypes.NewAuditEventFromHTTPRequest(
		req,
		"/api/v1/dashboards/{id}",
		http.StatusOK,
		oteltrace.TraceID{},
		oteltrace.SpanID{},
		coretypes.VerbUpdate,
		coretypes.ActionCategoryConfigurationChange,
		authtypes.Claims{
			UserID:    valuer.GenerateUUID().StringValue(),
			Email:     "admin@example.com",
			OrgID:     valuer.GenerateUUID().StringValue(),
			Principal: authtypes.PrincipalUser,
		},
		audittypes.NewResourceAttributes(coretypes.ResourceMetaResourceDashboard, "d1"),
		audittypes.TargetAttributes{},
		"",
	)
	a.Audit(context.Background(), ev)

	require.NoError(t, a.Stop(context.Background()))
	require.NoError(t, <-done)

	assert.Equal(t, int32(2), attempts.Load())
	assert.Equal(t, "tok-1", receivedHeader)

	var unmarshaler plog.ProtoUnmarshaler
	logs, err := unmarshaler.UnmarshalLogs(receivedBody)
	require.NoError(t, err)
	assert.Equal(t, 1, logs.LogRecordCount())
	lr := logs.ResourceLogs().At(0).ScopeLogs().At(0).LogRecords().At(0)
	assert.Equal(t, "signoz.audit.update", lr.EventName())
}
