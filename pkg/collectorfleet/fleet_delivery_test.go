package collectorfleet

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func boolPtr(v bool) *bool { return &v }

func TestPipelineLabelSelector_DynamicClusterMatching(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	prod, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "prod-eu",
		DataEndpoint: "https://ingest.example.com:4318",
		Labels:       map[string]string{"env": "prod", "region": "eu-west"},
	})
	require.NoError(t, err)
	staging, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "staging-eu",
		DataEndpoint: "https://ingest.example.com:4318",
		Labels:       map[string]string{"env": "staging", "region": "eu-west"},
	})
	require.NoError(t, err)

	// Reject combining explicit clusters and label selector.
	_, err = svc.CreatePipeline(ctx, orgA, "admin@example.com", &collectorfleettypes.PostablePipeline{
		Signal: collectorfleettypes.PipelineSignalLogs,
		UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
			Name:          "invalid-both",
			Enabled:       true,
			ClusterIDs:    []string{prod.ID.StringValue()},
			LabelSelector: map[string]string{"env": "prod"},
			PipelineSpec: collectorfleettypes.PipelineSpec{
				Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepDrop, Where: "severity_text = 'DEBUG'"}},
			},
		},
	})
	require.Error(t, err)

	// Create label-scoped pipeline targeting env=prod.
	pipe, err := svc.CreatePipeline(ctx, orgA, "admin@example.com", &collectorfleettypes.PostablePipeline{
		Signal: collectorfleettypes.PipelineSignalLogs,
		UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
			Name:          "drop-prod-debug",
			Enabled:       true,
			AllClusters:   false,
			LabelSelector: map[string]string{"env": "prod"},
			PipelineSpec: collectorfleettypes.PipelineSpec{
				Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepDrop, Where: "severity_text = 'DEBUG'"}},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"env": "prod"}, pipe.LabelSelector)
	require.Len(t, pipe.Clusters, 1)
	assert.Equal(t, prod.ID, pipe.Clusters[0].ClusterID)

	// Applying prod includes the pipeline; staging does not.
	verProd, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", prod.ID)
	require.NoError(t, err)
	assert.Contains(t, verProd.YAML, "DEBUG")

	verStaging, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", staging.ID)
	require.NoError(t, err)
	assert.NotContains(t, verStaging.YAML, "DEBUG")

	// Updating staging labels to env=prod automatically includes it in the pipeline scope.
	_, err = svc.UpdateCluster(ctx, orgA, staging.ID, &collectorfleettypes.UpdatableCluster{
		Name:         "staging-eu",
		DataEndpoint: "https://ingest.example.com:4318",
		Labels:       map[string]string{"env": "prod", "region": "eu-west"},
	})
	require.NoError(t, err)

	listed, err := svc.ListPipelines(ctx, orgA, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Len(t, listed[0].Clusters, 2)

	// Round-trip export/import preserves labelSelector.
	exported, err := svc.ExportSettings(ctx, orgA, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	assert.Contains(t, exported.YAML, "labelSelector")
	assert.Contains(t, exported.YAML, "env: prod")
}

func TestSourceClusterOverrides_PauseAndTunePerCluster(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	prod, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "prod",
		DataEndpoint: "https://ingest.example.com:4318",
	})
	require.NoError(t, err)
	dev, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "dev",
		DataEndpoint: "https://ingest.example.com:4318",
	})
	require.NoError(t, err)

	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindPrometheus,
		Name:       "app-metrics",
		ClusterIDs: []string{prod.ID.StringValue(), dev.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:        []string{"default-app.internal:9090"},
			ScrapeInterval: "30s",
			Labels:         map[string]string{"tier": "web"},
		},
		ClusterOverrides: map[string]collectorfleettypes.SourceClusterOverride{
			prod.ID.StringValue(): {
				ScrapeInterval: "15s",
				Targets:        []string{"prod-app.internal:9090"},
				Labels:         map[string]string{"env": "prod"},
			},
			dev.ID.StringValue(): {
				Paused: true,
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, src.ClusterOverrides, 2)

	verProd, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", prod.ID)
	require.NoError(t, err)
	assert.Contains(t, verProd.YAML, "prod-app.internal:9090")
	assert.Contains(t, verProd.YAML, "scrape_interval: 15s")
	assert.Contains(t, verProd.YAML, "env: prod")
	assert.Contains(t, verProd.YAML, "tier: web")
	assert.NotContains(t, verProd.YAML, "default-app.internal:9090")

	verDev, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", dev.ID)
	require.NoError(t, err)
	assert.NotContains(t, verDev.YAML, "app-metrics")

	// Reject override referencing unassigned cluster.
	_, err = svc.UpdateSource(ctx, orgA, src.ID, &collectorfleettypes.UpdatableSource{
		Name:       "app-metrics",
		ClusterIDs: []string{prod.ID.StringValue()},
		Spec:       src.Spec,
		ClusterOverrides: map[string]collectorfleettypes.SourceClusterOverride{
			dev.ID.StringValue(): {Paused: true},
		},
	})
	require.Error(t, err)
}

