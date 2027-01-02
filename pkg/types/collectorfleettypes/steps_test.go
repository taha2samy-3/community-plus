package collectorfleettypes

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompilePipeline(t *testing.T) {
	for name, tc := range map[string]struct {
		signal string
		spec   PipelineSpec
		err    string
	}{
		"unknown step":                 {PipelineSignalLogs, stepsOf("", PipelineStep{Type: "x"}), `no step of type "x"`},
		"step of another signal":       {PipelineSignalMetrics, stepsOf("", PipelineStep{Type: StepMask}), "does not work on metrics"},
		"drop everything":              {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDrop}), "drop everything"},
		"keep without a condition":     {PipelineSignalLogs, stepsOf("a = 1", PipelineStep{Type: StepKeep}), "what to keep"},
		"broken filter":                {PipelineSignalLogs, stepsOf("a =", PipelineStep{Type: StepDrop}), "filter: "},
		"function in a filter":         {PipelineSignalLogs, stepsOf("has(body.a, 1)", PipelineStep{Type: StepDrop}), "cannot check"},
		"text for a number":            {PipelineSignalLogs, stepsOf("severity_number = 'x'", PipelineStep{Type: StepDrop}), "needs a number"},
		"order of text":                {PipelineSignalLogs, stepsOf("a > 'x'", PipelineStep{Type: StepDrop}), "needs a number"},
		"number without end":           {PipelineSignalLogs, stepsOf("a < 99999999999999999999", PipelineStep{Type: StepDrop}), "too large"},
		"number above all":             {PipelineSignalLogs, stepsOf("severity_number = 1e999", PipelineStep{Type: StepDrop}), "too large"},
		"duration above all":           {PipelineSignalTraces, stepsOf("duration_ms > 1e13", PipelineStep{Type: StepDrop}), "too large"},
		"broken regex":                 {PipelineSignalLogs, stepsOf("a REGEXP '('", PipelineStep{Type: StepDrop}), "invalid regex"},
		"expansion in a filter":        {PipelineSignalLogs, stepsOf("a = '${env:HOME}'", PipelineStep{Type: StepDrop}), "not allowed"},
		"expansion in a value":         {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{fixed("a", "${env:HOME}")}}), "not allowed"},
		"a field of stored spans":      {PipelineSignalTraces, stepsOf("http_method = 'GET'", PipelineStep{Type: StepDrop}), "only exists in stored spans"},
		"trace duration in a filter":   {PipelineSignalTraces, stepsOf("trace_duration_ms > 1", PipelineStep{Type: StepDrop}), "only the rules of a sample step"},
		"trace shorter than":           {PipelineSignalTraces, stepsOf("", PipelineStep{Type: StepSample, Rules: []SampleRule{{Where: "trace_duration_ms < 5"}}}), "alone or joined with AND"},
		"trace duration in OR":         {PipelineSignalTraces, stepsOf("", PipelineStep{Type: StepSample, Rules: []SampleRule{{Where: "trace_duration_ms > 5 OR has_error = true"}}}), "alone or joined with AND"},
		"sample everything":            {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSample}), "keeps everything"},
		"sample too much":              {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSample, Percent: new(101.0)}), "between 0 and 100"},
		"sample rule without a filter": {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSample, Rules: []SampleRule{{}}}), "needs a condition"},
		"limit of spans for logs":      {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSample, MaxSpansPerSecond: 1}), "only traces"},
		"mask nothing":                 {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepMask}), "which data to hide"},
		"mask unknown data":            {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepMask, Data: []string{"x"}}), `no data of type "x"`},
		"mask an empty text":           {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepMask, Patterns: []string{"a*"}}), "must not match an empty text"},
		"regex without names":          {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatRegex, Pattern: `(\d+)`}), "name the parts"},
		"rename the cluster":           {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{fixed("k8s.cluster.name", "x")}}), "name of the cluster"},
		"change the duration":          {PipelineSignalTraces, stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{fixed("duration_ms", "1")}}), "cannot be changed"},
		"remove from some of a resource": {PipelineSignalLogs, stepsOf("severity_number < 9", PipelineStep{Type: StepRemove, Fields: []StepField{{From: "k8s.pod.name"}}}),
			"belongs to all data of its resource"},
		"combine pods":                    {PipelineSignalMetrics, stepsOf("", PipelineStep{Type: StepRemove, Combine: "sum", Fields: []StepField{{From: "k8s.pod.name"}}}), "cannot be combined"},
		"rename a metric by a label":      {PipelineSignalMetrics, stepsOf("pod = 'a'", PipelineStep{Type: StepRenameMetric, Fields: []StepField{field("a", "b")}}), "one name for all its series"},
		"not a number":                    {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{{To: "a", Value: "x", ValueType: "number"}}}), "is not a number"},
		"a value and a field":             {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{{To: "a", From: "b", Value: "x"}}}), "not both"},
		"unknown severity":                {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSeverity, From: "a", Values: []StepValue{{From: []string{"x"}, To: "LOUD"}}}), `severity "LOUD"`},
		"a wrong step that is turned off": {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDrop, Disabled: true}), "step 1"},
		"csv without headers":             {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatCSV}), "CSV column names"},
		"csv multi-char delimiter":        {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatCSV, CSVHeaders: []string{"a"}, CSVDelimiter: "::"}), "single character"},
		"csv duplicate headers":           {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatCSV, CSVHeaders: []string{"a", "a"}}), `duplicate CSV column name "a"`},
		"severity filter trace":           {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepSeverityFilter, MinSeverity: "TRACE"}), "minSeverity must be DEBUG"},
		"delete empty without fields":     {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDeleteEmpty}), "add a field"},
		"delete empty with onlyListed":    {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDeleteEmpty, OnlyListed: true, Fields: []StepField{{From: "a"}}}), "onlyListed is not supported"},
		"dedup bad interval":              {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDedup, Interval: "500ms"}), "between 1s and 10m"},
		"dedup resource exclude":          {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepDedup, ExcludeFields: []string{"resource.service.name"}}), "cannot be excluded from deduplication"},
		"cumulative with filter":          {PipelineSignalMetrics, stepsOf("service.name = 'pay'", PipelineStep{Type: StepCumulativeToDelta}), "use includeMetrics or excludeMetrics"},
		"logs to metrics bad name":        {PipelineSignalLogs, stepsOf("", PipelineStep{Type: StepLogsToMetrics, MetricName: "123-bad"}), "valid metric name"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compilePipeline(tc.signal, "", tc.spec)
			assert.ErrorContains(t, err, tc.err)
		})
	}
	_, err := compilePipeline(PipelineSignalLogs, "", PipelineSpec{Steps: make([]PipelineStep, maxPipelineSteps+1)})
	assert.ErrorContains(t, err, "at most 100 steps")
}

