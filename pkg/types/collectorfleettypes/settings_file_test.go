package collectorfleettypes

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettingsFile_KeepsEveryValue(t *testing.T) {
	low, high := 0.0, 12.5
	on := true
	file := SettingsFile{
		Version:  1,
		Clusters: []SettingsCluster{{Name: "123", DataEndpoint: "https://in:4318", Labels: map[string]string{"on": "true", "zip": "007", "empty": "~", "text": "a: b # c"}}},
		Secrets:  []SettingsSecret{{Name: "null", Kind: "ui", FileName: "1e3"}},
		Pipelines: []SettingsPipeline{{
			Signal: "logs", Name: "yes", Description: "two\nlines\n", Enabled: &on, Clusters: []string{"123"},
			PipelineSpec: PipelineSpec{Filter: "service.name = 'pay'", Steps: []PipelineStep{
				{Type: StepDrop, Where: `body REGEXP '^\d+ "<&>" \\x '` + "\t é 😀 $"},
				{Type: StepSample, Percent: &low, Rules: []SampleRule{{Where: "a = 1", Percent: high}}},
				{Type: StepSet, Fields: []StepField{{To: "a", Value: "007"}, {To: "b"}}},
			}},
		}},
	}
	encoded, err := file.ToYAML()
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(encoded, "version: 1\nclusters:\n  - name: \"123\"\n"), encoded)

	parsed, err := ParseSettingsFile(encoded)
	require.NoError(t, err)
	assert.Equal(t, file, *parsed)
}

func TestParseSettingsFile_RefusesWhatItWouldIgnore(t *testing.T) {
	for name, raw := range map[string]string{
		"empty":           "",
		"another version": "version: 2\nclusters: [{name: a}]",
		"no settings":     "version: 1",
		"unknown field":   "version: 1\nclusters: [{name: a, endpoint: x}]",
		"a field twice":   "version: 1\nversion: 1\nclusters: [{name: a}]",
		"secret value":    "version: 1\nsecrets: [{name: a, kind: ui, value: x}]",
		"two documents":   "version: 1\nclusters: [{name: a}]\n---\nversion: 1",
		"too large":       "version: 1\n#" + strings.Repeat("x", MaxSettingsFileSize),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseSettingsFile(raw)
			require.Error(t, err)
		})
	}
}

func TestSettingsFile_IsNotExportedWithAPassword(t *testing.T) {
	require.Error(t, SettingsFile{}.Validate())
	require.NoError(t, SettingsFile{Clusters: []SettingsCluster{{Name: "a", DataEndpoint: "https://in:4318"}}}.Validate())
	for _, file := range []SettingsFile{
		{Clusters: []SettingsCluster{{Name: "a", DataEndpoint: "https://me:hunter2@in:4318"}}},
		{Sources: []SettingsSource{{Name: "a", Spec: PrometheusSourceSpec{TokenURL: "https://me:hunter2@idp/token"}}}},
	} {
		err := file.Validate()
		require.ErrorContains(t, err, `"a"`)
		assert.NotContains(t, err.Error(), "hunter2")
	}
}

func TestSettingsFile_RefusesAStoredTargetWithAPassword(t *testing.T) {
	err := SettingsFile{Sources: []SettingsSource{{Name: "api", Spec: PrometheusSourceSpec{Targets: []string{"api:1", "u:hunter2@api:2"}}}}}.Validate()
	require.ErrorContains(t, err, `source "api"`)
	assert.NotContains(t, err.Error(), "hunter2")
}
