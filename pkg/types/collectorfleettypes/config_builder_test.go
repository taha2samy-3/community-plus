package collectorfleettypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestBuildClusterCollectorYAML_MergeAndDollarEscaping(t *testing.T) {
	cluster := CollectorCluster{
		Name:         "prod$eu",
		DataEndpoint: "https://ingest.example.com:4318/v1/metrics?k=$a",
	}
	sources := []ClusterConfigSource{
		{
			Name: "zeta",
			Spec: PrometheusSourceSpec{
				Targets:        []string{"zeta:9090"},
				MetricsPath:    "/metrics",
				Scheme:         "http",
				ScrapeInterval: "30s",
				AuthKind:       AuthKindBearer,
				SecretName:     "zeta-tok",
				Labels:         map[string]string{"team": "pay$1"},
			},
		},
		{
			Name: "alpha",
			Spec: PrometheusSourceSpec{
				Targets:        []string{"alpha:9090"},
				MetricsPath:    "/metrics",
				Scheme:         "https",
				ScrapeInterval: "15s",
				AuthKind:       AuthKindMTLS,
				CAFile:         "/etc/signoz-secrets/ca.pem",
				CertFile:       "/etc/signoz-secrets/client.pem",
				KeyFile:        "/etc/signoz-secrets/client.key",
			},
		},
	}
	secretFiles := map[string]string{
		"zeta-tok": "/etc/signoz-secrets/zeta-tok",
	}

	raw, hash, err := BuildClusterCollectorYAML(cluster, sources, ClusterRules{}, secretFiles)
	require.NoError(t, err)
	assert.Len(t, hash, 64)

	// Deterministic across input order.
	rawReversed, hashReversed, err := BuildClusterCollectorYAML(cluster, []ClusterConfigSource{sources[1], sources[0]}, ClusterRules{}, secretFiles)
	require.NoError(t, err)
	assert.Equal(t, raw, rawReversed)
	assert.Equal(t, hash, hashReversed)

	// Parse back to verify complete structure.
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))

	receivers := doc["receivers"].(map[string]any)
	promCfg := receivers["prometheus"].(map[string]any)["config"].(map[string]any)
	jobs := promCfg["scrape_configs"].([]any)
	require.Len(t, jobs, 2)
	assert.Equal(t, "alpha", jobs[0].(map[string]any)["job_name"])
	assert.Equal(t, "zeta", jobs[1].(map[string]any)["job_name"])

	// Dollar values are escaped as $$.
	assert.Contains(t, raw, "pay$$1")
	assert.Contains(t, raw, "prod$$eu")
	assert.Contains(t, raw, "k=$$a")

	// Processors and pipeline order: memory_limiter first, then resource/cluster, then batch.
	svc := doc["service"].(map[string]any)
	metricsPipeline := svc["pipelines"].(map[string]any)["metrics"].(map[string]any)
	assert.Equal(t, []any{"memory_limiter", "resource/cluster", "batch"}, metricsPipeline["processors"])
	assert.Equal(t, []any{"otlp", "prometheus"}, metricsPipeline["receivers"])
	assert.Equal(t, []any{"otlphttp"}, metricsPipeline["exporters"])
}

func TestBuildClusterCollectorYAML_LabelsEverySignal(t *testing.T) {
	raw, _, err := BuildClusterCollectorYAML(CollectorCluster{
		Name:         "prod",
		DataEndpoint: "https://ingest:4318",
		Labels:       map[string]string{"region": "eu", "deployment.environment": "a$b"},
	}, nil, ClusterRules{}, nil)
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))
	assert.Equal(t, []any{
		map[string]any{"action": "upsert", "key": "k8s.cluster.name", "value": "prod"},
		map[string]any{"action": "upsert", "key": "deployment.environment", "value": "a$$b"},
		map[string]any{"action": "upsert", "key": "region", "value": "eu"},
	}, doc["processors"].(map[string]any)["resource/cluster"].(map[string]any)["attributes"])

	pipelines := doc["service"].(map[string]any)["pipelines"].(map[string]any)
	for _, signal := range []string{"metrics", "logs", "traces"} {
		pipeline := pipelines[signal].(map[string]any)
		assert.Equal(t, []any{"otlp"}, pipeline["receivers"], signal)
		assert.Contains(t, pipeline["processors"], "resource/cluster", signal)
		assert.Equal(t, []any{"otlphttp"}, pipeline["exporters"], signal)
	}
}

func TestValidateClusterLabels(t *testing.T) {
	labels, err := ValidateClusterLabels(nil)
	require.NoError(t, err)
	assert.NotNil(t, labels)

	labels, err = ValidateClusterLabels(map[string]string{" team ": " infra "})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"team": "infra"}, labels)

	for _, bad := range []map[string]string{{"1x": "a"}, {"a b": "a"}, {"team": ""}, {"team": "${env:HOME}"}, {"k8s.cluster.name": "other"}} {
		_, err := ValidateClusterLabels(bad)
		assert.Error(t, err, bad)
	}
}

func TestSourceSecretFiles_OnlyOfTheChosenAuthentication(t *testing.T) {
	paths := map[string]string{"pay-tok": "/etc/signoz-secrets/pay.txt"}
	spec := PrometheusSourceSpec{
		AuthKind:   AuthKindBearer,
		SecretName: "pay-tok",
		CAFile:     "/etc/signoz-secrets/ca.pem",
	}
	assert.Equal(t, []string{"pay.txt"}, SourceSecretFiles(spec, paths))

	spec.AuthKind = AuthKindMTLS
	spec.CertFile = "/etc/passwd"
	assert.Equal(t, []string{"ca.pem"}, SourceSecretFiles(spec, paths))
}

func TestConfigSecretFiles_IgnoresLabels(t *testing.T) {
	raw, _, err := BuildClusterCollectorYAML(CollectorCluster{Name: "prod"}, []ClusterConfigSource{
		{Name: "a", Spec: PrometheusSourceSpec{AuthKind: AuthKindBearer, SecretName: "tok", Labels: map[string]string{"ca_file": "/etc/signoz-secrets/other"}}},
		{Name: "b", Spec: PrometheusSourceSpec{AuthKind: AuthKindMTLS, CAFile: "/etc/signoz-secrets/ca.pem"}},
	}, ClusterRules{}, map[string]string{"tok": "/etc/signoz-secrets/tok.txt"})
	require.NoError(t, err)
	credentials, certificates, err := ConfigSecretFiles(raw)
	require.NoError(t, err)
	assert.Equal(t, []string{"tok.txt"}, credentials)
	assert.Equal(t, []string{"ca.pem"}, certificates)
}

func TestEscapeCollectorDollar(t *testing.T) {
	assert.Equal(t, "a$$b$$$$c", EscapeCollectorDollar("a$b$$c"))
	assert.Equal(t, "plain", EscapeCollectorDollar("plain"))
}
