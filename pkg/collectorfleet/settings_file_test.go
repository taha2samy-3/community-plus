package collectorfleet

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fillFleet(t *testing.T, svc Service, org valuer.UUID) {
	t.Helper()
	ctx := t.Context()
	staging, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "staging", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	prod, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318", Labels: map[string]string{"env": "prod"}})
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
		"bad cluster":          {`{version: 1, clusters: [{name: first}, {name: second, dataEndpoint: nope}]}`, `cluster "second"`},
		"on without clusters":  {`{version: 1, pipelines: [{signal: logs, name: p, enabled: true, logRules: [{type: drop_log, bodyMatch: x}]}]}`, "must have clusters"},
		"file name twice":      {`{version: 1, secrets: [{name: a, kind: k8s, fileName: x}, {name: b, kind: k8s, fileName: x}]}`, "same file name"},
		"password in a target": {`{version: 1, sources: [{name: s, spec: {targets: ["u:hunter2@a:1"]}}]}`, "cannot have a username or password"},
		"rules of another one": {`{version: 1, pipelines: [{signal: logs, name: p, enabled: false, metricRules: [{type: drop_metric, match: x}]}]}`, "can only have rules for logs"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.ImportSettings(t.Context(), org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: test.yaml, DryRun: true})
			require.ErrorContains(t, err, test.message)
			assert.NotContains(t, err.Error(), "hunter2")
		})
	}
}

func TestSettings_RefusesToSaveAfterAnotherChange(t *testing.T) {
	svc, org, _ := newFleetWithSecrets(t)
	ctx := t.Context()
	fillFleet(t, svc, org)
	exported, err := svc.ExportSettings(ctx, org, "")
	require.NoError(t, err)
	preview, err := svc.ImportSettings(ctx, org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, DryRun: true})
	require.NoError(t, err)

	pipelines, err := svc.ListPipelines(ctx, org, "logs")
	require.NoError(t, err)
	_, err = svc.SwitchPipeline(ctx, org, pipelines[0].ID, "somebody", true)
	require.NoError(t, err)
	req := &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, Revision: preview.Revision}
	_, err = svc.ImportSettings(ctx, org, "importer", req)
	require.True(t, errors.Ast(err, errors.TypeAlreadyExists), err)

	preview, err = svc.ImportSettings(ctx, org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: exported.YAML, DryRun: true})
	require.NoError(t, err)
	req.Revision = preview.Revision
	_, err = svc.ImportSettings(ctx, org, "importer", req)
	require.NoError(t, err)
}

func TestSettings_SecretsOfAnotherPlace(t *testing.T) {
	svc, org, _ := newFleetWithSecrets(t)
	ctx := t.Context()
	prod, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	_, err = svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{Name: "ca", Kind: collectorfleettypes.SecretKindUI, FileName: "here.pem", Value: "x"})
	require.NoError(t, err)
	_, err = svc.ImportSettings(ctx, org, "importer", &collectorfleettypes.SettingsImportRequest{YAML: `
version: 1
secrets: [{name: ca, kind: ui, fileName: there.pem}]
sources:
  - {name: api, clusters: [prod], spec: {targets: ["api:1"], scheme: https, authKind: mtls, caFile: /etc/signoz-secrets/there.pem, certFile: /etc/signoz-secrets/mounted.crt, keyFile: /etc/signoz-secrets/mounted.key}}
`})
	require.NoError(t, err)
	sources, err := svc.ListSources(ctx, org)
	require.NoError(t, err)
	assert.Equal(t, "/etc/signoz-secrets/here.pem", sources[0].Spec.CAFile)
	assert.Equal(t, "/etc/signoz-secrets/mounted.crt", sources[0].Spec.CertFile)
	assert.True(t, sources[0].Enabled, "on when the file does not say")

	_, err = svc.ApplyClusterConfig(ctx, org, "admin", prod.ID)
	require.NoError(t, err)
	early := &collectorfleettypes.SettingsImportRequest{DryRun: true, YAML: `{version: 1, secrets: [{name: new, kind: ui, fileName: mounted.key}]}`}
	_, err = svc.ImportSettings(ctx, org, "importer", early)
	require.ErrorContains(t, err, "before you apply")

	saved, err := svc.ImportSettings(ctx, org, "importer", &collectorfleettypes.SettingsImportRequest{
		YAML: `{version: 1, secrets: [{name: padded, kind: " UI ", fileName: padded}]}`, SecretValues: map[string]string{"padded": "x"},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"padded"}, saved.MissingSecrets)

	svc.SetSecretCipher(nil)
	early.YAML = `{version: 1, secrets: [{name: new, kind: ui, fileName: new}]}`
	_, err = svc.ImportSettings(ctx, org, "importer", early)
	require.ErrorContains(t, err, EnvSecretsKey)
}

func TestImportHandler_RefusesMoreThanOneObject(t *testing.T) {
	svc, handler, org, _ := newTestFleet(t)
	ctx := authtypes.NewContextWithClaims(t.Context(), authtypes.Claims{OrgID: org.StringValue(), Email: "admin@example.com"})
	send := func(body io.Reader) int {
		recorder := httptest.NewRecorder()
		handler.ImportSettings(recorder, httptest.NewRequest(http.MethodPost, "/", body).WithContext(ctx))
		return recorder.Code
	}
	valid := `{"yaml": "{version: 1, clusters: [{name: a}]}"}`
	assert.Equal(t, http.StatusBadRequest, send(strings.NewReader(valid+" {}")))
	assert.Equal(t, http.StatusBadRequest, send(strings.NewReader(`{"yaml": "`+strings.Repeat("x", maxImportBodySize)+`"}`)))
	clusters, err := svc.ListClusters(ctx, org)
	require.NoError(t, err)
	assert.Empty(t, clusters)
	assert.Equal(t, http.StatusOK, send(strings.NewReader(valid)))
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

type postgresError struct{ state string }

func (postgresError) Error() string      { return "could not serialize access" }
func (e postgresError) SQLState() string { return e.state }

func TestRunInTx_ConcurrentChangeIsAConflict(t *testing.T) {
	svc, _, _, _ := newTestFleet(t)
	for state, conflict := range map[string]bool{"40001": true, "40P01": true, "23505": false} {
		err := svc.(*service).store.RunInTx(t.Context(), func(context.Context) error { return postgresError{state} })
		require.Error(t, err)
		assert.Equal(t, conflict, errors.Ast(err, errors.TypeAlreadyExists), state)
	}
}
