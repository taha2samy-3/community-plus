package collectorfleettypes

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompileLogRules(t *testing.T) {
	for name, tc := range map[string]struct {
		rule LogProcessingRule
		pass bool
	}{
		"drop by severity":          {LogProcessingRule{Type: LogRuleDrop, BelowSeverity: "INFO"}, true},
		"drop everything":           {LogProcessingRule{Type: LogRuleDrop}, false},
		"unknown severity":          {LogProcessingRule{Type: LogRuleDrop, BelowSeverity: "LOUD"}, false},
		"broken regex":              {LogProcessingRule{Type: LogRuleDrop, BodyMatch: "("}, false},
		"expansion":                 {LogProcessingRule{Type: LogRuleDrop, BodyMatch: "${env:HOME}"}, false},
		"keep by severity":          {LogProcessingRule{Type: LogRuleKeep, Service: "a", BelowSeverity: "INFO"}, false},
		"sample":                    {LogProcessingRule{Type: LogRuleSample, SamplePercent: 10}, true},
		"sample nothing":            {LogProcessingRule{Type: LogRuleSample}, false},
		"hide emails":               {LogProcessingRule{Type: LogRuleHideData, Data: LogDataEmail}, true},
		"hide unknown data":         {LogProcessingRule{Type: LogRuleHideData, Data: "x"}, false},
		"hide in one service":       {LogProcessingRule{Type: LogRuleHideData, Data: LogDataEmail, Service: "a"}, false},
		"custom without regex":      {LogProcessingRule{Type: LogRuleHideData, Data: LogDataCustom}, false},
		"custom matches empty text": {LogProcessingRule{Type: LogRuleHideData, Data: LogDataCustom, Pattern: "x*"}, false},
		"redact without key":        {LogProcessingRule{Type: LogRuleRedactAttribute}, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compileLogRules([]LogProcessingRule{tc.rule})
			assert.Equal(t, tc.pass, err == nil)
		})
	}
}

func TestSimulateLogsPreview(t *testing.T) {
	log := func(service string, severity int, body string, attributes map[string]any) LogSample {
		return LogSample{Timestamp: time.Unix(1, 0), ServiceName: service, SeverityNumber: severity, Body: body, Attributes: attributes}
	}
	resp, err := SimulateLogsPreview([]LogSample{
		log("pay", 5, "debug", nil),
		log("pay", 0, "no severity", nil),
		log("web", 9, "GET /health", nil),
		log("pay", 9, "paid by a@b.com with 4111 1111 1111 1111", map[string]any{"password": "hunter2", "ip": "10.0.0.7", "n": 1.0, "plan": "gold"}),
	}, []LogProcessingRule{
		// Dropping looks at the original text, whatever the order of the rules.
		{Type: LogRuleHideData, Data: LogDataEmail},
		{Type: LogRuleHideData, Data: LogDataCard},
		{Type: LogRuleHideData, Data: LogDataSecret},
		{Type: LogRuleHideData, Data: LogDataIPv4},
		{Type: LogRuleRedactAttribute, Key: "plan", Service: "pay"},
		{Type: LogRuleDrop, BelowSeverity: "INFO"},
		{Type: LogRuleDrop, Service: "web", BodyMatch: "/health$"},
	}, SampleSourceProvided)
	require.NoError(t, err)

	assert.Equal(t, 2, resp.DroppedCount)
	assert.InDelta(t, 50, resp.ReductionPercent, 0.01)
	assert.True(t, resp.Diffs[0].Dropped)
	assert.False(t, resp.Diffs[1].Dropped, "a log without a severity")
	assert.True(t, resp.Diffs[2].Dropped)
	assert.Equal(t, "paid by **** with ****", resp.Diffs[3].After.Body)
	assert.Equal(t, map[string]any{"password": "****", "ip": "****", "n": 1.0, "plan": "[REDACTED]"}, resp.Diffs[3].After.Attributes)
	assert.Equal(t, "hunter2", resp.Diffs[3].Before.Attributes["password"])
}

func TestLogRuleProcessors(t *testing.T) {
	processors := LogRuleProcessors([]LogProcessingRule{
		{Type: LogRuleDrop, Service: "web", BelowSeverity: "WARN", BodyMatch: `^x$`},
		{Type: LogRuleKeep, Service: "pay"},
		{Type: LogRuleSample, SamplePercent: 2.5, BodyMatch: "noise"},
		{Type: LogRuleRedactAttribute, Key: "k"},
		{Type: LogRuleHideData, Data: LogDataCustom, Pattern: "a$"},
	})
	var names []string
	for _, processor := range processors {
		names = append(names, processor.Name)
	}
	assert.Equal(t, []string{"filter/logs", "transform/logs_sample", "probabilistic_sampler/logs", "transform/logs", "redaction/logs"}, names)
	assert.Equal(t, map[string]any{"log_record": []string{
		`resource.attributes["service.name"] == "web" and severity_number > 0 and severity_number < 13 and IsMatch(body, "^x$$")`,
		`not (resource.attributes["service.name"] == "pay")`,
	}}, processors[0].Config["logs"])
	assert.Contains(t, processors[1].Config["log_statements"],
		`set(log.attributes["signoz.sampling.percent"], Double("2.5")) where log.attributes["signoz.sampling.percent"] == nil and IsMatch(log.body, "noise")`)
	assert.Equal(t, []string{"a$$"}, processors[4].Config["blocked_values"])
	assert.Empty(t, LogRuleProcessors(nil))
}

func TestLogKeptQueries(t *testing.T) {
	assert.Empty(t, LogKeptQueries([]LogProcessingRule{{Type: LogRuleHideData, Data: LogDataEmail}}))
	assert.Equal(t, []LogKeptQuery{
		{Filter: `NOT (body REGEXP 'it\'s \\d') AND (service.name = 'pay') AND (severity_number > 0 AND severity_number < 9)`, Percent: 10},
		{Filter: `NOT (body REGEXP 'it\'s \\d') AND (service.name = 'pay') AND NOT (severity_number > 0 AND severity_number < 9)`, Percent: 100},
	}, LogKeptQueries([]LogProcessingRule{
		{Type: LogRuleDrop, BodyMatch: `it's \d`},
		{Type: LogRuleSample, BelowSeverity: "INFO", SamplePercent: 10},
		{Type: LogRuleKeep, Service: "pay"},
	}))
	assert.Equal(t, []LogKeptQuery{{Percent: 10}}, LogKeptQueries([]LogProcessingRule{
		{Type: LogRuleSample, SamplePercent: 10}, {Type: LogRuleSample, SamplePercent: 50},
	}), "the first sample rule takes every log")
}
