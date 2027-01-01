package collectorfleettypes

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricRuleProcessors(t *testing.T) {
	processors := MetricRuleProcessors([]MetricProcessingRule{
		{Type: MetricRuleDropMetric, Match: `^go_\w+$`},
		{Type: MetricRuleKeepMetric, Match: "http"},
		{Type: MetricRuleDropLabel, Label: "pod"},
		{Type: MetricRuleDropLabel, Label: "pod", Match: "^http"},
		{Type: MetricRuleKeepLabel, Label: "^env$"},
		{Type: MetricRuleRenameLabel, Label: "old", Target: "new"},
		{Type: MetricRuleRenameLabel, Label: "old", Target: "old"},
		{Type: MetricRuleSetLabel, Label: "tier", Value: "a$1"},
		{Type: MetricRuleSetLabel, Label: "tier", Value: "web", Match: "^http"},
	})
	assert.Equal(t, []NamedProcessor{
		{Name: "filter/metrics", Config: map[string]any{
			"error_mode": "ignore",
			"metrics": map[string]any{"metric": []string{
				`IsMatch(name, "^go_\\w+$$")`,
				`not (IsMatch(name, "http"))`,
			}},
		}},
		{Name: "transform/metrics", Config: map[string]any{
			"error_mode": "ignore",
			"metric_statements": []string{
				`delete_key(datapoint.attributes, "pod")`,
				`delete_key(resource.attributes, "pod")`,
				`delete_key(datapoint.attributes, "pod") where IsMatch(metric.name, "^http")`,
				`keep_matching_keys(datapoint.attributes, "^env$$")`,
				`keep_matching_keys(resource.attributes, "^env$$")`,
				`set(datapoint.attributes["new"], datapoint.attributes["old"]) where datapoint.attributes["old"] != nil`,
				`delete_key(datapoint.attributes, "old")`,
				`set(resource.attributes["new"], resource.attributes["old"]) where resource.attributes["old"] != nil`,
				`delete_key(resource.attributes, "old")`,
				`set(datapoint.attributes["tier"], "a$$1")`,
				`set(resource.attributes["tier"], "a$$1") where resource.attributes["tier"] != nil`,
				`set(datapoint.attributes["tier"], "web") where IsMatch(metric.name, "^http")`,
			},
		}},
	}, processors)
}

func TestMetricRules_KeepLabelRejectsMatch(t *testing.T) {
	_, err := SimulateMetricsPreview(nil, DraftPipeline([]MetricProcessingRule{{Type: MetricRuleKeepLabel, Label: "env", Match: "http"}}), SampleSourceProvided)
	assert.Error(t, err)
}

func TestTailSample_DecidesForWholeTraces(t *testing.T) {
	start := time.Now()
	resp, err := SimulateTracesPreview([]TraceSampleSpan{
		{TraceID: "mixed", SpanID: "1", StatusCode: "ERROR", DurationMs: 1, Timestamp: start},
		{TraceID: "mixed", SpanID: "2", StatusCode: "OK", DurationMs: 1, Timestamp: start},
		{TraceID: "slow", SpanID: "3", StatusCode: "OK", DurationMs: 300, Timestamp: start},
		{TraceID: "slow", SpanID: "4", StatusCode: "OK", DurationMs: 300, Timestamp: start.Add(300 * time.Millisecond)},
		{TraceID: "fast", SpanID: "5", StatusCode: "OK", DurationMs: 1, Timestamp: start},
	}, DraftPipeline([]TraceProcessingRule{
		{Type: TraceRuleTailSample, KeepErrors: true},
		{Type: TraceRuleTailSample, MinDurationMs: 500},
	}), SampleSourceProvided)
	require.NoError(t, err)
	var dropped []bool
	for _, diff := range resp.Diffs {
		dropped = append(dropped, diff.Dropped)
	}
	assert.Equal(t, []bool{false, false, false, false, true}, dropped)
	assert.Equal(t, 1, resp.DroppedCount)

	_, err = SimulateTracesPreview(nil, DraftPipeline([]TraceProcessingRule{{Type: TraceRuleTailSample}}), SampleSourceProvided)
	assert.Error(t, err)
}

