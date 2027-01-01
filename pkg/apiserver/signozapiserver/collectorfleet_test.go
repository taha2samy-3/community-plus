package signozapiserver

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewResources(t *testing.T) {
	for name, tc := range map[string]struct{ body, logs, traces string }{
		"one service":       {`{"filter":"service.name = 'pay'"}`, "resource.service.name = 'pay'", "*"},
		"every service":     {`{"steps":[]}`, "*", "*"},
		"search of a grant": {`{"search":"signoz.workspace.key.id = 'a'"}`, "signoz.workspace.key.id = 'a'", "signoz.workspace.key.id = 'a'"},
		"search with an OR": {`{"search":"signoz.workspace.key.id = 'a' OR c = 'd'"}`, "*", "*"},
	} {
		t.Run(name, func(t *testing.T) {
			ec := coretypes.ExtractorContext{RequestBody: []byte(tc.body)}
			logs, err := previewResources("logs", coretypes.ResourceTelemetryResourceLogs)(ec)
			require.NoError(t, err)
			assert.Equal(t, []coretypes.ResourceWithID{{Resource: coretypes.ResourceTelemetryResourceLogs, ID: "builder_query/" + tc.logs}}, logs)
			traces, err := previewResources("traces", coretypes.ResourceTelemetryResourceTraces)(ec)
			require.NoError(t, err)
			assert.Equal(t, []coretypes.ResourceWithID{{Resource: coretypes.ResourceTelemetryResourceTraces, ID: "builder_query/" + tc.traces}}, traces, "the other spans of a trace are read too")
		})
	}
	for _, body := range []string{"{", `{"search":"a = 'b') OR (c = 'd'"}`} {
		_, err := previewResources("logs", coretypes.ResourceTelemetryResourceLogs)(coretypes.ExtractorContext{RequestBody: []byte(body)})
		assert.Error(t, err)
	}
}
