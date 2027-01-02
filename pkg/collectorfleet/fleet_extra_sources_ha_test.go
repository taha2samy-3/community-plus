package collectorfleet

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlmigration"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSharedStoreTwoReplicas(t *testing.T) (*service, *service, valuer.UUID) {
	t.Helper()
	ctx := t.Context()
	settings := factorytest.NewSettings()
	sqlStore, err := sqlitesqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "ha_fleet.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlStore.SQLDB().Close() })

	orgID := valuer.GenerateUUID()
	db := sqlStore.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE organizations (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO organizations (id) VALUES (?)`, orgID.StringValue())
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, sqlStore)
	require.NoError(t, err)
	for _, runMig := range []func() (sqlmigration.SQLMigration, error){
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorFleetFactory(sqlStore, schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorPipelineFactory(sqlStore, schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorVersionClusterFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorVersionRulesFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorRolesFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorSnapshotFactory(sqlStore, schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorFleetControlsFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorFleetRoutingFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
		func() (sqlmigration.SQLMigration, error) {
			return sqlmigration.NewAddCollectorHASyncFactory(schema).New(ctx, settings, sqlmigration.Config{})
		},
	} {
		m, migErr := runMig()
		require.NoError(t, migErr)
		require.NoError(t, m.Up(ctx, db))
	}

	st := NewStore(sqlStore)
	replicaA := NewService(st, nil).(*service)
	replicaB := NewService(st, nil).(*service)
	return replicaA, replicaB, orgID
}

type haTestAgent struct {
	opampConnection
	fleet        *service
	session      *opampSession
	uid          []byte
	config       *protobufs.AgentRemoteConfig
	restartCount int
	failRestart  bool
	disconnected bool
}

func (a *haTestAgent) Send(_ context.Context, msg *protobufs.ServerToAgent) error {
	if msg.GetRemoteConfig() != nil {
		a.config = msg.GetRemoteConfig()
	}
	if cmd := msg.GetCommand(); cmd != nil && cmd.GetType() == protobufs.CommandType_CommandType_Restart {
		if a.failRestart {
			return context.DeadlineExceeded
		}
		a.restartCount++
	}
	return nil
}

func (a *haTestAgent) Disconnect() error {
	a.disconnected = true
	return nil
}

func (a *haTestAgent) connect(ctx context.Context) {
	a.fleet.onMessage(ctx, a.session, a, &protobufs.AgentToServer{
		InstanceUid:  a.uid,
		Capabilities: uint64(protobufs.AgentCapabilities_AgentCapabilities_AcceptsRemoteConfig | protobufs.AgentCapabilities_AgentCapabilities_ReportsStatus),
		Health:       &protobufs.ComponentHealth{Healthy: true},
		AgentDescription: &protobufs.AgentDescription{
			IdentifyingAttributes: []*protobufs.KeyValue{{
				Key:   "service.version",
				Value: &protobufs.AnyValue{Value: &protobufs.AnyValue_StringValue{StringValue: "0.167.0"}},
			}},
		},
	})
}

func (a *haTestAgent) reportApplied(ctx context.Context) {
	a.fleet.onMessage(ctx, a.session, a, &protobufs.AgentToServer{
		InstanceUid:  a.uid,
		Capabilities: uint64(protobufs.AgentCapabilities_AgentCapabilities_AcceptsRemoteConfig | protobufs.AgentCapabilities_AgentCapabilities_ReportsStatus),
		Health:       &protobufs.ComponentHealth{Healthy: true},
		RemoteConfigStatus: &protobufs.RemoteConfigStatus{
			LastRemoteConfigHash: a.config.GetConfigHash(),
			Status:               protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED,
		},
	})
}

func TestExtraSourcesAndPrometheusEnhancements(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{
		Name:         "prod-eu",
		DataEndpoint: "http://ingest.internal:4318",
		Labels:       map[string]string{"env": "prod"},
	})
	require.NoError(t, err)

	dbSecret, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:  "sql-pass",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: "super-secret-sql-pass",
	})
	require.NoError(t, err)
	certSecret, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:     "syslog-cert",
		Kind:     collectorfleettypes.SecretKindK8s,
		FileName: "syslog.crt",
	})
	require.NoError(t, err)
	keySecret, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:     "syslog-key",
		Kind:     collectorfleettypes.SecretKindK8s,
		FileName: "syslog.key",
	})
	require.NoError(t, err)
	caSecret, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:     "fleet-ca",
		Kind:     collectorfleettypes.SecretKindK8s,
		FileName: "ca.pem",
	})
	require.NoError(t, err)

	// 1. journald
	jSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindJournald,
		Name:       "systemd-core",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Units:     []string{"sshd", "docker"},
			Priority:  "warning",
			FromStart: true,
		},
	})
	require.NoError(t, err)
	assert.Contains(t, jSrc.YAML, "journald/systemd-core:")
	assert.Contains(t, jSrc.YAML, "priority: warning")
	assert.Contains(t, jSrc.YAML, "start_at: beginning")
	assert.Contains(t, jSrc.YAML, "storage: file_storage")

	// 2. syslog TCP with TLS (client_ca_file for OTel 0.167.0!)
	sSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSyslog,
		Name:       "network-syslog",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			ListenAddress:  "0.0.0.0:54526",
			Transport:      "tcp",
			SyslogProtocol: "rfc5424",
			CertFile:       certSecret.FilePath,
			KeyFile:        keySecret.FilePath,
			CAFile:         caSecret.FilePath,
			Labels:         map[string]string{"source.kind": "firewall"},
		},
	})
	require.NoError(t, err)
	assert.Contains(t, sSrc.YAML, "syslog/network-syslog:")
	assert.Contains(t, sSrc.YAML, "client_ca_file: /etc/signoz-secrets/ca.pem")
	assert.Contains(t, sSrc.YAML, "cert_file: /etc/signoz-secrets/syslog.crt")
	assert.Contains(t, sSrc.YAML, "key_file: /etc/signoz-secrets/syslog.key")

	// Reject syslog TLS on UDP.
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSyslog,
		Name:       "bad-udp-tls",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			ListenAddress: "0.0.0.0:54527",
			Transport:     "udp",
			CertFile:      certSecret.FilePath,
			KeyFile:       keySecret.FilePath,
		},
	})
	require.Error(t, err)

	// 3. sql_query (Postgres with secret password & CA)
	sqlSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSQLQuery,
		Name:       "orders-sql",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			SQLDriver:      "postgres",
			SQLDatabase:    "orders",
			Targets:        []string{"pg.internal:5432"},
			Username:       "metrics",
			SecretName:     dbSecret.Name,
			TLS:            true,
			CAFile:         caSecret.FilePath,
			ScrapeInterval: "60s",
			SQLQueries: []collectorfleettypes.SQLMetricQuery{{
				SQL:              "SELECT status, count(*) AS cnt FROM orders GROUP BY status",
				MetricName:       "orders.count",
				ValueColumn:      "cnt",
				ValueType:        "int",
				AttributeColumns: []string{"status"},
			}},
		},
	})
	require.NoError(t, err)
	assert.Contains(t, sqlSrc.YAML, "sql_query/orders-sql:")
	assert.Contains(t, sqlSrc.YAML, "${file:/etc/signoz-secrets/sql-pass}")
	assert.Contains(t, sqlSrc.YAML, "sslrootcert='/etc/signoz-secrets/ca.pem'")
	assert.NotContains(t, sqlSrc.YAML, "super-secret-sql-pass")

	// Verify duplicate syslog port conflict & built-in OTLP port conflict are rejected.
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSyslog,
		Name:       "dup-syslog",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			ListenAddress: "127.0.0.1:54526",
			Transport:     "tcp",
		},
	})
	require.Error(t, err, "overlapping syslog port on same cluster must fail")
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSyslog,
		Name:       "otlp-collision",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			ListenAddress: "0.0.0.0:4317",
			Transport:     "tcp",
		},
	})
	require.Error(t, err, "syslog binding built-in OTLP TCP port 4317 must fail")

	// Reject non-postgres caFile on sql_query.
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindSQLQuery,
		Name:       "mysql-bad-ca",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			SQLDriver:  "mysql",
			Targets:    []string{"mysql.internal:3306"},
			Username:   "metrics",
			SecretName: dbSecret.Name,
			CAFile:     caSecret.FilePath,
			SQLQueries: []collectorfleettypes.SQLMetricQuery{{SQL: "SELECT 1 AS ok", MetricName: "db.ok", ValueColumn: "ok"}},
		},
	})
	require.Error(t, err)

	// 4. kafka_metrics
	kSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindKafkaMetrics,
		Name:       "redpanda-metrics",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:         []string{"rp-0.internal:9092", "rp-1.internal:9092"},
			Scrapers:        []string{"brokers", "topics"},
			ProtocolVersion: "2.0.0",
			ScrapeInterval:  "30s",
		},
	})
	require.NoError(t, err)
	assert.Contains(t, kSrc.YAML, "kafka_metrics/redpanda-metrics:")
	assert.Contains(t, kSrc.YAML, "rp-0.internal:9092")
	assert.Contains(t, kSrc.YAML, "protocol_version: 2.0.0")

	// 5. docker_stats
	dSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindDockerStats,
		Name:       "docker-containers",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			DockerEndpoint: "unix:///var/run/docker.sock",
			ExcludedImages: []string{"*pause*"},
			ScrapeInterval: "30s",
		},
	})
	require.NoError(t, err)
	assert.Contains(t, dSrc.YAML, "docker_stats/docker-containers:")
	assert.Contains(t, dSrc.YAML, "unix://${env:SIGNOZ_HOST_ROOT:-}/var/run/docker.sock")
	assert.Contains(t, dSrc.YAML, "excluded_images:")

	// 6. haproxy
	hSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindHAProxy,
		Name:       "edge-haproxy",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:            []string{"https://haproxy.internal:8404"},
			TLS:                true,
			CAFile:             caSecret.FilePath,
			InsecureSkipVerify: true,
			ScrapeInterval:     "30s",
		},
	})
	require.NoError(t, err)
	assert.Contains(t, hSrc.YAML, "haproxy/edge-haproxy:")
	assert.Contains(t, hSrc.YAML, "https://haproxy.internal:8404/stats")
	assert.Contains(t, hSrc.YAML, "ca_file: /etc/signoz-secrets/ca.pem")

	// 7. Prometheus K8s service SD + prometheus.io/scrape annotations + sample_limit + metric_relabel_configs
	promSrc, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindPrometheus,
		Name:       "k8s-svc-annotated",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			ScrapeInterval: "30s",
			SampleLimit:    25000,
			KubernetesPods: &collectorfleettypes.KubernetesPodDiscovery{
				Role:             collectorfleettypes.K8sSDRoleService,
				Namespaces:       []string{"prod"},
				Port:             "8080",
				AnnotationScrape: true,
			},
			MetricRelabelConfigs: []collectorfleettypes.MetricRelabelRule{
				{SourceLabels: []string{"__name__"}, Regex: "go_gc_.*", Action: "drop"},
				{SourceLabels: []string{"__name__"}, Regex: "internal_.*", Action: "labeldrop"},
				{SourceLabels: []string{"env"}, Regex: "(.*)", Action: "replace", TargetLabel: "deployment.env", Replacement: "$1"},
			},
		},
	})
	require.NoError(t, err)
	assert.Contains(t, promSrc.YAML, "role: service")
	assert.Contains(t, promSrc.YAML, "__meta_kubernetes_service_annotation_prometheus_io_scrape")
	assert.Contains(t, promSrc.YAML, "sample_limit: 25000")
	assert.Contains(t, promSrc.YAML, "metric_relabel_configs:")
	assert.Contains(t, promSrc.YAML, "replacement: $$1")
	// labeldrop must not emit source_labels, and annotation port rewrite must run AFTER explicit port rewrite.
	assert.NotContains(t, promSrc.YAML, "action: labeldrop\n        source_labels")
	explicitIdx := strings.Index(promSrc.YAML, "replacement: $$1:8080")
	annIdx := strings.Index(promSrc.YAML, "__meta_kubernetes_service_annotation_prometheus_io_port")
	assert.Greater(t, annIdx, explicitIdx, "prometheus.io/port annotation override must run after explicit fallback port")
	// IPv6 bracketed regex must be emitted for both explicit and annotation rewrites.
	assert.Contains(t, promSrc.YAML, `[$$1]:8080`)
	assert.Contains(t, promSrc.YAML, `[$$1]:$$2`)

	// Apply config and verify secret deletion protection covers syslog cert/key + sql_query password/CA.
	ver, err := svc.ApplyClusterConfig(ctx, org, "admin", cluster.ID)
	require.NoError(t, err)
	assert.Contains(t, ver.YAML, "journald/systemd-core:")
	assert.Contains(t, ver.YAML, "syslog/network-syslog:")
	assert.Contains(t, ver.YAML, "sql_query/orders-sql:")
	assert.Contains(t, ver.YAML, "kafka_metrics/redpanda-metrics:")
	assert.Contains(t, ver.YAML, "docker_stats/docker-containers:")
	assert.Contains(t, ver.YAML, "haproxy/edge-haproxy:")
	// Windows, Kubernetes node, and Docker/Alpine container roles skip native-host-only journald cleanly.
	assert.NotContains(t, ver.RoleYAML[collectorfleettypes.RoleStandalone+"/windows"], "journald/systemd-core:")
	assert.NotContains(t, ver.RoleYAML[collectorfleettypes.RoleStandalone+"/container"], "journald/systemd-core:")
	assert.NotContains(t, ver.RoleYAML[collectorfleettypes.RoleNode], "journald/systemd-core:")
	assert.Equal(t, collectorfleettypes.RoleStandalone+"/container", collectorfleettypes.RoleVariantForDetails(&collectorfleettypes.CollectorDetails{Role: collectorfleettypes.RoleStandalone, OS: "linux", Runtime: "container"}))
	assert.Equal(t, collectorfleettypes.RoleStandalone+"/container", collectorfleettypes.RoleVariantForDetails(&collectorfleettypes.CollectorDetails{Role: collectorfleettypes.RoleStandalone, OS: "linux", OSDetails: "Alpine Linux 3.25"}))
	assert.Equal(t, collectorfleettypes.RoleStandalone, collectorfleettypes.RoleVariantForDetails(&collectorfleettypes.CollectorDetails{Role: collectorfleettypes.RoleStandalone, OS: "linux", OSDetails: "Ubuntu 24.04"}))

	// Secret referenced by syslog cert must NOT be deletable.
	require.Error(t, svc.DeleteSecret(ctx, org, certSecret.ID))
	require.Error(t, svc.DeleteSecret(ctx, org, dbSecret.ID))
}

func TestSupportBundleRedactsSecretsAndHeaders(t *testing.T) {
	ctx := t.Context()
	svc, h, org, _ := newTestFleet(t)
	svc.SetSecretCipher(testCipher(t))

	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{
		Name:         "prod-bundle",
		DataEndpoint: "http://ingest.internal:4318",
		Labels:       map[string]string{"env": "prod"},
	})
	require.NoError(t, err)

	sec, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:  "ingest-header-secret",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: "ultra-secret-bearer-xyz",
	})
	require.NoError(t, err)

	_, err = svc.UpdateClusterDelivery(ctx, org, cluster.ID, &collectorfleettypes.ClusterDeliveryPayload{
		DestinationConfig: collectorfleettypes.DestinationConfig{
			Protocol:     collectorfleettypes.DestinationProtocolHTTP,
			Headers:      map[string]string{"x-tenant-id": "acme-internal-value"},
			SecretName:   sec.Name,
			SecretHeader: "x-api-key",
			SecretPrefix: "SensitivePrefix ",
		},
	})
	require.NoError(t, err)

	_, err = svc.CreatePipeline(ctx, org, "admin", &collectorfleettypes.PostablePipeline{
		Signal:        collectorfleettypes.PipelineSignalLogs,
		Name:          "prod-by-label",
		AllClusters:   false,
		LabelSelector: map[string]string{"env": "prod"},
		PipelineSpec: collectorfleettypes.PipelineSpec{
			Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepDrop, Where: "severity_text = 'DEBUG'"}},
		},
	})
	require.NoError(t, err)

	_, err = svc.ApplyClusterConfig(ctx, org, "admin", cluster.ID)
	require.NoError(t, err)

	// Invoke HTTP handler to confirm Cache-Control: no-store & redaction.
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/collectors/clusters/{id}/support-bundle", h.GetClusterSupportBundle).Methods(http.MethodGet)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/collectors/clusters/"+cluster.ID.StringValue()+"/support-bundle", nil)
	req = req.WithContext(authtypes.NewContextWithClaims(ctx, authtypes.Claims{OrgID: org.StringValue(), UserID: valuer.GenerateUUID().StringValue()}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))

	rawBody := rec.Body.String()
	assert.NotContains(t, rawBody, "ultra-secret-bearer-xyz")
	assert.NotContains(t, rawBody, "acme-internal-value")
	assert.NotContains(t, rawBody, "SensitivePrefix")
	assert.NotContains(t, rawBody, cluster.Token)
	assert.Contains(t, rawBody, "[REDACTED]")
	assert.Contains(t, rawBody, "${file:/etc/signoz-secrets/ingest-header-secret}")

	// Unparseable YAML must fail closed rather than returning raw uninspected content.
	assert.NotContains(t, collectorfleettypes.RedactYAMLHeaders("headers:\n  x-secret: [unterminated"), "x-secret")
	assert.Contains(t, collectorfleettypes.RedactYAMLHeaders("headers:\n  x-secret: [unterminated"), "[REDACTED")

	var env struct {
		Data collectorfleettypes.SupportBundle `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Equal(t, 1, env.Data.SchemaVersion)
	assert.Equal(t, "prod-bundle", env.Data.Cluster.Name)
	assert.Empty(t, env.Data.Cluster.DestinationConfig.Headers)
	assert.Empty(t, env.Data.Cluster.DestinationConfig.SecretPrefix)
	require.Len(t, env.Data.Pipelines, 1)
	assert.Equal(t, "prod-by-label", env.Data.Pipelines[0].Name)
	require.Len(t, env.Data.Versions, 1)
	assert.NotEmpty(t, env.Data.Versions[0].YAML)
	assert.NotEmpty(t, env.Data.Versions[0].RoleYAML)
	require.Len(t, env.Data.Secrets, 1)
	assert.Equal(t, sec.Name, env.Data.Secrets[0].Name)
	assert.True(t, env.Data.Secrets[0].HasValue)
}

