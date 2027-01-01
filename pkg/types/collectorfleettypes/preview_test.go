package collectorfleettypes

import (
	"testing"
	"time"

	"github.com/prometheus/common/model"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/model/relabel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The YAML of the metric rules must do in Prometheus what the preview shows.
func TestMetricRules_YAMLDoesWhatThePreviewShows(t *testing.T) {
	samples := []MetricSample{
		{Name: "http_requests", Labels: map[string]string{"old": "v1", "pod": "a", "env": "prod"}},
		{Name: "http_errors", Labels: map[string]string{"env": "prod"}},
		{Name: "cpu", Labels: map[string]string{"old": "v2", "pod": "b"}},
	}
	for name, rules := range map[string][]MetricProcessingRule{
		"rename everywhere":      {{Type: MetricRuleRenameLabel, Label: "old", Target: "new"}},
		"rename in some metrics": {{Type: MetricRuleRenameLabel, Label: "old", Target: "new", Match: "^(http)_"}},
		"rename to itself":       {{Type: MetricRuleRenameLabel, Label: "old", Target: "old"}},
		"drop in some metrics":   {{Type: MetricRuleDropLabel, Label: "pod", Match: "http"}},
		"drop everywhere":        {{Type: MetricRuleDropLabel, Label: "pod"}},
		"keep labels":            {{Type: MetricRuleKeepLabel, Label: "^env$"}},
		"set a literal dollar":   {{Type: MetricRuleSetLabel, Label: "tier", Value: "a$1", Match: "cpu"}},
		"drop a metric":          {{Type: MetricRuleDropMetric, Match: "errors$"}},
		"keep a metric":          {{Type: MetricRuleKeepMetric, Match: "^cpu"}},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := SimulateMetricsPreview(samples, rules, SampleSourceProvided)
			require.NoError(t, err)
			configs := parseRelabelConfigs(t, resp.GeneratedYAML)
			for i, sample := range samples {
				in := map[string]string{"__name__": sample.Name}
				for k, v := range sample.Labels {
					in[k] = v
				}
				builder := labels.NewBuilder(labels.FromMap(in))
				kept := relabel.ProcessBuilder(builder, configs...)
				assert.Equal(t, !resp.Diffs[i].Dropped, kept)
				if !kept {
					continue
				}
				want := map[string]string{"__name__": sample.Name}
				for k, v := range resp.Diffs[i].After.Labels {
					want[k] = v
				}
				assert.Equal(t, want, builder.Labels().Map())
			}
		})
	}
}

func parseRelabelConfigs(t *testing.T, raw string) []*relabel.Config {
	t.Helper()
	var doc struct {
		Receivers struct {
			Prometheus struct {
				Config struct {
					ScrapeConfigs []struct {
						Relabel []map[string]any `yaml:"metric_relabel_configs"`
					} `yaml:"scrape_configs"`
				} `yaml:"config"`
			} `yaml:"prometheus"`
		} `yaml:"receivers"`
	}
	// The collector turns $$ into $ before Prometheus reads the config.
	require.NoError(t, yaml.Unmarshal([]byte(unescapeCollectorDollar(raw)), &doc))
	var configs []*relabel.Config
	for _, entry := range doc.Receivers.Prometheus.Config.ScrapeConfigs[0].Relabel {
		encoded, err := yaml.Marshal(entry)
		require.NoError(t, err)
		cfg := new(relabel.Config)
		require.NoError(t, yaml.Unmarshal(encoded, cfg))
		cfg.NameValidationScheme = model.UTF8Validation
		configs = append(configs, cfg)
	}
	return configs
}

func unescapeCollectorDollar(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		out = append(out, s[i])
		if s[i] == '$' && i+1 < len(s) && s[i+1] == '$' {
			i++
		}
	}
	return string(out)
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
	raw, err := buildTraceProcessorsYAML([]TraceProcessingRule{
		attribute(TraceRuleSetAttribute),
		attribute(TraceRuleRemoveAttribute),
		attribute(TraceRuleRenameAttribute),
		attribute(TraceRuleRedactAttribute),
		{Type: TraceRuleRemoveAttribute, Key: "k"},
	})
	require.NoError(t, err)
	var doc struct {
		Processors map[string]struct {
			Statements []string `yaml:"trace_statements"`
		} `yaml:"processors"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(raw), &doc))
	existing := ` where span.attributes["k"] != nil and` + scope[len(" where"):]
	assert.Equal(t, []string{
		`set(span.attributes["k"], "v$$1")` + scope,
		`delete_key(span.attributes, "k")` + scope,
		`set(span.attributes["t"], span.attributes["k"])` + existing,
		`delete_key(span.attributes, "k")` + scope,
		`set(span.attributes["k"], "[REDACTED]")` + existing,
		`delete_key(span.attributes, "k")`,
	}, doc.Processors["transform/traces"].Statements)
}