func TestProcessorBundles_CRUDValidationAndOrgIsolation(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, orgB := newTestFleet(t)

	// Invalid step fails validation.
	_, err := svc.CreateBundle(ctx, orgA, "admin@example.com", &collectorfleettypes.PostableBundle{
		Signal: collectorfleettypes.PipelineSignalLogs,
		Name:   "bad-bundle",
		Steps:  []collectorfleettypes.PipelineStep{{Type: "does_not_exist"}},
	})
	require.Error(t, err)

	created, err := svc.CreateBundle(ctx, orgA, "admin@example.com", &collectorfleettypes.PostableBundle{
		Signal:      collectorfleettypes.PipelineSignalLogs,
		Name:        "Standard PII Masking",
		Description: "Masks emails and tokens",
		Steps: []collectorfleettypes.PipelineStep{
			{Type: collectorfleettypes.StepMask, Data: []string{"email", "card"}, MaskWith: "text"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "Standard PII Masking", created.Name)
	assert.Len(t, created.Steps, 1)

	// Duplicate name in same org & signal fails.
	_, err = svc.CreateBundle(ctx, orgA, "admin@example.com", &collectorfleettypes.PostableBundle{
		Signal: collectorfleettypes.PipelineSignalLogs,
		Name:   "Standard PII Masking",
		Steps:  created.Steps,
	})
	require.Error(t, err)

	// Org B cannot see or delete Org A's bundle.
	listB, err := svc.ListBundles(ctx, orgB, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	assert.Empty(t, listB)
	require.Error(t, svc.DeleteBundle(ctx, orgB, created.ID))

	listA, err := svc.ListBundles(ctx, orgA, collectorfleettypes.PipelineSignalLogs)
	require.NoError(t, err)
	require.Len(t, listA, 1)

	require.NoError(t, svc.DeleteBundle(ctx, orgA, created.ID))
	listAfter, err := svc.ListBundles(ctx, orgA, "")
	require.NoError(t, err)
	assert.Empty(t, listAfter)
}

func TestClusterDelivery_ProtocolQueuePauseExtraDestinationsAndRouting(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)
	cipher, err := NewSecretCipher([]byte("0123456789abcdef0123456789abcdef"))
	require.NoError(t, err)
	svc.SetSecretCipher(cipher)

	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "gateway-prod",
		DataEndpoint: "https://ingest.example.com:4317",
	})
	require.NoError(t, err)

	sec, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "ingest-token",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: "super-secret-ingest-key",
	})
	require.NoError(t, err)

	// Reject unsafe file path outside /var/lib/otelcol/ or /tmp/.
	_, err = svc.UpdateClusterDelivery(ctx, orgA, cluster.ID, &collectorfleettypes.ClusterDeliveryPayload{
		ExtraDestinations: []collectorfleettypes.ExtraDestination{
			{ID: "bad", Name: "Bad File", Kind: collectorfleettypes.ExtraDestKindFile, Signals: []string{"logs"}, FilePath: "/etc/passwd"},
		},
	})
	require.Error(t, err)

	// Configure gRPC + zstd + persistent queue + memory MiB + batch + secret header + 2 extra dests + routing rules.
	updated, err := svc.UpdateClusterDelivery(ctx, orgA, cluster.ID, &collectorfleettypes.ClusterDeliveryPayload{
		DestinationConfig: collectorfleettypes.DestinationConfig{
			Protocol:        collectorfleettypes.DestinationProtocolGRPC,
			Compression:     collectorfleettypes.CompressionZstd,
			QueueEnabled:    boolPtr(true),
			PersistentQueue: boolPtr(true),
			QueueSizeMB:     1024,
			NumConsumers:    8,
			MemoryLimitMiB:  1024,
			MemorySpikeMiB:  256,
			BatchSize:       4096,
			BatchMaxSize:    8192,
			BatchTimeout:    "2s",
			Headers:         map[string]string{"x-tenant": "core"},
			SecretName:      "ingest-token",
			SecretHeader:    "signoz-ingestion-key",
		},
		ExtraDestinations: []collectorfleettypes.ExtraDestination{
			{
				ID:       "archive",
				Name:     "Local Archive",
				Kind:     collectorfleettypes.ExtraDestKindFile,
				Signals:  []string{"logs"},
				FilePath: "/var/lib/otelcol/archive/errors.json",
			},
			{
				ID:      "kaf",
				Name:    "Audit Kafka",
				Kind:    collectorfleettypes.ExtraDestKindKafka,
				Signals: []string{"traces"},
				Brokers: []string{"kafka-1.internal:9092"},
				Topic:   "otel-error-traces",
			},
		},
		RoutingRules: []collectorfleettypes.RoutingRule{
			{
				ID:              "err-logs",
				Name:            "Archive error logs",
				Signal:          collectorfleettypes.PipelineSignalLogs,
				Condition:       "severity_text = 'ERROR'",
				DestinationIDs:  []string{"archive"},
				DropFromPrimary: false,
			},
			{
				ID:              "err-traces",
				Name:            "Move error traces to Kafka",
				Signal:          collectorfleettypes.PipelineSignalTraces,
				Condition:       "has_error = true",
				DestinationIDs:  []string{"kaf"},
				DropFromPrimary: true,
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.DestinationProtocolGRPC, updated.DestinationConfig.Protocol)
	assert.Len(t, updated.ExtraDestinations, 2)
	assert.Len(t, updated.RoutingRules, 2)

	// Deleting the secret referenced by destination must be blocked even before apply.
	require.Error(t, svc.DeleteSecret(ctx, orgA, sec.ID))

	// Apply and inspect rendered YAML structure.
	ver1, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", cluster.ID)
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(ver1.YAML), &doc))
	exporters := doc["exporters"].(map[string]any)
	assert.Contains(t, exporters, "otlp_grpc")
	assert.Contains(t, exporters, "file/dest_archive")
	assert.Contains(t, exporters, "kafka/dest_kaf")
	otlpGRPC := exporters["otlp_grpc"].(map[string]any)
	assert.Equal(t, "zstd", otlpGRPC["compression"])
	hdrs := otlpGRPC["headers"].(map[string]any)
	assert.Equal(t, "${file:/etc/signoz-secrets/ingest-token}", hdrs["signoz-ingestion-key"])

	connectors := doc["connectors"].(map[string]any)
	assert.Contains(t, connectors, "routing/logs")
	assert.Contains(t, connectors, "routing/traces")
	// Logs rule does not drop from primary, so its table pipelines include BOTH logs/primary and logs/dest_archive.
	logsRouter := connectors["routing/logs"].(map[string]any)
	logsTable := logsRouter["table"].([]any)[0].(map[string]any)
	assert.ElementsMatch(t, []any{"logs/primary", "logs/dest_archive"}, logsTable["pipelines"])
	// Traces rule drops from primary, so its table pipelines only include traces/dest_kaf.
	tracesRouter := connectors["routing/traces"].(map[string]any)
	tracesTable := tracesRouter["table"].([]any)[0].(map[string]any)
	assert.ElementsMatch(t, []any{"traces/dest_kaf"}, tracesTable["pipelines"])

	// Verify secret is fetched by collector token bundle!
	bundle, err := svc.FetchClusterSecrets(ctx, "Bearer "+cluster.Token)
	require.NoError(t, err)
	assert.Equal(t, "super-secret-ingest-key", bundle.Secrets["ingest-token"])

	// Now pause primary destination and confirm review diff detects destination change and renders nop for metrics.
	_, err = svc.UpdateClusterDelivery(ctx, orgA, cluster.ID, &collectorfleettypes.ClusterDeliveryPayload{
		DestinationConfig: collectorfleettypes.DestinationConfig{
			Protocol: collectorfleettypes.DestinationProtocolGRPC,
			Paused:   true,
		},
	})
	require.NoError(t, err)

	changes, err := svc.GetClusterChanges(ctx, orgA, cluster.ID, 0)
	require.NoError(t, err)
	var kinds []string
	for _, ch := range changes.Changes {
		kinds = append(kinds, ch.Kind)
	}
	assert.Contains(t, kinds, collectorfleettypes.ChangeKindDestination)
	assert.Contains(t, kinds, collectorfleettypes.ChangeKindRouting)

	ver2, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", cluster.ID)
	require.NoError(t, err)
	assert.Contains(t, ver2.YAML, "nop")
	assert.NotContains(t, ver2.YAML, "otlp_grpc:")
}