func TestUpgradeRules(t *testing.T) {
	for name, tc := range map[string]struct{ signal, rules, steps string }{
		"logs": {PipelineSignalLogs, `[
			{"type":"hide_data","data":"email"},
			{"type":"drop_log","service":"it's","belowSeverity":"INFO","bodyMatch":"\\d$"},
			{"type":"keep_log","attribute":"size","attributeMin":1,"attributeMax":2.5},
			{"type":"sample_log","service":"a","samplePercent":10},
			{"type":"sample_log","samplePercent":50},
			{"type":"sample_log","service":"b","samplePercent":5},
			{"type":"sample_log","samplePercent":70},
			{"type":"redact_attribute","key":"k"},
			{"type":"parse_regex","pattern":"(?P<a>x)","key":"line"},
			{"type":"rename_attribute","key":"k","target":"k"}]`, `[
			{"type":"mask","data":["email"]},
			{"type":"drop","where":"resource.service.name = 'it\\'s' AND severity_number < 9 AND body REGEXP '\\\\d$'"},
			{"type":"keep","where":"size >= 1 AND size <= 2.5"},
			{"type":"sample","rules":[{"where":"resource.service.name = 'a'","percent":10}],"percent":50},
			{"type":"set","fields":[{"to":"attribute.k","value":"[REDACTED]","ifExists":"only"}]},
			{"type":"parse","format":"regex","from":"attribute.line","pattern":"(?P<a>x)"}]`},
		"traces": {PipelineSignalTraces, `[
			{"type":"tail_sample","keepErrors":true,"samplePercent":5},
			{"type":"drop_span","nameMatch":"health"},
			{"type":"tail_sample","minDurationMs":1.5,"samplePercent":10}]`, `[
			{"type":"sample","rules":[{"where":"has_error = true","percent":100},{"where":"trace_duration_ms >= 2","percent":100}],"percent":10},
			{"type":"drop","where":"name REGEXP 'health'"}]`},
		"a sample of all traces": {PipelineSignalTraces, `[{"type":"tail_sample","samplePercent":100}]`, `[]`},
		"metrics": {PipelineSignalMetrics, `[
			{"type":"drop_metric","match":"^go_"},
			{"type":"drop_label","label":"pod","match":"^http"},
			{"type":"keep_label","label":"^env$"},
			{"type":"rename_label","label":"a","target":"b"},
			{"type":"set_label","label":"k8s.cluster.name","value":"x"},
			{"type":"set_label","label":"tier","value":"web"}]`, `[
			{"type":"drop","where":"metric_name REGEXP '^go_'"},
			{"type":"remove","where":"metric_name REGEXP '^http'","fields":[{"from":"attribute.pod"}]},
			{"type":"remove","pattern":"^env$","onlyListed":true,"includeResource":true},
			{"type":"rename","fields":[{"from":"attribute.a","to":"attribute.b"},{"from":"resource.a","to":"resource.b"}]},
			{"type":"set","fields":[{"to":"attribute.k8s.cluster.name","value":"x"}]},
			{"type":"set","fields":[{"to":"attribute.tier","value":"web"},{"to":"resource.tier","value":"web","ifExists":"only"}]}]`},
	} {
		t.Run(name, func(t *testing.T) {
			pipeline := CollectorPipeline{Signal: tc.signal, Rules: tc.rules}
			spec, err := pipeline.Spec()
			require.NoError(t, err)
			encoded, err := json.Marshal(spec.Steps)
			require.NoError(t, err)
			assert.JSONEq(t, tc.steps, string(encoded))
			_, err = compilePipeline(tc.signal, "", spec)
			assert.NoError(t, err)
		})
	}
	_, err := CollectorPipeline{Signal: PipelineSignalLogs, Rules: `[{"type":"x"}]`}.Spec()
	assert.Error(t, err)
}

