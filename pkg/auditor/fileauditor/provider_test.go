package fileauditor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

func TestFileAuditor_WritesOTLPJSONLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit", "events.jsonl")
	cfg := auditor.Config{
		Provider:      "file",
		BufferSize:    16,
		BatchSize:     4,
		FlushInterval: 20 * time.Millisecond,
		File:          auditor.FileConfig{Path: path},
	}

	a, err := New(context.Background(), instrumentationtest.New().ToProviderSettings(), cfg)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() { done <- a.Start(context.Background()) }()
	<-a.Healthy()

	req := httptest.NewRequest(http.MethodDelete, "https://signoz.local/api/v1/rules/r1", nil)
	ev := audittypes.NewAuditEventFromHTTPRequest(
		req,
		"/api/v1/rules/{id}",
		http.StatusNoContent,
		oteltrace.TraceID{},
		oteltrace.SpanID{},
		coretypes.VerbDelete,
		coretypes.ActionCategoryConfigurationChange,
		authtypes.Claims{
			UserID:    valuer.GenerateUUID().StringValue(),
			Email:     "ops@example.com",
			OrgID:     valuer.GenerateUUID().StringValue(),
			Principal: authtypes.PrincipalUser,
		},
		audittypes.NewResourceAttributes(coretypes.ResourceMetaResourceRule, "r1"),
		audittypes.TargetAttributes{},
		"",
	)
	a.Audit(context.Background(), ev)

	require.NoError(t, a.Stop(context.Background()))
	require.NoError(t, <-done)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 1)

	var raw map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &raw))
	require.Contains(t, raw, "resourceLogs")

	var unmarshaler plog.JSONUnmarshaler
	logs, err := unmarshaler.UnmarshalLogs([]byte(lines[0]))
	require.NoError(t, err)
	require.Equal(t, 1, logs.LogRecordCount())

	rl := logs.ResourceLogs().At(0)
	svcName, ok := rl.Resource().Attributes().Get("service.name")
	require.True(t, ok)
	assert.Equal(t, "signoz", svcName.Str())
	resKind, ok := rl.Resource().Attributes().Get("signoz.resource.kind")
	require.True(t, ok)
	assert.Equal(t, "rule", resKind.Str())

	sl := rl.ScopeLogs().At(0)
	assert.Equal(t, "signoz.audit", sl.Scope().Name())

	lr := sl.LogRecords().At(0)
	assert.Equal(t, "signoz.audit.delete", lr.EventName())
	assert.Equal(t, "INFO", lr.SeverityText())
	email, ok := lr.Attributes().Get("signoz.principal.email")
	require.True(t, ok)
	assert.Equal(t, "ops@example.com", email.Str())
}
