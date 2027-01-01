package collectorfleettypes

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestCollectorPipeline_SetRejectsWhatCollectorsCannotRun(t *testing.T) {
	rule := []MetricProcessingRule{{Type: MetricRuleDropMetric, Match: "^go_"}}
	for name, tc := range map[string]struct {
		signal string
		req    UpdatablePipeline
		pass   bool
	}{
		"metrics":      {PipelineSignalMetrics, UpdatablePipeline{Name: "a", MetricRules: rule}, true},
		"logs":         {PipelineSignalLogs, UpdatablePipeline{Name: "a", LogRules: []LogProcessingRule{{Type: LogRuleDrop, Service: "a"}}}, true},
		"no name":      {PipelineSignalMetrics, UpdatablePipeline{Name: " ", MetricRules: rule}, false},
		"no rules":     {PipelineSignalMetrics, UpdatablePipeline{Name: "a"}, false},
		"wrong signal": {PipelineSignalTraces, UpdatablePipeline{Name: "a", MetricRules: rule}, false},
		"broken regex": {PipelineSignalMetrics, UpdatablePipeline{Name: "a", MetricRules: []MetricProcessingRule{{Type: MetricRuleDropMetric, Match: "("}}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			pipeline := CollectorPipeline{Signal: tc.signal}
			assert.Equal(t, tc.pass, pipeline.Set(tc.req) == nil)
		})
	}
}

func TestBuildClusterCollectorYAML_RunsThePipelinesOfTheCluster(t *testing.T) {
	here, elsewhere := valuer.GenerateUUID(), valuer.GenerateUUID()
	pipeline := func(signal, rules string, enabled bool, clusters ...string) CollectorPipeline {
		return CollectorPipeline{Signal: signal, Rules: rules, Enabled: enabled, AllClusters: len(clusters) == 0, ClusterIDs: clusters}
	}
	rules, err := RulesForCluster([]CollectorPipeline{
		pipeline(PipelineSignalMetrics, `[{"type":"drop_metric","match":"first"}]`, true),
		pipeline(PipelineSignalMetrics, `[{"type":"drop_metric","match":"second"}]`, true, here.StringValue()),
		pipeline(PipelineSignalMetrics, `[{"type":"drop_metric","match":"off"}]`, false),
		pipeline(PipelineSignalMetrics, `[{"type":"drop_metric","match":"other"}]`, true, elsewhere.StringValue()),
		pipeline(PipelineSignalTraces, `[{"type":"drop_span","nameMatch":"health"},{"type":"redact_attribute","key":"k"},{"type":"tail_sample","samplePercent":10}]`, true),
		pipeline(PipelineSignalLogs, `[{"type":"hide_data","data":"email"}]`, true),
	}, here)
	require.NoError(t, err)
	raw, _, err := BuildClusterCollectorYAML(CollectorCluster{Name: "prod"}, nil, rules, nil)
	require.NoError(t, err)

	var doc struct {
		Processors map[string]struct {
			Metrics struct {
				Metric []string `yaml:"metric"`
			} `yaml:"metrics"`
		} `yaml:"processors"`
		Service struct {
			Pipelines map[string]struct {
				Processors []string `yaml:"processors"`
			} `yaml:"pipelines"`
		} `yaml:"service"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))
	assert.Equal(t, []string{`IsMatch(name, "first")`, `IsMatch(name, "second")`}, doc.Processors["filter/metrics"].Metrics.Metric)
	assert.Equal(t, []string{"memory_limiter", "filter/metrics", "resource/cluster", "batch"}, doc.Service.Pipelines["metrics"].Processors)
	assert.Equal(t, []string{"memory_limiter", "resource/cluster", "filter/traces", "transform/traces", "tail_sampling", "batch"}, doc.Service.Pipelines["traces"].Processors)
	assert.Equal(t, []string{"memory_limiter", "resource/cluster", "redaction/logs", "resource/cluster_name", "batch"}, doc.Service.Pipelines["logs"].Processors)
}

func TestCollectorPipeline_StatusIn(t *testing.T) {
	pipeline := CollectorPipeline{Identifiable: types.Identifiable{ID: valuer.GenerateUUID()}, Rules: "[1]", Enabled: true, AllClusters: true}
	off := pipeline
	off.Enabled = false
	edited := pipeline
	edited.Rules = "[2]"
	with := func(p CollectorPipeline) *CollectorConfigVersion {
		return &CollectorConfigVersion{Pipelines: map[string]string{p.ID.StringValue(): "0:" + p.Revision()}}
	}
	without := &CollectorConfigVersion{}

	for name, tc := range map[string]struct {
		pipeline        CollectorPipeline
		latest, running *CollectorConfigVersion
		rollout         string
		state, failure  string
		shown           bool
	}{
		"never applied":                 {pipeline, nil, nil, "", PipelineStateNotApplied, "", true},
		"waits":                         {pipeline, with(pipeline), without, VersionStateSent, VersionStateSent, "broken", true},
		"failed":                        {pipeline, with(pipeline), without, VersionStateFailed, VersionStateFailed, "broken", true},
		"another change failed":         {pipeline, with(pipeline), with(pipeline), VersionStateFailed, VersionStateApplied, "", true},
		"edited":                        {edited, with(pipeline), with(pipeline), VersionStateApplied, PipelineStateNotApplied, "", true},
		"off but running":               {off, with(pipeline), with(pipeline), VersionStateApplied, PipelineStateRemoving, "", true},
		"off, and the removal failed":   {off, without, with(pipeline), VersionStateFailed, PipelineStateRemovalFailed, "broken", true},
		"off before a collector had it": {off, with(pipeline), without, VersionStatePending, PipelineStateRemoving, "", true},
		"off":                           {off, without, without, VersionStateApplied, PipelineStateRemoving, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			status, shown := tc.pipeline.StatusIn(PipelineRollout{Latest: tc.latest, Running: tc.running, State: tc.rollout, Error: "broken"})
			assert.Equal(t, tc.shown, shown)
			assert.Equal(t, tc.state, status.State)
			assert.Equal(t, tc.failure, status.Error)
		})
	}
}

func TestSnapshotPipelines_MoveOutsideTheCluster_IsTheSame(t *testing.T) {
	prod, test := valuer.GenerateUUID(), valuer.GenerateUUID()
	pipeline := func(signal string, cluster valuer.UUID) CollectorPipeline {
		p := CollectorPipeline{Signal: signal, Enabled: true, Rules: "[]", ClusterIDs: []string{cluster.StringValue()}}
		p.ID = valuer.GenerateUUID()
		return p
	}
	first, second := pipeline(PipelineSignalMetrics, prod), pipeline(PipelineSignalMetrics, prod)
	elsewhere, traces := pipeline(PipelineSignalMetrics, test), pipeline(PipelineSignalTraces, prod)

	before := SnapshotPipelines([]CollectorPipeline{elsewhere, traces, first, second}, prod)

	assert.Equal(t, before, SnapshotPipelines([]CollectorPipeline{first, second, elsewhere, traces}, prod))
	assert.NotEqual(t, before, SnapshotPipelines([]CollectorPipeline{second, first, elsewhere, traces}, prod))
}