func TestTraceRules_YAMLKeepsTheScope(t *testing.T) {
	scope := ` where resource.attributes["service.name"] == "pay" and IsMatch(span.name, "^GET")`
	attribute := func(ruleType string) TraceProcessingRule {
		return TraceProcessingRule{Type: ruleType, Service: "pay", NameMatch: "^GET", Key: "k", Target: "t", Value: "v$1"}
	}
	processors := TraceRuleProcessors([]TraceProcessingRule{
		attribute(TraceRuleSetAttribute),
		attribute(TraceRuleRemoveAttribute),
		attribute(TraceRuleRenameAttribute),
		attribute(TraceRuleRedactAttribute),
		{Type: TraceRuleRemoveAttribute, Key: "k"},
	})
	existing := ` where span.attributes["k"] != nil and` + scope[len(" where"):]
	assert.Equal(t, []string{
		`set(span.attributes["k"], "v$$1")` + scope,
		`delete_key(span.attributes, "k")` + scope,
		`set(span.attributes["t"], span.attributes["k"])` + existing,
		`delete_key(span.attributes, "k")` + scope,
		`set(span.attributes["k"], "[REDACTED]")` + existing,
		`delete_key(span.attributes, "k")`,
	}, processors[0].Config["trace_statements"])
}

func TestTraceSample_ChoosesTheSameTracesAsTheCollector(t *testing.T) {
	// What tail_sampling of collector 0.167.0 kept at 12.5%.
	assert.True(t, inTraceSample("d23f0824128b2f330c5c7fd0a6a3a450", 12.5))
	assert.False(t, inTraceSample("6513270e269e0d37f2a74de452e6b438", 12.5))
	assert.False(t, inTraceSample("9531985d5d9dc9f81818e811892f902b", 12.5))
	assert.True(t, inTraceSample("6513270e269e0d37f2a74de452e6b438", 100))
}

func TestTailSample_RoundsTheDurationUp(t *testing.T) {
	rules := []TraceProcessingRule{{Type: TraceRuleTailSample, MinDurationMs: 1.5}}
	resp, err := SimulateTracesPreview([]TraceSampleSpan{{TraceID: "a", DurationMs: 1.6}, {TraceID: "b", DurationMs: 2}}, DraftPipeline(rules), SampleSourceProvided)
	require.NoError(t, err)
	assert.True(t, resp.Diffs[0].Dropped)
	assert.False(t, resp.Diffs[1].Dropped)
	assert.Contains(t, resp.GeneratedYAML, "threshold_ms: 2")
}

func TestMetricRules_WithANameLeaveTheResourceAlone(t *testing.T) {
	samples := []MetricSample{{Name: "http_requests", Labels: map[string]string{"service.name": "pay", "path": "/"}}}
	rule := func(label, match string) []MetricProcessingRule {
		return []MetricProcessingRule{{Type: MetricRuleDropLabel, Label: label, Match: match}}
	}
	for _, tc := range []struct {
		label, match string
		left         map[string]string
	}{
		{"service.name", "^http_", map[string]string{"service.name": "pay", "path": "/"}},
		{"service.name", "", map[string]string{"path": "/"}},
		{"path", "^http_", map[string]string{"service.name": "pay"}},
	} {
		resp, err := SimulateMetricsPreview(samples, DraftPipeline(rule(tc.label, tc.match)), SampleSourceProvided)
		require.NoError(t, err)
		assert.Equal(t, tc.left, resp.Diffs[0].After.Labels)
	}
}