func TestMask_FindsSecrets(t *testing.T) {
	compiled, err := compilePipeline(PipelineSignalLogs, "", stepsOf("", PipelineStep{Type: StepMask, Data: []string{LogDataSecret, LogDataCard, LogDataIPv6, LogDataPhone, LogDataIBAN}}))
	require.NoError(t, err)
	mask := compiled.steps[0].hide
	for _, key := range []string{"token", "refresh_token", "client_secret", "clientSecret", "http.request.header.x-api-key", "user.password", "Authorization", "aws_secret_access_key"} {
		assert.Equal(t, maskText, mask(key, "x"), key)
	}
	for _, key := range []string{"input_tokens", "tokenizer", "author", "monkey"} {
		assert.Equal(t, "x", mask(key, "x"), key)
	}
	for text, want := range map[string]string{
		`refresh_token=abc next`:                  "**** next",
		`{"client_secret": "abc", "n": 1}`:        `{****, "n": 1}`,
		`{"password":"a b,c;d&e \" f","n":1}`:     `{****,"n":1}`,
		`password='a b, c' next`:                  `**** next`,
		`token="cut off`:                          `****`,
		`{"m":"{\"token\":\"a b\"}"}`:             `{"m":"{\****}"}`,
		`a=1&token=abc&b=2`:                       `a=1&****&b=2`,
		`Authorization: Basic dXNlcjpwYXNz`:       "****",
		`used 5 tokens: fine`:                     `used 5 tokens: fine`,
		`from 2001:db8::ff00:42:8329 at 10:20:30`: `from **** at 10:20:30`,
		`call +20 100 123 4567 now`:               `call **** now`,
		`to DE89 3704 0044 0532 0130 00.`:         `to ****.`,
		`order 20261231120000`:                    `order 20261231120000`,
	} {
		assert.Equal(t, want, mask("", text))
	}
}

