package collectorfleettypes

import (
	"testing"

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
	assert.Equal(t, []string{"memory_limiter", "filter/traces", "transform/traces", "tail_sampling", "resource/cluster", "batch"}, doc.Service.Pipelines["traces"].Processors)
	assert.Equal(t, []string{"memory_limiter", "resource/cluster", "batch"}, doc.Service.Pipelines["logs"].Processors)
}

func TestSameSignalRules(t *testing.T) {
	build := func(cluster CollectorCluster, rules ClusterRules) string {
		raw, _, err := BuildClusterCollectorYAML(cluster, nil, rules, nil)
		require.NoError(t, err)
		return raw
	}
	plain := build(CollectorCluster{Name: "prod"}, ClusterRules{})
	relabelled := build(CollectorCluster{Name: "prod", Labels: map[string]string{"region": "eu"}}, ClusterRules{})
	metrics := build(CollectorCluster{Name: "prod"}, ClusterRules{Metrics: []MetricProcessingRule{{Type: MetricRuleDropMetric, Match: "a"}}})
	other := build(CollectorCluster{Name: "prod"}, ClusterRules{Metrics: []MetricProcessingRule{{Type: MetricRuleDropMetric, Match: "b"}}})

	assert.True(t, SameSignalRules(plain, relabelled, PipelineSignalMetrics))
	assert.False(t, SameSignalRules(plain, metrics, PipelineSignalMetrics))
	assert.False(t, SameSignalRules(metrics, other, PipelineSignalMetrics))
	assert.True(t, SameSignalRules(plain, metrics, PipelineSignalTraces))
}