func TestTailSample_RunsWhereItStands(t *testing.T) {
	spans := []TraceSampleSpan{
		{TraceID: "a", SpanID: "1", Name: "/health", StatusCode: "ERROR"},
		{TraceID: "a", SpanID: "2", Name: "work", StatusCode: "OK", Attributes: map[string]any{"k": "v"}},
	}
	drop := TraceProcessingRule{Type: TraceRuleDropSpan, NameMatch: "^/health"}
	redact := TraceProcessingRule{Type: TraceRuleRedactAttribute, Key: "k"}
	sample := TraceProcessingRule{Type: TraceRuleTailSample, KeepErrors: true}
	for name, tc := range map[string]struct {
		rules      []TraceProcessingRule
		kept       int
		processors []string
	}{
		"drop first":   {[]TraceProcessingRule{drop, sample, redact}, 0, []string{"filter/traces", "tail_sampling", "transform/traces"}},
		"sample first": {[]TraceProcessingRule{redact, sample, drop}, 1, []string{"transform/traces", "tail_sampling", "filter/traces"}},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := SimulateTracesPreview(spans, DraftPipeline(tc.rules), SampleSourceProvided)
			require.NoError(t, err)
			assert.Equal(t, tc.kept, resp.AfterCount)
			if tc.kept > 0 {
				assert.Equal(t, "[REDACTED]", resp.Diffs[1].After.Attributes["k"])
			}
			var names []string
			for _, processor := range TraceRuleProcessors(tc.rules) {
				names = append(names, processor.Name)
			}
			assert.Equal(t, tc.processors, names)
		})
	}
}

func TestCompileTraceRules_TailSampleCannotUseAnAttribute(t *testing.T) {
	_, err := compileTraceRules([]TraceProcessingRule{{Type: TraceRuleTailSample, KeepErrors: true, AttributeCondition: AttributeCondition{Attribute: "a"}}})
	assert.ErrorContains(t, err, "whole traces cannot be chosen by an attribute")
}

func TestMetricsPreview_KeepsTheLabelsOfTheCluster(t *testing.T) {
	clusters := []CollectorCluster{{Name: "prod", Labels: map[string]string{"env": "live", "team": "core"}}}
	samples := []MetricSample{
		{Name: "up", Labels: map[string]string{"k8s.cluster.name": "prod", "env": "live", "pod": "a"}},
		{Name: "up", Labels: map[string]string{"k8s.cluster.name": "elsewhere", "env": "live", "pod": "a"}},
	}
	resp, err := SimulateMetricsPreview(samples, DraftPipeline([]MetricProcessingRule{{Type: MetricRuleKeepLabel, Label: "^pod$"}}), SampleSourceProvided, clusters...)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"k8s.cluster.name": "prod", "env": "live", "pod": "a"}, resp.Diffs[0].After.Labels)

	input := []MetricSample{{Name: "up", Labels: map[string]string{"k8s.cluster.name": "prod", "env": "dev"}}}
	dropEnv := []MetricProcessingRule{{Type: MetricRuleDropLabel, Label: "env"}}
	given, err := SimulateMetricsPreview(input, DraftPipeline(dropEnv), SampleSourceProvided, clusters...)
	require.NoError(t, err)
	assert.Equal(t, "live", given.Diffs[0].After.Labels["env"], "the collector writes its own value")
	stored, err := SimulateMetricsPreview(input, DraftPipeline(dropEnv), SampleSourceLive, clusters...)
	require.NoError(t, err)
	assert.NotContains(t, stored.Diffs[0].After.Labels, "env", "the stored value is not from the cluster")
	assert.Equal(t, map[string]string{"pod": "a"}, resp.Diffs[1].After.Labels)
}

func TestTailSample_SlowTraceLimit(t *testing.T) {
	for ms, ok := range map[float64]bool{maxSlowTraceMs: true, maxSlowTraceMs + 1: false, 1e300: false} {
		_, err := SimulateTracesPreview(nil, DraftPipeline([]TraceProcessingRule{{Type: TraceRuleTailSample, MinDurationMs: ms}}), SampleSourceProvided)
		assert.Equal(t, ok, err == nil, ms)
	}
}