func TestSimulatePreview_Counts(t *testing.T) {
	var logs []Record
	var weights []float64
	for i := range 200 {
		level := "info"
		if i%4 == 0 {
			level = "debug"
		}
		logs = append(logs, Record{Body: strconv.Itoa(i), Attributes: map[string]any{"level": level}, Resource: map[string]string{"service.name": "pay", clusterNameAttribute: "eu"}})
		weights = append(weights, 10)
	}
	spec := stepsOf("service.name = 'pay'",
		PipelineStep{Type: StepDrop, Where: "level = 'debug'"},
		PipelineStep{Type: StepDrop, Where: "level = 'info'", Disabled: true},
		PipelineStep{Type: StepSet, Fields: []StepField{fixed("seen", "1")}},
		PipelineStep{Type: StepSample, Percent: new(1.0)},
		PipelineStep{Type: StepSample, Percent: new(0.1)},
	)
	data := PreviewData{Source: SampleSourceLive, Records: logs, Weights: weights, Total: 5000}
	resp, err := SimulatePreview(PipelineSignalLogs, data, []PreviewPipeline{{Draft: true, Spec: spec}}, 10)
	require.NoError(t, err)
	assert.InDelta(t, 5000, resp.Total, 0.01)
	assert.InDelta(t, 2000, resp.Arrived, 0.01)
	require.Len(t, resp.Steps, 4)
	for i, want := range []PreviewStepCount{
		{Step: 1, Arrived: 2000, Dropped: 500, Left: 1500},
		{Step: 3, Arrived: 1500, Changed: 1500, Left: 1500},
		{Step: 4, Arrived: 1500, Dropped: 1485, Left: 15},
		{Step: 5, Arrived: 15, Dropped: 14.985, Left: 0.015},
	} {
		assert.Equal(t, want.Step, resp.Steps[i].Step)
		assert.InDeltaSlice(t, []float64{want.Arrived, want.Changed, want.Dropped, want.Left}, []float64{resp.Steps[i].Arrived, resp.Steps[i].Changed, resp.Steps[i].Dropped, resp.Steps[i].Left}, 0.0001)
	}
	assert.InDelta(t, 3000.015, resp.Stored, 0.0001)
	assert.Len(t, resp.Samples, 10)

	running := []PreviewPipeline{{Draft: true, Spec: spec, Done: func(cluster string, step PipelineStep) bool { return step.Type == StepSample }}}
	resp, err = SimulatePreview(PipelineSignalLogs, data, running, 10)
	require.NoError(t, err)
	assert.InDelta(t, 1500, resp.Steps[3].Left, 0.01, "the stored logs are the sample")
	dropped := 0
	for _, sample := range resp.Samples {
		if sample.Dropped {
			dropped++
			assert.Equal(t, []PreviewStep{{Step: 1, Text: "matches the condition", Dropped: true}}, sample.Events)
		} else {
			assert.Equal(t, []PreviewStep{{Step: 3, Fields: []string{"attribute.seen"}}}, sample.Events)
		}
	}
	assert.Equal(t, 5, dropped, "both kinds are shown")
}

func TestSimulatePreview_RunsTheOtherPipelines(t *testing.T) {
	logs := []Record{caseLog("pay", 9, "a", nil), caseLog("web", 9, "b", nil)}
	set := func(value string) PipelineSpec {
		return stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{fixed("v", value)}})
	}
	resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: logs}, []PreviewPipeline{
		{PreviewTarget: PreviewTarget{ID: "1", Name: "first"}, Spec: stepsOf("", PipelineStep{Type: StepDrop, Where: "service.name = 'web'"})},
		{PreviewTarget: PreviewTarget{ID: "2", Name: "elsewhere"}, Spec: set("x"), RunsIn: func(cluster string) bool { return cluster != "prod" }},
		{Draft: true, Spec: set("mine")},
		{PreviewTarget: PreviewTarget{ID: "3", Name: "last"}, Spec: set("theirs")},
	}, 10)
	require.NoError(t, err)
	assert.InDelta(t, 2, resp.Total, 0)
	assert.InDelta(t, 1, resp.Arrived, 0)
	require.Len(t, resp.Samples, 1)
	assert.Equal(t, "theirs", resp.Samples[0].After.Attributes["v"])
	assert.Equal(t, []PreviewStep{{Step: 1, Fields: []string{"attribute.v"}}, {PipelineID: "3", Pipeline: "last", Step: 1, Fields: []string{"attribute.v"}}}, resp.Samples[0].Events)
	assert.NotContains(t, resp.GeneratedYAML, "theirs")
}

