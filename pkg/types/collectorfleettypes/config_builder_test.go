package collectorfleettypes

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestBuildClusterConfigs_MergeAndDollarEscaping(t *testing.T) {
	cluster := CollectorCluster{
		Name:         "prod$eu",
		DataEndpoint: "https://ingest.example.com:4318/v1/metrics?k=$a",
	}
	sources := []ClusterConfigSource{
		{
			Name: "zeta",
			Spec: SourceSpec{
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
			Spec: SourceSpec{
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

	raw, _, hash, err := BuildClusterConfigs(cluster, sources, nil, secretFiles)
	require.NoError(t, err)
	assert.Len(t, hash, 64)

	// Deterministic across input order.
	rawReversed, _, hashReversed, err := BuildClusterConfigs(cluster, []ClusterConfigSource{sources[1], sources[0]}, nil, secretFiles)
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
	processors := doc["processors"].(map[string]any)
	batch := processors["batch"].(map[string]any)
	assert.Equal(t, 8192, batch["send_batch_size"])
	assert.Equal(t, 10000, batch["send_batch_max_size"])
	assert.Equal(t, "5s", batch["timeout"])

	svc := doc["service"].(map[string]any)
	metricsPipeline := svc["pipelines"].(map[string]any)["metrics"].(map[string]any)
	assert.Equal(t, []any{"memory_limiter", "resource/cluster", "batch"}, metricsPipeline["processors"])
	assert.Equal(t, []any{"otlp", "prometheus"}, metricsPipeline["receivers"])
	assert.Equal(t, []any{"otlp_http"}, metricsPipeline["exporters"])
}

func TestBuildClusterConfigs_LabelsEverySignal(t *testing.T) {
	raw, _, _, err := BuildClusterConfigs(CollectorCluster{
		Name:         "prod",
		DataEndpoint: "https://ingest:4318",
		Labels:       map[string]string{"region": "eu", "deployment.environment": "a$b"},
	}, nil, nil, nil)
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
		assert.Equal(t, []any{"otlp_http"}, pipeline["exporters"], signal)
	}
}

func allSources() []ClusterConfigSource {
	return []ClusterConfigSource{
		{Name: "app", Spec: SourceSpec{
			Targets: []string{"app:1", "app:2"}, ScrapeInterval: "30s", MetricsPath: "/metrics", Scheme: "https",
			AuthKind: AuthKindBearer, SecretName: "db", CAFile: "/etc/signoz-secrets/ca.pem",
			Labels:       map[string]string{"service.tier": "api"},
			TargetLabels: map[string]map[string]string{"app:1": {"node.role": "primary"}},
		}},
		{Name: "pod-app", Spec: SourceSpec{
			ScrapeInterval: "30s", MetricsPath: "/metrics", Scheme: "http", AuthKind: AuthKindNone,
			KubernetesPods: &KubernetesPodDiscovery{Namespaces: []string{"default"}, LabelSelector: "app=api", Port: "9090"},
			Labels:         map[string]string{"service.tier": "pods"},
		}},
		{Name: "host", Kind: SourceKindHostMetrics, Spec: SourceSpec{ScrapeInterval: "60s"}},
		{Name: "files", Kind: SourceKindLogFiles, Spec: SourceSpec{Paths: []string{"/var/log/*.log", `C:\logs\*.log`}, ExcludePaths: []string{"/var/log/x.log"}, LineStart: `^\d+$`}},
		{Name: "sysjournal", Kind: SourceKindJournald, Spec: SourceSpec{Units: []string{"sshd.service"}, Priority: "info"}},
		{Name: "events", Kind: SourceKindWindowsEvents, Spec: SourceSpec{Channels: []string{"System", "My App/Operational"}}},
		{Name: "pods", Kind: SourceKindKubernetesLogs, Spec: SourceSpec{ExcludeNamespaces: []string{"kube-system"}}},
		{Name: "kubelet", Kind: SourceKindKubernetesMetrics, Spec: SourceSpec{ScrapeInterval: "60s"}},
		{Name: "k8s-events", Kind: SourceKindKubernetesEvents},
		{Name: "objects", Kind: SourceKindKubernetesObjects, Spec: SourceSpec{ScrapeInterval: "60s"}},
		{Name: "web", Kind: SourceKindHTTPCheck, Spec: SourceSpec{Targets: []string{"https://example.com/a"}, ScrapeInterval: "60s"}},
		{Name: "pg", Kind: "postgresql", Spec: SourceSpec{
			Targets: []string{"a:5432", "b:5432"}, Username: "u", SecretName: "db", ScrapeInterval: "60s",
			TLS: true, CAFile: "/etc/signoz-secrets/ca.pem",
			Databases: []string{"orders", "analytics_*"}, ExcludeDatabases: []string{"_dodb"},
			Labels:       map[string]string{"db.cluster.name": "core"},
			TargetLabels: map[string]map[string]string{"a:5432": {"db.role": "primary"}, "b:5432": {"db.role": "replica"}},
		}},
		{Name: "my", Kind: "mysql", Spec: SourceSpec{Targets: []string{"a:3306"}, Username: "u", SecretName: "db", ScrapeInterval: "60s", TLS: true, CAFile: "/etc/signoz-secrets/ca.pem"}},
		{Name: "mongo", Kind: "mongodb", Spec: SourceSpec{Targets: []string{"a:27017"}, Username: "u", SecretName: "db", ScrapeInterval: "60s", TLS: true, CAFile: "/etc/signoz-secrets/ca.pem", InsecureSkipVerify: true}},
		{Name: "redis", Kind: "redis", Spec: SourceSpec{Targets: []string{"a:6379"}, ScrapeInterval: "60s", TLS: true, InsecureSkipVerify: true, Labels: map[string]string{"db.cluster.name": "cache"}}},
		{Name: "cache", Kind: "memcached", Spec: SourceSpec{Targets: []string{"a:11211"}, ScrapeInterval: "60s"}},
		{Name: "rabbit", Kind: "rabbitmq", Spec: SourceSpec{Targets: []string{"http://a:15672"}, Username: "u", SecretName: "db", ScrapeInterval: "60s"}},
		{Name: "elastic", Kind: "elasticsearch", Spec: SourceSpec{Targets: []string{"http://a:9200"}, ScrapeInterval: "60s"}},
		{Name: "nginx", Kind: "nginx", Spec: SourceSpec{Targets: []string{"http://a"}, ScrapeInterval: "60s"}},
		{Name: "apache", Kind: "apache", Spec: SourceSpec{Targets: []string{"http://a/server-status?auto"}, ScrapeInterval: "60s"}},
	}
}

func sampleSteps(t *testing.T) ClusterProcessors {
	t.Helper()
	percent := 10.0
	traceSpec := PipelineSpec{Steps: []PipelineStep{{Type: StepSample, Percent: &percent, CountRequests: true}, {Type: StepRemove, Fields: []StepField{{From: "a"}}}}}
	traceRaw, err := json.Marshal(traceSpec)
	require.NoError(t, err)

	logSpec := PipelineSpec{Steps: []PipelineStep{
		{Type: StepParse, Format: ParseFormatCSV, CSVHeaders: []string{"ip", "verb", "code"}},
		{Type: StepParse, Format: ParseFormatXML, Prefix: "xml."},
		{Type: StepLogsToMetrics, MetricName: "log.errors.count", Description: "Error log counter", Where: "severity_number >= 17", GroupBy: []string{"service.name", "http.route"}},
		{Type: StepSeverityFilter, MinSeverity: "INFO", KeepWhere: "deployment.environment = 'dev'"},
		{Type: StepDeleteEmpty, Fields: []StepField{{From: "request.id"}}},
		{Type: StepDedup, Interval: "30s", LogCountAttribute: "dedup_count", ExcludeFields: []string{"request.id", "body.ts"}, Where: "severity_number >= 13"},
	}}
	logRaw, err := json.Marshal(logSpec)
	require.NoError(t, err)

	metricSpec := PipelineSpec{Steps: []PipelineStep{
		{Type: StepCumulativeToDelta, IncludeMetrics: []string{"http_requests_total"}, ExcludeMetrics: []string{"up"}, MaxStaleness: "1h"},
		{Type: StepDeleteEmpty, Fields: []StepField{{From: "empty_label"}}},
	}}
	metricRaw, err := json.Marshal(metricSpec)
	require.NoError(t, err)

	steps, err := ProcessorsForCluster([]CollectorPipeline{
		{Identifiable: types.Identifiable{ID: valuer.GenerateUUID()}, Signal: PipelineSignalTraces, Enabled: true, AllClusters: true, Rules: string(traceRaw)},
		{Identifiable: types.Identifiable{ID: valuer.GenerateUUID()}, Signal: PipelineSignalLogs, Enabled: true, AllClusters: true, Rules: string(logRaw)},
		{Identifiable: types.Identifiable{ID: valuer.GenerateUUID()}, Signal: PipelineSignalMetrics, Enabled: true, AllClusters: true, Rules: string(metricRaw)},
	}, valuer.GenerateUUID())
	require.NoError(t, err)
	return steps
}

func TestBuildClusterConfigs_EachSourceRunsWhereItBelongs(t *testing.T) {
	first, others, _, err := BuildClusterConfigs(CollectorCluster{Name: "c", DataEndpoint: "http://signoz:4318/"}, allSources(), sampleSteps(t), map[string]string{"db": "/etc/signoz-secrets/db"})
	require.NoError(t, err)
	others[RoleStandalone] = first
	receivers := map[string][]string{}
	pipelines := map[string]map[string]any{}
	for role, config := range others {
		var doc struct {
			Receivers map[string]any
			Service   struct{ Pipelines map[string]any }
		}
		require.NoError(t, yaml.Unmarshal([]byte(config), &doc))
		receivers[role], pipelines[role] = slices.Sorted(maps.Keys(doc.Receivers)), doc.Service.Pipelines
	}
	databases := []string{"apache/apache", "elasticsearch/elastic", "memcached/cache", "mongodb/mongo", "mysql/my", "nginx/nginx", "postgresql/pg", "postgresql/pg/2", "rabbitmq/rabbit", "redis/redis"}
	sorted := func(names ...string) []string { return slices.Sorted(slices.Values(names)) }
	once := append([]string{"http_check/web", "otlp", "prometheus"}, databases...)
	windows := []string{"file_log/files", "host_metrics/host", "windows_event_log/events/My%20App/Operational", "windows_event_log/events/System"}
	assert.Equal(t, map[string][]string{
		"standalone":           sorted(append([]string{"file_log/files", "host_metrics/host", "journald/sysjournal"}, once...)...),
		"machine":              {"file_log/files", "host_metrics/host", "journald/sysjournal", "otlp"},
		"standalone/container": sorted(append([]string{"file_log/files", "host_metrics/host"}, once...)...),
		"machine/container":    {"file_log/files", "host_metrics/host", "otlp"},
		"node":                 {"file_log/files", "file_log/pods", "host_metrics/host", "kubelet_stats/kubelet", "otlp"},
		"gateway":              {"otlp", "otlp/traces"},
		"cluster":              sorted(append([]string{"k8s_cluster/objects", "k8s_events/k8s-events"}, once...)...),
		"standalone/windows":   sorted(append(slices.Clone(windows), once...)...),
		"machine/windows":      sorted(append([]string{"otlp"}, windows...)...),
	}, receivers)

	traces := pipelines["standalone"]["traces"].(map[string]any)
	assert.Equal(t, []any{"span_metrics/requests", "forward/sampled"}, traces["exporters"], "requests are counted before the sampler")
	assert.Equal(t, []any{"memory_limiter", "resource/cluster"}, traces["processors"])
	assert.Contains(t, pipelines["standalone"], "metrics/requests")
	assert.Equal(t, []any{"load_balancing/traces"}, pipelines["gateway"]["traces/balance"].(map[string]any)["exporters"])
	assert.NotContains(t, pipelines["standalone"], "traces/balance")

	credentials, certificates, err := ConfigSecretFiles(others["cluster"])
	require.NoError(t, err)
	assert.Equal(t, []string{"db"}, credentials)
	assert.Equal(t, []string{"ca.pem"}, certificates)
	credentials, certificates, err = ConfigSecretFiles(others["node"])
	require.NoError(t, err)
	assert.Empty(t, credentials)
	assert.Empty(t, certificates)
	// Kubernetes pod discovery only runs in Kubernetes cluster role, not standalone.
	assert.Contains(t, others["cluster"], "kubernetes_sd_configs")
	assert.NotContains(t, others["standalone"], "kubernetes_sd_configs")
	assert.NotContains(t, others["standalone/windows"], "kubernetes_sd_configs")
}

func TestBuildClusterConfigs_StepsThatSampleTwiceOrRemoveLabels(t *testing.T) {
	pipeline := func(signal, rules string) CollectorPipeline {
		return CollectorPipeline{Identifiable: types.Identifiable{ID: valuer.GenerateUUID()}, Signal: signal, Enabled: true, AllClusters: true, Rules: rules}
	}
	steps, err := ProcessorsForCluster([]CollectorPipeline{
		pipeline(PipelineSignalMetrics, `[{"type":"keep_label","label":"^app$"}]`),
		pipeline(PipelineSignalTraces, `{"steps":[{"type":"sample","percent":50,"countRequests":true},{"type":"sample","percent":50,"countRequests":true}]}`),
	}, valuer.GenerateUUID())
	require.NoError(t, err)
	config, _, _, err := BuildClusterConfigs(CollectorCluster{Name: "c", Labels: map[string]string{"env": "prod"}, DataEndpoint: "http://signoz:4318"}, nil, steps, nil)
	require.NoError(t, err)
	var doc struct {
		Service struct {
			Pipelines map[string]struct{ Processors []string }
		}
	}
	require.NoError(t, yaml.Unmarshal([]byte(config), &doc))
	metrics := doc.Service.Pipelines["metrics"].Processors
	assert.Equal(t, []string{"resource/cluster_again", "batch"}, metrics[len(metrics)-2:], "the cluster keeps its labels")
	assert.Equal(t, []string{"memory_limiter", "resource/cluster"}, doc.Service.Pipelines["traces"].Processors, "requests are counted before the first sampler")
}

func TestNormalizeReceiver(t *testing.T) {
	_, spec, err := ValidateAndNormalizeSource("postgresql", "pg", SourceSpec{
		Targets:          []string{" a:5432 ", "a:5432"},
		Username:         "u",
		SecretName:       "s",
		Databases:        []string{" orders ", "orders", "analytics_*"},
		ExcludeDatabases: []string{" _dodb "},
		Paths:            []string{"/x"},
	})
	require.NoError(t, err)
	assert.Equal(t, SourceSpec{
		Targets:          []string{"a:5432"},
		Username:         "u",
		SecretName:       "s",
		ScrapeInterval:   "60s",
		Databases:        []string{"orders", "analytics_*"},
		ExcludeDatabases: []string{"_dodb"},
	}, spec)

	pgYAML, err := BuildSourceYAML(ClusterConfigSource{Kind: "postgresql", Name: "pg", Spec: spec}, "/etc/signoz-secrets/s")
	require.NoError(t, err)
	assert.Contains(t, pgYAML, "databases:")
	assert.Contains(t, pgYAML, "exclude_databases:")
	assert.Contains(t, pgYAML, "_dodb")

	redisYAML, err := BuildSourceYAML(ClusterConfigSource{Kind: "redis", Name: "cache", Spec: SourceSpec{Targets: []string{"primary:6379", "replica:6379"}, ScrapeInterval: "60s"}}, "")
	require.NoError(t, err)
	var redisDoc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(redisYAML), &redisDoc))
	redisRecvs := redisDoc["receivers"].(map[string]any)
	for _, key := range []string{"redis/cache", "redis/cache/2"} {
		attrs := redisRecvs[key].(map[string]any)["resource_attributes"].(map[string]any)
		assert.Equal(t, map[string]any{"enabled": true}, attrs["server.address"])
		assert.Equal(t, map[string]any{"enabled": true}, attrs["server.port"])
	}
	_, spec, err = ValidateAndNormalizeSource(SourceKindWindowsEvents, "w", SourceSpec{})
	require.NoError(t, err)
	assert.Equal(t, []string{"Application", "System"}, spec.Channels)
	for name, test := range map[string]struct {
		kind string
		spec SourceSpec
	}{
		"unknown":            {"nope", SourceSpec{}},
		"no password":        {"mysql", SourceSpec{Targets: []string{"a:1"}, Username: "u"}},
		"only a password":    {"mongodb", SourceSpec{Targets: []string{"a:1"}, SecretName: "s"}},
		"only a name":        {"redis", SourceSpec{Targets: []string{"a:1"}, Username: "u"}},
		"the root":           {SourceKindLogFiles, SourceSpec{Paths: []string{"/"}}},
		"no target":          {"redis", SourceSpec{}},
		"password in target": {"redis", SourceSpec{Targets: []string{"u:p@a:1"}}},
		"not a URL":          {"nginx", SourceSpec{Targets: []string{"a:80"}}},
		"no path":            {SourceKindLogFiles, SourceSpec{}},
		"half a path":        {SourceKindLogFiles, SourceSpec{Paths: []string{"logs/*.log"}}},
		"parent folder":      {SourceKindLogFiles, SourceSpec{Paths: []string{"/var/log/../../etc/shadow"}}},
		"variable":           {SourceKindLogFiles, SourceSpec{Paths: []string{"/var/${env:HOME}"}}},
		"bad line start":     {SourceKindLogFiles, SourceSpec{Paths: []string{"/a"}, LineStart: "("}},
		"bad namespace":      {SourceKindKubernetesLogs, SourceSpec{Namespaces: []string{"A*"}}},
		"bad database":       {"postgresql", SourceSpec{Targets: []string{"a:5432"}, Username: "u", SecretName: "s", Databases: []string{"bad name"}}},
		"bad exclude db":     {"postgresql", SourceSpec{Targets: []string{"a:5432"}, Username: "u", SecretName: "s", ExcludeDatabases: []string{"${env:DB}"}}},
		"short interval":     {SourceKindHostMetrics, SourceSpec{ScrapeInterval: "1s"}},
	} {
		_, _, err := ValidateAndNormalizeSource(test.kind, "x", test.spec)
		assert.Error(t, err, name)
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
	spec := SourceSpec{
		AuthKind:   AuthKindBearer,
		SecretName: "pay-tok",
		CAFile:     "/etc/signoz-secrets/ca.pem",
		CertFile:   "/etc/signoz-secrets/client.pem",
		KeyFile:    "/etc/signoz-secrets/client.key",
	}
	// CAFile is allowed alongside any auth method, while client cert/key stay mTLS-only.
	assert.Equal(t, []string{"pay.txt", "ca.pem"}, SourceSecretFiles(spec, paths))

	spec.AuthKind = AuthKindMTLS
	spec.CertFile = "/etc/passwd"
	assert.Equal(t, []string{"client.key", "ca.pem"}, SourceSecretFiles(spec, paths))

	// Database sources with password + CA file track both secrets.
	dbSpec := SourceSpec{
		SecretName: "pay-tok",
		TLS:        true,
		CAFile:     "/etc/signoz-secrets/ca.pem",
	}
	assert.Equal(t, []string{"pay.txt", "ca.pem"}, SourceSecretFiles(dbSpec, paths))
}

func TestConfigSecretFiles_IgnoresLabelsAndReadsDatabaseCA(t *testing.T) {
	raw, _, _, err := BuildClusterConfigs(CollectorCluster{Name: "prod"}, []ClusterConfigSource{
		{Name: "a", Spec: SourceSpec{Targets: []string{"a:9090"}, AuthKind: AuthKindBearer, SecretName: "tok", Labels: map[string]string{"ca_file": "/etc/signoz-secrets/other"}}},
		{Name: "b", Spec: SourceSpec{Targets: []string{"b:9090"}, AuthKind: AuthKindBasic, Username: "u", SecretName: "tok", CAFile: "/etc/signoz-secrets/prom-ca.pem"}},
		{Name: "pg", Kind: "postgresql", Spec: SourceSpec{Targets: []string{"db:5432"}, Username: "u", SecretName: "tok", ScrapeInterval: "60s", TLS: true, CAFile: "/etc/signoz-secrets/db-ca.pem"}},
	}, nil, map[string]string{"tok": "/etc/signoz-secrets/tok.txt"})
	require.NoError(t, err)
	credentials, certificates, err := ConfigSecretFiles(raw)
	require.NoError(t, err)
	assert.Equal(t, []string{"tok.txt"}, credentials)
	assert.Equal(t, []string{"prom-ca.pem", "db-ca.pem"}, certificates)
}

func TestBuildClusterConfigs_DottedAndPerTargetLabels(t *testing.T) {
	raw, _, _, err := BuildClusterConfigs(CollectorCluster{Name: "prod", DataEndpoint: "http://signoz:4318"}, []ClusterConfigSource{
		{
			Name: "api",
			Spec: SourceSpec{
				Targets:        []string{"api-1:9090", "api-2:9090"},
				ScrapeInterval: "30s",
				MetricsPath:    "/metrics",
				Scheme:         "http",
				AuthKind:       AuthKindNone,
				Labels:         map[string]string{"service.tier": "edge"},
				TargetLabels: map[string]map[string]string{
					"api-1:9090": {"node.role": "primary"},
					"api-2:9090": {"node.role": "replica", "service.tier": "canary"},
				},
			},
		},
		{
			Name: "pg",
			Kind: "postgresql",
			Spec: SourceSpec{
				Targets:        []string{"pg-1:5432", "pg-2:5432"},
				Username:       "u",
				SecretName:     "db",
				ScrapeInterval: "60s",
				Labels:         map[string]string{"db.cluster.name": "core"},
				TargetLabels: map[string]map[string]string{
					"pg-1:5432": {"db.role": "primary"},
					"pg-2:5432": {"db.role": "replica"},
				},
			},
		},
	}, nil, map[string]string{"db": "/etc/signoz-secrets/db"})
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))

	// Prometheus static_configs split per target with merged dotted labels.
	promJobs := doc["receivers"].(map[string]any)["prometheus"].(map[string]any)["config"].(map[string]any)["scrape_configs"].([]any)
	require.Len(t, promJobs, 1)
	staticCfgs := promJobs[0].(map[string]any)["static_configs"].([]any)
	require.Len(t, staticCfgs, 2)
	assert.Equal(t, map[string]any{"service.tier": "edge", "node.role": "primary"}, staticCfgs[0].(map[string]any)["labels"])
	assert.Equal(t, map[string]any{"service.tier": "canary", "node.role": "replica"}, staticCfgs[1].(map[string]any)["labels"])

	// Database receivers route through per-target resource processors and forward/source_labels.
	processors := doc["processors"].(map[string]any)
	assert.Equal(t, []any{
		map[string]any{"action": "upsert", "key": "db.cluster.name", "value": "core"},
		map[string]any{"action": "upsert", "key": "db.role", "value": "primary"},
	}, processors["resource/source_postgresql_pg"].(map[string]any)["attributes"])
	assert.Equal(t, []any{
		map[string]any{"action": "upsert", "key": "db.cluster.name", "value": "core"},
		map[string]any{"action": "upsert", "key": "db.role", "value": "replica"},
	}, processors["resource/source_postgresql_pg_2"].(map[string]any)["attributes"])

	pipelines := doc["service"].(map[string]any)["pipelines"].(map[string]any)
	assert.Contains(t, pipelines, "metrics/source_postgresql_pg")
	assert.Contains(t, pipelines, "metrics/source_postgresql_pg_2")
	metricsReceivers := pipelines["metrics"].(map[string]any)["receivers"].([]any)
	assert.Contains(t, metricsReceivers, "forward/source_labels")
	assert.NotContains(t, metricsReceivers, "postgresql/pg")
	assert.NotContains(t, metricsReceivers, "postgresql/pg/2")
}

