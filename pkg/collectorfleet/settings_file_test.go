package collectorfleet

import (
	"encoding/json"
	"testing"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fillFleet(t *testing.T, svc Service, org valuer.UUID) {
	t.Helper()
	ctx := t.Context()
	prod, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318", Labels: map[string]string{"env": "prod"}})
	require.NoError(t, err)
	staging, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "staging", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	for _, name := range []string{"token", "unused"} {
		_, err = svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{Name: name, Kind: collectorfleettypes.SecretKindUI, Value: "s3cr3t-value"})
		require.NoError(t, err)
	}
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Name: "api", ClusterIDs: []string{staging.ID.StringValue(), prod.ID.StringValue()},
		Spec: collectorfleettypes.PrometheusSourceSpec{Targets: []string{"api:9090"}, AuthKind: collectorfleettypes.AuthKindBearer, SecretName: "token"},
	})
	require.NoError(t, err)
	for _, name := range []string{"b", "a"} {
		_, err = svc.CreatePipeline(ctx, org, "admin@example.com", &collectorfleettypes.PostablePipeline{
			Signal: "metrics", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
				Name: name, Enabled: true, ClusterIDs: []string{prod.ID.StringValue()},
				MetricRules: []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropMetric, Match: "^go_"}},
			},
		})
		require.NoError(t, err)
	}
	_, err = svc.CreatePipeline(ctx, org, "admin@example.com", &collectorfleettypes.PostablePipeline{
		Signal: "logs", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
			Name: "noise", AllClusters: true,
			LogRules: []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleDrop, BodyMatch: "health"}},
		},
	})
	require.NoError(t, err)
}

func actions(result *collectorfleettypes.SettingsImportResult) map[string]string {
	out := map[string]string{}
	for _, change := range result.Changes {
		out[change.Kind+" "+change.Signal+change.Name] = change.Action
	}
	return out
}

func newFleetWithSecrets(t *testing.T) (Service, valuer.UUID, valuer.UUID) {
	t.Helper()
	svc, _, org, other := newTestFleet(t)
	cipher, err := NewSecretCipher(make([]byte, 32))
	require.NoError(t, err)
	svc.SetSecretCipher(cipher)
	return svc, org, other
}

func TestSettings_AnEmptyOrganizationGetsTheSame(t *testing.T) {
	svc, org, other := newFleetWithSecrets(t)
	ctx := t.Context()
	fillFleet(t, svc, org)
	exported, err := svc.ExportSettings(ctx, org, "")
	require.NoError(t, err)
	assert.NotContains(t, exported.YAML, "s3cr3t-value")
	assert.NotContains(t, exported.YAML, "unused")

	req := &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, DryRun: true}
	preview, err := svc.ImportSettings(ctx, other, "importer", req)
	require.NoError(t, err)
	assert.False(t, preview.Saved)
	assert.Equal(t, []string{"token"}, preview.MissingSecrets)
	assert.Equal(t, []collectorfleettypes.MissingCluster{{Name: "prod", CanCreate: true}, {Name: "staging", CanCreate: true}}, preview.MissingClusters)
	clusters, err := svc.ListClusters(ctx, other)
	require.NoError(t, err)
	assert.Empty(t, clusters, "a dry run saves nothing")

	req.DryRun = false
	_, err = svc.ImportSettings(ctx, other, "importer", req)
	require.ErrorContains(t, err, "token")
	clusters, err = svc.ListClusters(ctx, other)
	require.NoError(t, err)
	assert.Empty(t, clusters, "an import that fails saves nothing")

	req.SecretValues = map[string]string{"token": "another-value"}
	imported, err := svc.ImportSettings(ctx, other, "importer", req)
	require.NoError(t, err)
	assert.True(t, imported.Saved)
	assert.Equal(t, preview.Changes, imported.Changes)
	secondExport, err := svc.ExportSettings(ctx, other, "")
	require.NoError(t, err)
	assert.Equal(t, exported.YAML, secondExport.YAML)

	again, err := svc.ImportSettings(ctx, other, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML})
	require.NoError(t, err)
	assert.Empty(t, again.MissingSecrets)
	for _, change := range again.Changes {
		assert.Equal(t, collectorfleettypes.SettingsActionSame, change.Action, change)
	}
}