func TestSimulatePreview_CombinesSeries(t *testing.T) {
	data := PreviewData{Records: casePoints}
	remove := PipelineStep{Type: StepRemove, Fields: []StepField{{From: "pod"}}}
	resp, err := SimulatePreview(PipelineSignalMetrics, data, []PreviewPipeline{{Draft: true, Spec: stepsOf("metric_name = 'http_requests'", remove)}}, 10)
	require.NoError(t, err)
	assert.Equal(t, PreviewStepCount{Step: 1, Arrived: 3, Changed: 3, Merged: 1, Left: 2}, resp.Steps[0])
	assert.Len(t, resp.Notes, 1, "nothing adds the values together")

	remove.Combine = "sum"
	resp, err = SimulatePreview(PipelineSignalMetrics, data, []PreviewPipeline{{Draft: true, Spec: stepsOf("metric_name = 'http_requests'", remove)}}, 10)
	require.NoError(t, err)
	assert.Empty(t, resp.Notes)
	assert.InDelta(t, 4, resp.Stored, 0)
	assert.InDelta(t, 3, *resp.Samples[0].After.Value, 0)
	assert.True(t, resp.Samples[1].Merged)
	assert.InDelta(t, 2, *resp.Samples[1].Before.Value, 0)
}

func TestTraceSample_ChoosesTheSameTracesAsTheCollector(t *testing.T) {
	// What tail_sampling of collector 0.167.0 kept at 12.5%.
	assert.True(t, inTraceSample("default-hash-seed", "d23f0824128b2f330c5c7fd0a6a3a450", 12.5))
	assert.False(t, inTraceSample("default-hash-seed", "6513270e269e0d37f2a74de452e6b438", 12.5))
	assert.False(t, inTraceSample("default-hash-seed", "9531985d5d9dc9f81818e811892f902b", 12.5))
	assert.True(t, inTraceSample("default-hash-seed", "6513270e269e0d37f2a74de452e6b438", 100))
}