func TestHAOpAMPDBSyncAcrossTwoReplicas(t *testing.T) {
	ctx := t.Context()
	replicaA, replicaB, org := newSharedStoreTwoReplicas(t)
	now := time.Now().UTC()
	replicaA.now = func() time.Time { return now }
	replicaB.now = func() time.Time { return now }

	// Stop when Start was never called must return immediately.
	require.NoError(t, replicaA.Stop(ctx))

	created, err := replicaA.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{
		Name:         "ha-prod",
		DataEndpoint: "http://ingest.internal:4318",
	})
	require.NoError(t, err)
	clusterModel, err := replicaB.AuthenticateBearerToken(ctx, "Bearer "+created.Token)
	require.NoError(t, err)
	tokenHash := collectorfleettypes.HashClusterToken(created.Token)

	// Agent 1 connects to Replica A; Agent 2 connects to Replica B.
	uid1, _ := valuer.MustNewUUID("01910000-0000-7000-8000-000000000001").MarshalBinary()
	uid2, _ := valuer.MustNewUUID("01910000-0000-7000-8000-000000000002").MarshalBinary()
	agentA := &haTestAgent{fleet: replicaA, session: &opampSession{cluster: clusterModel, tokenHash: tokenHash}, uid: uid1}
	agentB := &haTestAgent{fleet: replicaB, session: &opampSession{cluster: clusterModel, tokenHash: tokenHash}, uid: uid2}
	agentA.connect(ctx)
	agentB.connect(ctx)

	// 1. Admin applies Version 1 on Replica A. Round 1 size = 1, so ONLY agentA gets it immediately.
	ver1, err := replicaA.ApplyClusterConfig(ctx, org, "admin", created.ID)
	require.NoError(t, err)
	require.NotNil(t, agentA.config)
	assert.Nil(t, agentB.config)

	// Replica B syncs while agentA has not replied yet -> DB offered_config_hash enforces RoundSize(0)=1 across replicas!
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	assert.Nil(t, agentB.config, "Replica B must respect cross-replica RoundSize budget")

	// Agent A reports APPLIED -> now RoundSize(1)=6, so Replica B's next HA sync pushes Version 1 to agentB!
	agentA.reportApplied(ctx)
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	require.NotNil(t, agentB.config, "Replica B HA sync must deliver Version 1 created on Replica A")
	latest, err := replicaB.store.GetLatestConfigVersion(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, latest.DeliveryHash(""), hex.EncodeToString(agentB.config.GetConfigHash()))
	assert.Equal(t, 1, ver1.Version)

	// 2. Cross-replica remote restart with send failure -> retry succeeds after recovery, delivered exactly once!
	agentB.failRestart = true
	err = replicaA.RestartCollector(ctx, org, created.ID, formatInstanceUID(uid2))
	require.NoError(t, err)
	assert.Equal(t, 0, agentB.restartCount)
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	assert.Equal(t, 0, agentB.restartCount, "failed restart send must release claim for retry")
	agentB.failRestart = false
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	assert.Equal(t, 1, agentB.restartCount, "Replica B must retry and deliver queued restart command")
	// Second sync must NOT resend restart.
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	assert.Equal(t, 1, agentB.restartCount, "Restart must be delivered exactly once")

	// 2b. HTTP-polling collector (no WebSocket) must be rejected by RestartCollector.
	uidHTTP, _ := valuer.MustNewUUID("01910000-0000-7000-8000-000000000009").MarshalBinary()
	httpAgent := &haTestAgent{fleet: replicaB, session: &opampSession{cluster: clusterModel, tokenHash: tokenHash, isHTTP: true}, uid: uidHTTP}
	httpAgent.connect(ctx)
	require.Error(t, replicaA.RestartCollector(ctx, org, created.ID, formatInstanceUID(uidHTTP)))

	// 3. Cross-replica token revocation with snapshot safety: a session registered with the NEW token
	// stays connected while old-token sessions in the pre-read snapshot are evicted.
	rotated, err := replicaA.RotateClusterTokenWithGrace(ctx, org, created.ID, 0)
	require.NoError(t, err)
	newHash := collectorfleettypes.HashClusterToken(rotated.Token)
	uidNew, _ := valuer.MustNewUUID("01910000-0000-7000-8000-000000000003").MarshalBinary()
	agentNew := &haTestAgent{fleet: replicaB, session: &opampSession{cluster: clusterModel, tokenHash: newHash}, uid: uidNew}
	agentNew.connect(ctx)
	assert.False(t, agentB.disconnected)
	require.NoError(t, replicaB.SyncConnectedClustersOnce(ctx))
	assert.True(t, agentB.disconnected, "Replica B must disconnect idle session whose token was revoked on Replica A")
	assert.False(t, agentNew.disconnected, "Valid session authenticated with new token must stay connected")

	// 4. Verify Start / Healthy / Stop lifecycle runs cleanly without leaks.
	replicaB.haSyncInterval = 20 * time.Millisecond
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- replicaB.Start(runCtx) }()
	select {
	case <-replicaB.Healthy():
	case <-time.After(2 * time.Second):
		t.Fatal("replicaB did not become healthy")
	}
	require.NoError(t, replicaB.Stop(ctx))
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("replicaB.Start did not exit after Stop")
	}
}