func TestBuildClusterConfigs_KubernetesPodDiscovery(t *testing.T) {
	sources := []ClusterConfigSource{
		{
			Name: "pods-num",
			Spec: SourceSpec{
				ScrapeInterval: "30s",
				MetricsPath:    "/metrics",
				Scheme:         "http",
				AuthKind:       AuthKindNone,
				KubernetesPods: &KubernetesPodDiscovery{
					Namespaces:    []string{"prod", "staging"},
					LabelSelector: "app=worker",
					Port:          "9090",
				},
				Labels: map[string]string{"team.name": "platform"},
			},
		},
		{
			Name: "pods-named",
			Spec: SourceSpec{
				ScrapeInterval: "30s",
				MetricsPath:    "/metrics",
				Scheme:         "https",
				AuthKind:       AuthKindBearer,
				SecretName:     "tok",
				CAFile:         "/etc/signoz-secrets/ca.pem",
				KubernetesPods: &KubernetesPodDiscovery{Port: "metrics"},
			},
		},
	}
	standalone, others, _, err := BuildClusterConfigs(CollectorCluster{Name: "prod", DataEndpoint: "http://signoz:4318"}, sources, nil, map[string]string{"tok": "/etc/signoz-secrets/tok"})
	require.NoError(t, err)
	assert.NotContains(t, standalone, "kubernetes_sd_configs")

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(others[RoleCluster]), &doc))
	jobs := doc["receivers"].(map[string]any)["prometheus"].(map[string]any)["config"].(map[string]any)["scrape_configs"].([]any)
	require.Len(t, jobs, 2)

	namedJob := jobs[0].(map[string]any)
	assert.Equal(t, "pods-named", namedJob["job_name"])
	assert.Equal(t, map[string]any{"ca_file": "/etc/signoz-secrets/ca.pem"}, namedJob["tls_config"])
	namedRelabels := namedJob["relabel_configs"].([]any)
	assert.Equal(t, "keep", namedRelabels[1].(map[string]any)["action"])
	assert.Equal(t, []any{"__meta_kubernetes_pod_container_port_name"}, namedRelabels[1].(map[string]any)["source_labels"])

	numJob := jobs[1].(map[string]any)
	assert.Equal(t, "pods-num", numJob["job_name"])
	sd := numJob["kubernetes_sd_configs"].([]any)[0].(map[string]any)
	assert.Equal(t, "pod", sd["role"])
	assert.Equal(t, map[string]any{"names": []any{"prod", "staging"}}, sd["namespaces"])
	assert.Equal(t, []any{map[string]any{"role": "pod", "label": "app=worker"}}, sd["selectors"])
	numRelabels := numJob["relabel_configs"].([]any)
	assert.Equal(t, "drop", numRelabels[0].(map[string]any)["action"])
	assert.Equal(t, "$$1:9090", numRelabels[1].(map[string]any)["replacement"])
	assert.Equal(t, "[$$1]:9090", numRelabels[2].(map[string]any)["replacement"])
	assert.Equal(t, "k8s.pod.name", numRelabels[3].(map[string]any)["target_label"])
	assert.Equal(t, "k8s.namespace.name", numRelabels[4].(map[string]any)["target_label"])
	assert.Equal(t, "k8s.node.name", numRelabels[5].(map[string]any)["target_label"])
	assert.Equal(t, "team.name", numRelabels[6].(map[string]any)["target_label"])
}

