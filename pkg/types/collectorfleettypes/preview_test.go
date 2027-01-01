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
	_, err := SimulateMetricsPreview(nil, []MetricProcessingRule{{Type: MetricRuleKeepLabel, Label: "env", Match: "http"}}, SampleSourceProvided)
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
	}, []TraceProcessingRule{
		{Type: TraceRuleTailSample, KeepErrors: true},
		{Type: TraceRuleTailSample, MinDurationMs: 500},
	}, SampleSourceProvided)
	require.NoError(t, err)
	var dropped []bool
	for _, diff := range resp.Diffs {
		dropped = append(dropped, diff.Dropped)
	}
	assert.Equal(t, []bool{false, false, false, false, true}, dropped)
	assert.Equal(t, 1, resp.DroppedCount)

	_, err = SimulateTracesPreview(nil, []TraceProcessingRule{{Type: TraceRuleTailSample}}, SampleSourceProvided)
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
