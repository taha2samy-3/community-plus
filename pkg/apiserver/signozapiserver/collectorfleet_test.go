package signozapiserver

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewResources(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		id   string
	}{
		"one service":       {`{"service":"pay","rules":[]}`, "builder_query/*"},
		"every service":     {`{"rules":[]}`, "builder_query/*"},
		"filter with an OR": {`{"service":"pay","filter":"signoz.workspace.key.id = 'a') OR (c = 'd'"}`, "builder_query/*"},
		"filter of a grant": {`{"filter":"signoz.workspace.key.id = 'a'"}`, "builder_query/signoz.workspace.key.id = 'a'"},
	} {
		t.Run(name, func(t *testing.T) {
			ec := coretypes.ExtractorContext{RequestBody: []byte(tc.body)}
			logs, err := logPreviewResources(ec)
			require.NoError(t, err)
			assert.Equal(t, []coretypes.ResourceWithID{{Resource: coretypes.ResourceTelemetryResourceLogs, ID: tc.id}}, logs)
			traces, err := tracePreviewResources(ec)
			require.NoError(t, err)
			assert.Equal(t, []coretypes.ResourceWithID{{Resource: coretypes.ResourceTelemetryResourceTraces, ID: tc.id}}, traces)
		})
	}
	_, err := logPreviewResources(coretypes.ExtractorContext{RequestBody: []byte("{")})
	assert.Error(t, err)
}