func TestEscapeCollectorDollar(t *testing.T) {
	assert.Equal(t, "a$$b$$$$c", EscapeCollectorDollar("a$b$$c"))
	assert.Equal(t, "plain", EscapeCollectorDollar("plain"))
}

func TestConfigVersion_PreUpgradeContainerFallback(t *testing.T) {
	now := time.Now().UTC()
	preUpgrade := CollectorConfigVersion{
		Identifiable: types.Identifiable{ID: valuer.GenerateUUID()},
		Version:      1,
		YAML:         "receivers:\n  prometheus: {}\n  host_metrics/host: {}\n",
		Hash:         "pre-upgrade-hash",
		RoleYAML: map[string]string{
			RoleMachine: "receivers:\n  host_metrics/host: {}\n",
		},
	}

	dockerMachine := CollectorInstance{
		State:       StateConnected,
		LastSeenAt:  now,
		ConfigState: VersionStateApplied,
		ConfigHash:  preUpgrade.DeliveryHash(RoleMachine),
		Details:     &CollectorDetails{Role: RoleMachine, OS: "linux", Runtime: "container"},
	}
	dockerStandalone := CollectorInstance{
		State:       StateConnected,
		LastSeenAt:  now,
		ConfigState: VersionStateApplied,
		ConfigHash:  preUpgrade.DeliveryHash(RoleStandalone),
		Details:     &CollectorDetails{Role: RoleStandalone, OS: "linux", Runtime: "container"},
	}

	assert.Equal(t, RoleMachine+"/container", dockerMachine.RoleVariant())
	assert.Equal(t, preUpgrade.RoleYAML[RoleMachine], preUpgrade.Config(dockerMachine.RoleVariant()), "must deliver saved machine YAML instead of standalone")
	assert.NotContains(t, preUpgrade.Config(dockerMachine.RoleVariant()), "prometheus")
	assert.Equal(t, preUpgrade.DeliveryHash(RoleMachine), preUpgrade.DeliveryHash(dockerMachine.RoleVariant()), "must recognize previously applied machine hash")
	assert.Equal(t, preUpgrade.YAML, preUpgrade.Config(dockerStandalone.RoleVariant()))
	assert.Equal(t, preUpgrade.DeliveryHash(RoleStandalone), preUpgrade.DeliveryHash(dockerStandalone.RoleVariant()))

	rollout := preUpgrade.Rollout([]CollectorInstance{dockerMachine, dockerStandalone}, now, time.Minute)
	assert.Equal(t, 2, rollout.Applied)
	assert.Equal(t, 0, rollout.Waiting)

	// Post-upgrade revision carries container-specific variants and uses them distinctly.
	postUpgrade := CollectorConfigVersion{
		Identifiable: types.Identifiable{ID: valuer.GenerateUUID()},
		Version:      2,
		YAML:         "receivers:\n  journald/sys: {}\n  prometheus: {}\n",
		Hash:         "post-upgrade-hash",
		RoleYAML: map[string]string{
			RoleMachine:                "receivers:\n  journald/sys: {}\n",
			RoleMachine + "/container": "receivers:\n  host_metrics/host: {}\n",
		},
	}
	assert.Equal(t, postUpgrade.RoleYAML[RoleMachine+"/container"], postUpgrade.Config(dockerMachine.RoleVariant()))
	assert.NotEqual(t, postUpgrade.DeliveryHash(RoleMachine), postUpgrade.DeliveryHash(dockerMachine.RoleVariant()))

	// ListConfigVersions omits RoleYAML, yet DeliveryHashes must still include both base and container hashes.
	listed := postUpgrade
	listed.RoleYAML = nil
	allHashes := listed.DeliveryHashes()
	assert.Contains(t, allHashes, postUpgrade.DeliveryHash(RoleMachine))
	assert.Contains(t, allHashes, postUpgrade.DeliveryHash(RoleMachine+"/container"))
}
