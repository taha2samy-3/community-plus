package collectorfleettypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareVersions(t *testing.T) {
	build := func(cluster CollectorCluster, sources []ClusterConfigSource, pipelines ...VersionPipeline) CollectorConfigVersion {
		first, others, hash, err := BuildClusterConfigs(cluster, sources, nil, map[string]string{"db": "/etc/signoz-secrets/db"})
		require.NoError(t, err)
		return CollectorConfigVersion{YAML: first, RoleYAML: others, Hash: hash, PipelineRules: pipelines}
	}
	pipeline := func(id, rules string) VersionPipeline {
		return VersionPipeline{ID: id, Name: "name-" + id, Signal: PipelineSignalLogs, Rules: rules}
	}
	drop, mask := `{"steps":[{"type":"drop","where":"a = 1"}]}`, `{"steps":[{"type":"mask","data":["email"]}]}`
	scrape := func(target string) ClusterConfigSource {
		return ClusterConfigSource{Name: "app", Spec: SourceSpec{Targets: []string{target}, ScrapeInterval: "30s", MetricsPath: "/metrics", Scheme: "http", AuthKind: AuthKindNone}}
	}
	pods := ClusterConfigSource{Name: "pods", Kind: SourceKindKubernetesLogs}
	cluster := CollectorCluster{Name: "c", DataEndpoint: "http://a:4318"}
	moved := CollectorCluster{Name: "c", DataEndpoint: "http://b:4318", Labels: map[string]string{"env": "prod"}}

	changes, err := CompareVersions(
		build(cluster, []ClusterConfigSource{scrape("a:1"), pods}, pipeline("1", drop), pipeline("2", mask), pipeline("3", mask), pipeline("4", drop)),
		build(moved, []ClusterConfigSource{scrape("b:1")}, pipeline("1", mask), pipeline("3", mask), pipeline("2", mask), pipeline("5", drop)),
	)
	require.NoError(t, err)
	got := map[string]string{}
	for _, change := range changes {
		got[change.Kind+" "+change.Name] = change.Action
	}
	assert.Equal(t, map[string]string{
		"pipeline name-1": ChangeEdited, "pipeline name-2": ChangeMoved, "pipeline name-3": ChangeMoved, "pipeline name-4": ChangeRemoved, "pipeline name-5": ChangeAdded,
		"source app": ChangeEdited, "source pods": ChangeRemoved, "address http://b:4318": ChangeEdited, "labels ": ChangeEdited,
	}, got)
	assert.Equal(t, "drop", changes[0].Before.Steps[0].Type)
	assert.Equal(t, "mask", changes[0].After.Steps[0].Type)

	first, err := CompareVersions(CollectorConfigVersion{}, build(cluster, []ClusterConfigSource{pods}))
	require.NoError(t, err)
	assert.Equal(t, []VersionChange{{Kind: ChangeKindSource, Action: ChangeAdded, Name: "pods"}}, first)

	// Multi-target database sources collapse receiver/name/2 under source "pg".
	multiPG := ClusterConfigSource{Name: "pg", Kind: "postgresql", Spec: SourceSpec{Targets: []string{"a:5432", "b:5432"}, Username: "u", SecretName: "db", ScrapeInterval: "60s"}}
	multiDiff, err := CompareVersions(CollectorConfigVersion{}, build(cluster, []ClusterConfigSource{multiPG}))
	require.NoError(t, err)
	assert.Equal(t, []VersionChange{{Kind: ChangeKindSource, Action: ChangeAdded, Name: "pg"}}, multiDiff)

	// Changing only labels on a database source reports that source as changed.
	labeledPG := multiPG
	labeledPG.Spec.TargetLabels = map[string]map[string]string{"a:5432": {"db.role": "primary"}}
	labelDiff, err := CompareVersions(build(cluster, []ClusterConfigSource{multiPG}), build(cluster, []ClusterConfigSource{labeledPG}))
	require.NoError(t, err)
	assert.Equal(t, []VersionChange{{Kind: ChangeKindSource, Action: ChangeEdited, Name: "pg"}}, labelDiff)

	same := build(cluster, nil)
	changes, err = CompareVersions(same, same)
	require.NoError(t, err)
	assert.Empty(t, changes)
	for range 20 {
		host := []ClusterConfigSource{{Name: "host", Kind: SourceKindHostMetrics, Spec: SourceSpec{ScrapeInterval: "60s"}}}
		changes, err = CompareVersions(build(cluster, host), build(cluster, host))
		require.NoError(t, err)
		assert.Empty(t, changes)
	}
	older := same
	older.Hash = "x"
	changes, err = CompareVersions(older, same)
	require.NoError(t, err)
	assert.Equal(t, []VersionChange{{Kind: ChangeKindOther, Action: ChangeEdited}}, changes)
}

func TestRounds(t *testing.T) {
	assert.Equal(t, []int{}, Rounds(0))
	assert.Equal(t, []int{1}, Rounds(1))
	assert.Equal(t, []int{1, 2}, Rounds(3))
	assert.Equal(t, []int{1, 5, 19}, Rounds(25))
}