func TestStoredFilter(t *testing.T) {
	for filter, want := range map[string]string{
		"":                                 "",
		"service.name = 'pay'":             `resource.service.name IN ('pay')`,
		"resource.service.name = 'it\\'s'": `resource.service.name IN ('it\'s')`,
		"team = 'a'":                       `(attribute.team:string IN ('a') OR resource.team IN ('a'))`,
		"NOT attribute.a = 'b'":            "",
		"attribute.a = 'b' AND NOT c = 1":  `attribute.a:string IN ('b')`,
		"attribute.a = 'b' OR NOT c = 1":   "",
		"attribute.a = 1":                  `(attribute.a:string IN ('1') OR attribute.a:number IN (1))`,
		"body.a = 1":                       "",
		"severity_number < 9":              "log.severity_number > 0 AND log.severity_number < 9",
		"body CONTAINS 'a.b'":              `log.body REGEXP '(?-is)(?i)a\\.b'`,
	} {
		t.Run(filter, func(t *testing.T) {
			got, err := PreviewRequest{PipelineSpec: PipelineSpec{Filter: filter}}.FilterExpression(PipelineSignalLogs)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
	matchers, err := PromMatchers(`metric_name LIKE 'http%' AND pod != 'a.b' AND code EXISTS AND (a = 1 OR b = 2)`)
	require.NoError(t, err)
	assert.Equal(t, []string{`__name__=~"(?s:.*)(?:(?s)^http.*(?:[.](?:bucket|count|sum|min|max|quantile))?$)(?s:.*)"`, `"pod"!~"a\\.b"`, `"code"!=""`}, matchers)
}

func TestTimeStep_RefusesWhatACollectorCannotRead(t *testing.T) {
	for name, tc := range map[string]PipelineStep{
		"digits":                {Format: "2026-%m-%d"},
		"an unknown directive":  {Format: "%Y %Q"},
		"a fraction on its own": {Format: "%S%f"},
		"half a directive":      {Format: "%Y-%"},
		"an unknown zone":       {Format: "auto", Timezone: "Mars/Base"},
		"no layout":             {Format: "yyyy-MM-dd"},
	} {
		t.Run(name, func(t *testing.T) {
			tc.Type, tc.From = StepTime, "ts"
			_, err := compilePipeline(PipelineSignalLogs, "", stepsOf("", tc))
			assert.Error(t, err)
		})
	}
}

func TestTimeStep_WithoutAYear_IsNotInTheFuture(t *testing.T) {
	layouts, err := timeLayouts("%b %d %H:%M:%S", "")
	require.NoError(t, err)
	for _, at := range []time.Time{time.Now().UTC().AddDate(0, 0, -1), time.Now().UTC().AddDate(0, 2, 0)} {
		read, err := layouts[0].read(at.Format("Jan 02 15:04:05"))
		require.NoError(t, err)
		assert.Equal(t, at.Format("Jan 02 15:04:05"), read.Format("Jan 02 15:04:05"))
		assert.True(t, read.Before(time.Now().AddDate(0, 0, 7)), read)
	}
}

func TestNewSteps_PreviewAndCompiledYAML(t *testing.T) {
	t.Run("dedup collapses matching logs within interval", func(t *testing.T) {
		base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
		records := []Record{
			{Timestamp: base, Body: "db timeout", SeverityNumber: 17, SeverityText: "ERROR", Attributes: map[string]any{"request.id": "r1", "env": "prod"}},
			{Timestamp: base.Add(10 * time.Second), Body: "db timeout", SeverityNumber: 17, SeverityText: "ERROR", Attributes: map[string]any{"request.id": "r2", "env": "prod"}},
			{Timestamp: base.Add(90 * time.Second), Body: "db timeout", SeverityNumber: 17, SeverityText: "ERROR", Attributes: map[string]any{"request.id": "r3", "env": "prod"}},
			{Timestamp: base.Add(12 * time.Second), Body: "ok", SeverityNumber: 9, SeverityText: "INFO", Attributes: map[string]any{"env": "prod"}},
		}
		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Source: SampleSourceSnapshot, Records: records}, []PreviewPipeline{{
			ID: "p1", Draft: true,
			Spec: stepsOf("", PipelineStep{
				Type: StepDedup, Interval: "30s", LogCountAttribute: "dedup_count",
				ExcludeFields: []string{"request.id"}, Where: "severity_number >= 13",
			}),
		}}, 20)
		require.NoError(t, err)
		assert.Equal(t, SampleSourceSnapshot, resp.SampleSource)
		assert.InDelta(t, 4, resp.Total, 0)
		assert.InDelta(t, 3, resp.Stored, 0)
		assert.InDelta(t, 1, resp.Steps[0].Merged, 0)
		assert.Equal(t, float64(2), resp.Samples[0].After.Attributes["dedup_count"])
		assert.NotContains(t, resp.Samples[0].After.Attributes, "request.id")
		assert.True(t, resp.Samples[1].Merged)
		assert.Equal(t, float64(1), resp.Samples[2].After.Attributes["dedup_count"])
		assert.Contains(t, resp.GeneratedYAML, "log_dedup/")
		assert.Contains(t, resp.GeneratedYAML, "timestamp_mode: preserved")
	})

	t.Run("severity_filter drops below min with keepWhere bypass", func(t *testing.T) {
		records := []Record{
			caseLog("api", 5, "debug prod", map[string]any{"env": "prod"}),
			caseLog("api", 5, "debug dev", map[string]any{"env": "dev"}),
			caseLog("api", 0, "text debug", map[string]any{"env": "prod"}),
			caseLog("api", 0, "unassigned severity", map[string]any{"env": "prod"}),
			caseLog("api", 9, "info ok", map[string]any{"env": "prod"}),
		}
		records[2].SeverityText = "DEBUG"
		step := PipelineStep{Type: StepSeverityFilter, MinSeverity: "INFO", KeepWhere: "env = 'dev'"}
		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: records}, []PreviewPipeline{{ID: "p1", Draft: true, Spec: stepsOf("", step)}}, 20)
		require.NoError(t, err)
		assert.InDelta(t, 5, resp.Total, 0)
		assert.InDelta(t, 2, resp.Stored, 0)
		assert.InDelta(t, 3, resp.Steps[0].Dropped, 0)
		dropped, err := DroppedFilter(PipelineSignalLogs, "", step)
		require.NoError(t, err)
		assert.Equal(t, "", dropped, "OR with NOT safely widens DroppedFilter to empty")
	})

	t.Run("delete_empty removes empty strings, lists, and maps only", func(t *testing.T) {
		records := []Record{
			caseLog("api", 9, "msg", map[string]any{"a": "", "b": []any{}, "c": map[string]any{}, "d": 0.0, "e": false, "f": "keep"}),
		}
		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: records}, []PreviewPipeline{{
			ID: "p1", Draft: true,
			Spec: stepsOf("", PipelineStep{Type: StepDeleteEmpty, Fields: []StepField{{From: "a"}, {From: "b"}, {From: "c"}, {From: "d"}, {From: "e"}, {From: "f"}}}),
		}}, 20)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"d": 0.0, "e": false, "f": "keep"}, resp.Samples[0].After.Attributes)
	})

	t.Run("parse csv and xml extract structured fields", func(t *testing.T) {
		records := []Record{
			caseLog("api", 9, `10.0.0.1,GET,200`, nil),
			caseLog("api", 9, `<root><action>login</action><meta><ok>true</ok></meta></root>`, nil),
		}
		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: records}, []PreviewPipeline{{
			ID: "p1", Draft: true,
			Spec: stepsOf("",
				PipelineStep{Type: StepParse, Format: ParseFormatCSV, CSVHeaders: []string{"ip", "method", "status"}},
				PipelineStep{Type: StepParse, Format: ParseFormatXML, Prefix: "xml."},
			),
		}}, 20)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"ip": "10.0.0.1", "method": "GET", "status": "200"}, resp.Samples[0].After.Attributes)
		assert.Equal(t, map[string]any{"xml.root.action": "login", "xml.root.meta.ok": "true"}, resp.Samples[1].After.Attributes)
		assert.Contains(t, resp.GeneratedYAML, "ParseCSV(")
		assert.Contains(t, resp.GeneratedYAML, "ParseSimplifiedXML(")
	})

	t.Run("logs_to_metrics wires count connector into standalone role YAML", func(t *testing.T) {
		spec := stepsOf("", PipelineStep{Type: StepLogsToMetrics, MetricName: "log.errors.count", Description: "Errors", Where: "severity_number >= 17", GroupBy: []string{"service.name"}})
		raw, err := json.Marshal(spec)
		require.NoError(t, err)
		processors, err := ProcessorsForCluster([]CollectorPipeline{{Signal: PipelineSignalLogs, Enabled: true, AllClusters: true, Rules: string(raw)}}, valuer.GenerateUUID())
		require.NoError(t, err)
		config, _, _, err := BuildClusterConfigs(CollectorCluster{Name: "c", DataEndpoint: "http://signoz:4318"}, nil, processors, nil)
		require.NoError(t, err)
		assert.Contains(t, config, "connectors:")
		assert.Contains(t, config, "count/")
		assert.Contains(t, config, "metrics/logs_count:")

		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: []Record{caseLog("pay", 17, "err", nil), caseLog("pay", 9, "ok", nil)}}, []PreviewPipeline{{ID: "p1", Draft: true, Spec: spec}}, 20)
		require.NoError(t, err)
		require.NotEmpty(t, resp.Notes)
		assert.Contains(t, resp.Notes[0], "log.errors.count")
	})

	t.Run("cumulative_to_delta emits canonical processor name", func(t *testing.T) {
		val := 5.0
		resp, err := SimulatePreview(PipelineSignalMetrics, PreviewData{Records: []Record{casePoint("http_requests_total", val, nil, nil)}}, []PreviewPipeline{{
			ID: "p1", Draft: true,
			Spec: stepsOf("", PipelineStep{Type: StepCumulativeToDelta, IncludeMetrics: []string{"http_requests_total"}, MaxStaleness: "1h"}),
		}}, 20)
		require.NoError(t, err)
		assert.Contains(t, resp.GeneratedYAML, "cumulative_to_delta/")
		assert.Contains(t, resp.GeneratedYAML, "match_type: strict")
		assert.NotEmpty(t, resp.Notes)
	})

	t.Run("kubernetes events blueprint drops routine events and maps severities", func(t *testing.T) {
		normal := caseLog("k8s", 9, "Scaled down", map[string]any{"k8s.event.reason": "ScalingReplicaSet", "k8s.event.uid": "ev-1"})
		normal.SeverityText = "Normal"
		normal.Resource["k8s.object.uid"] = "obj-1"
		warning := caseLog("k8s", 13, "Back-off", map[string]any{"k8s.event.reason": "BackOff", "k8s.event.uid": "ev-2"})
		warning.SeverityText = "Warning"
		warning.Resource["k8s.object.uid"] = "obj-2"
		bp := stepsOf("",
			PipelineStep{Type: StepDrop, Where: "severity_text = 'Normal' AND k8s.event.reason IN ['ScalingReplicaSet', 'SuccessfulCreate', 'SuccessfulDelete', 'Scheduled', 'Started', 'Created', 'Pulled', 'Killing', 'SuccessfulRescale']"},
			PipelineStep{Type: StepRemove, Fields: []StepField{{From: "attribute.k8s.event.uid"}, {From: "resource.k8s.object.uid"}}},
			PipelineStep{Type: StepSeverity, From: "severity_text", Values: []StepValue{{To: "INFO", From: []string{"Normal"}}, {To: "WARN", From: []string{"Warning"}}}},
		)
		resp, err := SimulatePreview(PipelineSignalLogs, PreviewData{Records: []Record{normal, warning}}, []PreviewPipeline{{ID: "bp", Draft: true, Spec: bp}}, 20)
		require.NoError(t, err)
		assert.InDelta(t, 1, resp.Stored, 0)
		assert.True(t, resp.Samples[0].Dropped)
		require.NotNil(t, resp.Samples[1].After)
		assert.Equal(t, "WARN", resp.Samples[1].After.SeverityText)
		assert.NotContains(t, resp.Samples[1].After.Attributes, "k8s.event.uid")
		assert.NotContains(t, resp.Samples[1].After.Resource, "k8s.object.uid")
	})

	t.Run("clickhouse blueprints compile cleanly", func(t *testing.T) {
		blueprints := map[string]PipelineSpec{
			"ClickHouse Log Hygiene": stepsOf("",
				PipelineStep{Type: StepParse, Format: ParseFormatJSON},
				PipelineStep{Type: StepSeverityFilter, MinSeverity: "INFO", KeepWhere: "debug.keep = 'true' OR deployment.environment = 'dev'"},
				PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataCard, LogDataSecret, LogDataPhone, LogDataIPv4}},
				PipelineStep{Type: StepRemove, Fields: []StepField{{From: "request_id"}, {From: "session_id"}, {From: "attribute.k8s.pod.uid"}}},
				PipelineStep{Type: StepSet, Fields: []StepField{{To: "service.name", Value: "unknown", IfExists: SetMissing}, {To: "severity_text", Value: "INFO", IfExists: SetMissing}}},
				PipelineStep{Type: StepDedup, Interval: "30s", LogCountAttribute: "dedup_count"},
			),
			"Kubernetes Events Hygiene": stepsOf("",
				PipelineStep{Type: StepDrop, Where: "severity_text = 'Normal' AND k8s.event.reason IN ['ScalingReplicaSet', 'SuccessfulCreate', 'SuccessfulDelete', 'Scheduled', 'Started', 'Created', 'Pulled', 'Killing', 'SuccessfulRescale']"},
				PipelineStep{Type: StepRemove, Fields: []StepField{{From: "attribute.k8s.event.uid"}, {From: "resource.k8s.object.uid"}}},
				PipelineStep{Type: StepSeverity, From: "severity_text", Values: []StepValue{{To: "INFO", From: []string{"Normal"}}, {To: "WARN", From: []string{"Warning"}}}},
				PipelineStep{Type: StepDedup, Interval: "60s", LogCountAttribute: "event_count", Where: "severity_number >= 13"},
			),
			"Security & Audit Log Hygiene": stepsOf("",
				PipelineStep{Type: StepParse, Format: ParseFormatJSON},
				PipelineStep{Type: StepDrop, Where: "severity_number < 13 AND NOT security.keep = 'true' AND NOT event.category IN ['authentication', 'authorization', 'intrusion', 'malware']"},
				PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataCard, LogDataSecret, LogDataPhone, LogDataIPv4}, MaskWith: MaskWithHash},
				PipelineStep{Type: StepRemove, Fields: []StepField{{From: "request_id"}, {From: "correlation_id"}, {From: "attribute.k8s.pod.uid"}}},
				PipelineStep{Type: StepSet, Where: "event.type = 'login' AND event.outcome IN ['failure', 'denied', 'failed']", Fields: []StepField{{To: "security.signal", Value: "auth_failure"}, {To: "security.priority", Value: "high"}}},
				PipelineStep{Type: StepDedup, Interval: "60s", LogCountAttribute: "alert_count", Where: "security.signal EXISTS"},
			),
		}
		for name, spec := range blueprints {
			t.Run(name, func(t *testing.T) {
				compiled, err := compilePipeline(PipelineSignalLogs, "bp", spec)
				require.NoError(t, err)
				assert.NotEmpty(t, compiled.processors())
			})
		}
	})
}