func TestSettings_OneSignalNeedsAClusterInsteadOfAMissingOne(t *testing.T) {
	svc, org, other := newFleetWithSecrets(t)
	ctx := t.Context()
	fillFleet(t, svc, org)
	exported, err := svc.ExportSettings(ctx, org, "metrics")
	require.NoError(t, err)
	assert.NotContains(t, exported.YAML, "noise")
	assert.NotContains(t, exported.YAML, "sources:")
	live, err := svc.CreateCluster(ctx, other, &collectorfleettypes.PostableCluster{Name: "live", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)

	preview, err := svc.ImportSettings(ctx, other, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, DryRun: true})
	require.NoError(t, err)
	assert.Equal(t, []collectorfleettypes.MissingCluster{{Name: "prod"}}, preview.MissingClusters)
	_, err = svc.ImportSettings(ctx, other, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML})
	require.ErrorContains(t, err, "prod")
	_, err = svc.ImportSettings(ctx, other, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, Clusters: map[string]string{"prod": "nowhere"}})
	require.ErrorContains(t, err, "nowhere")

	_, err = svc.ImportSettings(ctx, other, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, Clusters: map[string]string{"prod": "live"}})
	require.NoError(t, err)
	pipelines, err := svc.ListPipelines(ctx, other, "metrics")
	require.NoError(t, err)
	require.Len(t, pipelines, 2)
	assert.Equal(t, "b", pipelines[0].Name)
	assert.Equal(t, []string{live.ID.StringValue()}, pipelines[0].ClusterIDs)
	assert.Equal(t, "importer", pipelines[0].CreatedBy)
	assert.Equal(t, collectorfleettypes.PipelineStateNotApplied, pipelines[0].Clusters[0].State)
}

func TestSettings_ImportChangesOnlyWhatIsInTheFile(t *testing.T) {
	svc, org, _ := newFleetWithSecrets(t)
	ctx := t.Context()
	fillFleet(t, svc, org)
	result, err := svc.ImportSettings(ctx, org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: `
version: 1
clusters:
  - {name: prod, dataEndpoint: "http://ingest:4318", labels: {env: live}}
pipelines:
  - {signal: metrics, name: a, enabled: true, allClusters: true, metricRules: [{type: drop_metric, match: ^go_}]}
  - {signal: metrics, name: new, enabled: false, allClusters: false, metricRules: [{type: drop_metric, match: ^x_}]}
  - {signal: metrics, name: b, enabled: true, allClusters: false, clusters: [prod], metricRules: [{type: drop_metric, match: ^go_}]}
`})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"cluster prod": "change", "pipeline metricsa": "change", "pipeline metricsnew": "add", "pipeline metricsb": "same", "order metrics": "change",
	}, actions(result))
	assert.Equal(t, []string{"labels"}, result.Changes[0].Fields)
	assert.Equal(t, []string{"clusters"}, result.Changes[1].Fields)

	pipelines, err := svc.ListPipelines(ctx, org, "metrics")
	require.NoError(t, err)
	var names []string
	for _, pipeline := range pipelines {
		names = append(names, pipeline.Name)
	}
	assert.Equal(t, []string{"a", "new", "b"}, names)
	clusters, err := svc.ListClusters(ctx, org)
	require.NoError(t, err)
	assert.Len(t, clusters, 2, "what is not in the file stays")
}

func TestSettings_RefusesAFileThatWouldNotWork(t *testing.T) {
	svc, org, _ := newFleetWithSecrets(t)
	for name, test := range map[string]struct{ yaml, message string }{
		"cluster twice":        {`{version: 1, clusters: [{name: a}, {name: a}]}`, "twice"},
		"unknown secret":       {`{version: 1, sources: [{name: s, spec: {targets: ["a:1"], authKind: bearer, secretName: nope}}]}`, "nope"},
		"bad rule":             {`{version: 1, pipelines: [{signal: logs, name: p, allClusters: true, logRules: [{type: drop_log, bodyMatch: "("}]}]}`, `logs pipeline "p"`},
		"on without clusters":  {`{version: 1, pipelines: [{signal: logs, name: p, enabled: true, logRules: [{type: drop_log, bodyMatch: x}]}]}`, "must have clusters"},
		"rules of another one": {`{version: 1, pipelines: [{signal: logs, name: p, metricRules: [{type: drop_metric, match: x}]}]}`, "can only have rules for logs"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.ImportSettings(t.Context(), org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: test.yaml, DryRun: true})
			require.ErrorContains(t, err, test.message)
		})
	}
}

func TestMergeOrder(t *testing.T) {
	ids := make([]valuer.UUID, 5)
	for i := range ids {
		ids[i] = valuer.GenerateUUID()
	}
	a, b, c, x, n := ids[0], ids[1], ids[2], ids[3], ids[4]
	for _, test := range []struct{ current, imported, want []valuer.UUID }{
		{[]valuer.UUID{a, x, b}, []valuer.UUID{b, a}, []valuer.UUID{b, x, a}},
		{[]valuer.UUID{x}, []valuer.UUID{a, b}, []valuer.UUID{x, a, b}},
		{[]valuer.UUID{a, b, c}, []valuer.UUID{a, n, c}, []valuer.UUID{a, b, n, c}},
		{[]valuer.UUID{a}, nil, []valuer.UUID{a}},
	} {
		got, _ := json.Marshal(mergeOrder(test.current, test.imported))
		want, _ := json.Marshal(test.want)
		assert.JSONEq(t, string(want), string(got))
	}
}
