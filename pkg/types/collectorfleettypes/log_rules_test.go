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
		"hide with a range":         {LogProcessingRule{Type: LogRuleHideData, Data: LogDataEmail, AttributeCondition: AttributeCondition{Attribute: "a", AttributeMin: new(1.0)}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compileLogRules([]LogProcessingRule{tc.rule})
			assert.Equal(t, tc.pass, err == nil)
		})
	}
	_, err := compileLogRules(make([]LogProcessingRule, maxPipelineRules+1))
	assert.ErrorContains(t, err, "at most 100 rules")
}

func TestHideLogData(t *testing.T) {
	rules, err := compileLogRules([]LogProcessingRule{{Type: LogRuleHideData, Data: LogDataSecret}, {Type: LogRuleHideData, Data: LogDataCard}})
	require.NoError(t, err)
	log := LogSample{Attributes: map[string]any{"card": 4111111111111111.0, "count": 7.0}, Resource: map[string]string{"db.password": "x", "k8s.cluster.name": "token=a"}}
	for _, key := range []string{"token", "refresh_token", "client_secret", "clientSecret", "http.request.header.x-api-key", "user.password", "Authorization", "aws_secret_access_key"} {
		log.Attributes[key] = "x"
	}
	for _, key := range []string{"input_tokens", "tokenizer", "author", "monkey"} {
		log.Attributes[key] = "kept"
	}
	after, _ := hideLogData(log, rules)
	for key, value := range after.Attributes {
		if log.Attributes[key] == "kept" || key == "count" {
			assert.Equal(t, log.Attributes[key], value, key)
		} else {
			assert.Equal(t, logDataMask, value, key)
		}
	}
	assert.Equal(t, map[string]string{"db.password": logDataMask, "k8s.cluster.name": "token=a"}, after.Resource)

	for text, want := range map[string]string{
		`refresh_token=abc next`:              "**** next",
		`{"client_secret": "abc", "n": 1}`:    `{****, "n": 1}`,
		`{"password":"a b,c;d&e \" f","n":1}`: `{****,"n":1}`,
		`password='a b, c' next`:              `**** next`,
		`token="cut off`:                      `****`,
		`{"m":"{\"token\":\"a b\"}"}`:         `{"m":"{\****}"}`,
		`a=1&token=abc&b=2`:                   `a=1&****&b=2`,
		`Authorization: Basic dXNlcjpwYXNz`:   "****",
		`used 5 tokens: fine`:                 `used 5 tokens: fine`,
	} {
		after, _ := hideLogData(LogSample{Body: text}, rules)
		assert.Equal(t, want, after.Body)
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
	for _, statement := range []string{
		`set(log.attributes["signoz.sampling.saved.signoz.sampling.percent"], log.attributes["signoz.sampling.percent"]) where log.attributes["signoz.sampling.percent"] != nil`,
		`delete_key(log.attributes, "sampling.threshold")`,
	} {
		assert.Contains(t, processors[1].Config["log_statements"], statement)
	}
	assert.Contains(t, processors[3].Config["log_statements"],
		`set(log.attributes["sampling.threshold"], log.attributes["signoz.sampling.saved.sampling.threshold"]) where log.attributes["signoz.sampling.saved.sampling.threshold"] != nil`)
	assert.Equal(t, true, processors[4].Config["redact_all_types"])
	statements := processors[1].Config["log_statements"].([]string)
	assert.Equal(t, `set(log.cache["percent"], Double("2.5")) where log.cache["percent"] == nil and IsMatch(log.body, "noise")`, statements[1],
		"the rule sees the attributes that the sampler replaces")
	assert.Equal(t, `set(log.attributes["signoz.sampling.percent"], log.cache["percent"]) where log.cache["percent"] != nil`, statements[len(statements)-1])
	assert.Equal(t, []string{"a$$"}, processors[4].Config["blocked_values"])
	assert.Empty(t, LogRuleProcessors(nil))
}

func TestLogKeptQueries(t *testing.T) {
	assert.Empty(t, LogKeptQueries([]LogProcessingRule{{Type: LogRuleHideData, Data: LogDataEmail}}))
	assert.Equal(t, []LogKeptQuery{
		{Filter: `(resource.service.name = 'pay') AND (log.severity_number > 0 AND log.severity_number < 9)`, Percent: 10},
		{Filter: `(resource.service.name = 'pay') AND (log.severity_number > 0 AND log.severity_number < 9) AND ((log.body REGEXP '(?-is)it\'s \\d'))`, Percent: -10},
		{Filter: `(resource.service.name = 'pay')`, Percent: 100},
		{Filter: `(resource.service.name = 'pay') AND ((log.body REGEXP '(?-is)it\'s \\d') OR (log.severity_number > 0 AND log.severity_number < 9))`, Percent: -100},
	}, LogKeptQueries([]LogProcessingRule{
		{Type: LogRuleDrop, BodyMatch: `it's \d`},
		{Type: LogRuleSample, BelowSeverity: "INFO", SamplePercent: 10},
		{Type: LogRuleKeep, Service: "pay"},
	}))
	assert.Equal(t, []LogKeptQuery{{Percent: 10}}, LogKeptQueries([]LogProcessingRule{
		{Type: LogRuleSample, SamplePercent: 10}, {Type: LogRuleSample, SamplePercent: 50},
	}), "the first sample rule takes every log")
}
