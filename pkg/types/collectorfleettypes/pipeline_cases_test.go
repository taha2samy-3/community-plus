package collectorfleettypes

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"
)

type pipelineCase struct {
	name    string
	signal  string
	spec    PipelineSpec
	records []Record
	// objects sends bodies that are JSON as objects instead of text.
	objects bool
}

var caseTime = time.Date(2026, 5, 4, 3, 2, 1, 0, time.UTC)

func caseLog(service string, severity int, body string, attributes map[string]any) Record {
	return Record{Timestamp: caseTime, Body: body, SeverityNumber: severity, Attributes: attributes, Resource: map[string]string{"service.name": service, "k8s.cluster.name": "prod"}}
}

var caseLogs = []Record{
	caseLog("pay", 9, `{"level":"warn","status":500,"ok":true,"user":{"mail":"a@b.com","age":1.5},"tags":["x","y"],"none":null}`, map[string]any{"env": "production", "count": 7.0, "k": "v"}),
	caseLog("pay", 0, "no severity level=error took=12ms msg=\"two words\"", map[string]any{"env": "staging", "level": "E", "flag": true}),
	caseLog("pay", 17, "card 4111 1111 1111 1111 from 10.0.0.7 token=abc next", map[string]any{"password": "hunter2", "ip": "10.0.0.7", "card": 4111111111111111.0, "level": "Warning", "service.name": "own"}),
	caseLog("web", 5, "GET /health status=200", map[string]any{"size": "500", "env": "dev", "ts": "2026-01-02T03:04:05.678Z"}),
	caseLog("web", 9, "GET /cart status=404", map[string]any{"size": 501.5, "user.id": "u-1", "ts": "1767322800.5"}),
	caseLog("web", 13, "", map[string]any{"a\"b": "quote", "ts": "2026-01-02T03:04:05+02:00", "big": 9007199254740991.0}),
	{Timestamp: caseTime, Body: "no service $HOME ${x} $1", Attributes: map[string]any{}, Resource: map[string]string{"db.password": "x"}, TraceID: "5b8efff798038103d269b633813fc60c"},
}

func caseSpan(trace, id int, name, status string, start, duration float64, attributes map[string]any) Record {
	return Record{
		Timestamp: caseTime.Add(time.Duration(start * 1e6)), TraceID: fmt.Sprintf("%032x", trace), SpanID: fmt.Sprintf("%016x", id), Name: name, Kind: "Server",
		StatusCode: status, DurationMs: duration, Attributes: attributes, Resource: map[string]string{"service.name": "pay"},
	}
}

var caseSpans = append([]Record{
	caseSpan(1, 1, "GET /health", "Error", 0, 1, map[string]any{"http.route": "/health"}),
	caseSpan(1, 2, "query", "Ok", 0, 1, map[string]any{"db.statement": "select", "user.email": "a@b.com"}),
	caseSpan(2, 3, "GET /cart", "Unset", 0, 300, map[string]any{"http.status_code": 200.0}),
	caseSpan(2, 4, "query", "Unset", 300, 300, nil),
	caseSpan(3, 5, "GET /health", "Unset", 0, 1.5, map[string]any{"http.route": "/health"}),
	caseSpan(4, 6, "POST /pay", "Unset", 0, 500, map[string]any{"vip": true}),
	caseSpan(5, 7, "POST /pay", "Unset", 0, 499.9, map[string]any{"vip": true}),
}, func() []Record {
	var out []Record
	for i := range 40 {
		span := caseSpan(100+i, 100+i, "bulk", "Unset", 0, 1, nil)
		sum := sha256.Sum256([]byte(span.TraceID))
		span.TraceID = hex.EncodeToString(sum[:16])
		out = append(out, span)
	}
	return out
}()...)

func casePoint(name string, value float64, attributes map[string]any, resource map[string]string) Record {
	return Record{Timestamp: caseTime, Name: name, Value: &value, Attributes: attributes, Resource: resource}
}

var casePoints = []Record{
	casePoint("http_requests", 1, map[string]any{"path": "/a", "pod": "1", "code": "200"}, map[string]string{"service.name": "pay", "k8s.pod.name": "p1"}),
	casePoint("http_requests", 2, map[string]any{"path": "/a", "pod": "2", "code": "200"}, map[string]string{"service.name": "pay", "k8s.pod.name": "p1"}),
	casePoint("http_requests", 4, map[string]any{"path": "/b", "pod": "2", "code": "500"}, map[string]string{"service.name": "pay", "k8s.pod.name": "p1"}),
	casePoint("go_threads", 8, map[string]any{"pod": "1"}, map[string]string{"service.name": "pay", "k8s.pod.name": "p1"}),
	casePoint("go_threads", 16, map[string]any{"pod": "2"}, map[string]string{"service.name": "web", "k8s.cluster.name": "prod", "team": "core"}),
}

func stepsOf(filter string, steps ...PipelineStep) PipelineSpec {
	return PipelineSpec{Filter: filter, Steps: steps}
}

func logCase(name, filter string, steps ...PipelineStep) pipelineCase {
	return pipelineCase{name: "logs " + name, signal: PipelineSignalLogs, spec: stepsOf(filter, steps...), records: caseLogs}
}

func spanCase(name, filter string, steps ...PipelineStep) pipelineCase {
	return pipelineCase{name: "traces " + name, signal: PipelineSignalTraces, spec: stepsOf(filter, steps...), records: caseSpans}
}

func pointCase(name, filter string, steps ...PipelineStep) pipelineCase {
	return pipelineCase{name: "metrics " + name, signal: PipelineSignalMetrics, spec: stepsOf(filter, steps...), records: casePoints}
}

func field(from, to string) StepField  { return StepField{From: from, To: to} }
func fixed(to, value string) StepField { return StepField{To: to, Value: value} }

// conditionCases drop what each condition matches.
func conditionCases() []pipelineCase {
	var out []pipelineCase
	for _, where := range []string{
		`service.name = 'pay'`, `resource.service.name != 'pay'`, `severity_number < 13`, `severity_number >= 13 OR env = 'dev'`, `NOT severity_number < 13`,
		`env IN ('dev', 'staging')`, `env NOT IN ['dev']`, `env EXISTS`, `env NOT EXISTS`, `count = 7`, `count > 6.5 AND count < 8`, `size >= 500`, `size BETWEEN 501 AND 502`,
		`flag = true`, `body CONTAINS 'HEALTH'`, `body LIKE 'GET /h%'`, `body ILIKE 'get /H_alth%'`, `body NOT LIKE 'GET%'`, `body REGEXP 'status=(200|404)$'`, `body = ''`, `body EXISTS`,
		`body.level = 'warn'`, `body.user.age > 1`, `body.status = 500`, `body.ok = true`, `body.none EXISTS`, `trace_id EXISTS`, `trace_id REGEXP '^0*$'`, `trace_id = '5b8efff798038103d269b633813fc60c'`,
		`service.name = 'pay' AND NOT (env = 'production' OR severity_number EXISTS)`, `card = 4111111111111111`, `ip REGEXP '^10[.]'`, `severity_text EXISTS`, `card REGEXP '^4'`, `'$HOME ${'`,
	} {
		if containsExpansion(where) {
			where = `'$HOME'`
		}
		out = append(out, logCase("where "+where, "", PipelineStep{Type: StepDrop, Where: where}))
	}
	for _, where := range []string{
		`has_error = true`, `has_error != true`, `status_code_string = 'Error'`, `status_code_string != 'Error'`, `kind_string = 'Server'`, `kind_string = 'Client'`, `duration_nano > 1000000`, `duration_ms >= 499.9`,
		`duration_ms = 1.5`, `name LIKE 'GET %' AND http.route = '/health'`, `http.status_code = 200`, `vip = true`, `trace_id = '00000000000000000000000000000001'`, `NOT name EXISTS`,
	} {
		out = append(out, spanCase("where "+where, "", PipelineStep{Type: StepDrop, Where: where}))
	}
	for _, where := range []string{`metric_name = 'http_requests'`, `metric_name LIKE 'go_%' AND pod = '1'`, `metric_name REGEXP 'threads$' OR code = 500`, `service.name = 'web'`, `NOT path EXISTS`} {
		out = append(out, pointCase("where "+where, "", PipelineStep{Type: StepDrop, Where: where}))
	}
	return out
}

// oldRulesCase runs the rules that pipelines had before they had steps.
func oldRulesCase(signal, rules string, records []Record) pipelineCase {
	spec, err := upgradeRules(signal, []byte(rules))
	if err != nil {
		panic(err)
	}
	return pipelineCase{name: signal + " old rules", signal: signal, spec: spec, records: records}
}

// clusterCase has records with an attribute that is named like the cluster of their resource.
func clusterCase(name, filter string) pipelineCase {
	record := func(body string) Record {
		out := caseLog("web", 9, body, map[string]any{clusterNameAttribute: "a@example.com"})
		out.Resource[clusterNameAttribute] = "ops@example.com"
		return out
	}
	return pipelineCase{
		name: name, signal: PipelineSignalLogs, records: []Record{record("for b@example.com"), record("")},
		spec: PipelineSpec{Filter: filter, Steps: []PipelineStep{{Type: StepMask, Data: []string{LogDataEmail}}}},
	}
}

var bodyLogs = []Record{
	caseLog("pay", 9, `{"env":"dev","level":"info","msg":"cut","password":"hunter2`, map[string]any{"env": "dev"}),
	caseLog("pay", 9, `{"error":"boom","level":"error","password":"hunter2"}`, nil),
	caseLog("pay", 9, `{"error":{"code":1},"level":"error","mail":"a@b.com","none":null,"tags":["x",["y","z",{"d":1}],{"k":[1,[2,[3,4]]]}]}`, map[string]any{"none": "was here", "env": "dev"}),
	caseLog("web", 9, `{"error":[1],"level":"debug","ok":true}`, map[string]any{"env": "prod"}),
	caseLog("web", 9, `{} tail`, nil),
	caseLog("web", 9, "", nil),
}

// bodyCases read fields of bodies that are broken, or have another type than the condition expects.
func bodyCases() []pipelineCase {
	set := PipelineStep{Type: StepSet, Fields: []StepField{fixed("x", "1")}}
	mask := PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataSecret}}
	var out []pipelineCase
	for _, objects := range []bool{false, true} {
		for name, spec := range map[string]PipelineSpec{
			"mask by a filter":     stepsOf("NOT body.level = 'debug'", mask, set),
			"mask by a deep field": stepsOf("NOT body.error.code = 1", mask),
			"mask by a condition":  stepsOf("", PipelineStep{Type: StepMask, Where: "NOT body.error.code = 1", Data: mask.Data}),
			"drop by a field or":   stepsOf("", PipelineStep{Type: StepDrop, Where: "body.level = 'debug' OR env = 'dev'"}),
			"drop by a filter":     stepsOf("body.level = 'error'", PipelineStep{Type: StepDrop}),
			"keep by a field":      stepsOf("", PipelineStep{Type: StepKeep, Where: "body.level = 'error'"}),
			"keep in a filter":     stepsOf("body.level EXISTS", PipelineStep{Type: StepKeep, Where: "NOT body.error.code EXISTS"}),
			"sample by a field":    stepsOf("", PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "NOT body.error.code = 1", Percent: 100}}}),
			"set from fields":      stepsOf("", PipelineStep{Type: StepSet, Where: "NOT body.error.code = 2", Fields: []StepField{field("body.error.code", "code"), field("body.level", "level")}}),
			"parse":                stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatJSON}),
			"parse a part":         stepsOf("", PipelineStep{Type: StepSet, Fields: []StepField{field("body.error", "error")}}, PipelineStep{Type: StepParse, Format: ParseFormatJSON, From: "error", Prefix: "e"}),
			"parse by a regex":     stepsOf("", PipelineStep{Type: StepParse, Format: ParseFormatRegex, Pattern: `"level":"(?P<level>\w+)"`}),
			"compare":              stepsOf("", PipelineStep{Type: StepDrop, Where: "body.ok = TRUE OR body.error.code = 1.0"}),
		} {
			if objects {
				name += " of objects"
			}
			out = append(out, pipelineCase{name: "logs " + name, signal: PipelineSignalLogs, spec: spec, records: bodyLogs, objects: objects})
		}
	}
	slices.SortFunc(out, func(a, b pipelineCase) int { return strings.Compare(a.name, b.name) })
	return out
}

var secretLogs = []Record{
	caseLog("pay", 9, `{"password":["hunter2","b"],"a":1}`, map[string]any{"password.0": "hunter2", "cookie": "a=b"}),
	caseLog("pay", 9, `password => hunter2, next`, map[string]any{"http.request.header.set-cookie.0": "a=b"}),
	caseLog("pay", 9, `dial postgres://u:hunter2@db:5432/x failed`, map[string]any{"url": "redis://:hunter2@r"}),
	caseLog("pay", 9, `cookie: session=abc; theme=dark next https://a.com:80/x@y`, nil),
}

// writtenTimes has the same field in many layouts, and text that is not a time.
func writtenTimes(values ...any) []Record {
	var out []Record
	for _, value := range values {
		out = append(out, caseLog("pay", 9, valueText(value), map[string]any{"ts": value}))
	}
	return out
}

func timeCase(format, zone string, values ...any) pipelineCase {
	return pipelineCase{
		name: "logs time " + format + " " + zone, signal: PipelineSignalLogs, records: writtenTimes(append(values, "soon", "")...),
		spec: stepsOf("", PipelineStep{Type: StepTime, From: "ts", Format: format, Timezone: zone}),
	}
}

var isoTimes = []any{
	"2026-01-02T03:04:05Z", "2026-01-02T03:04:05.123456789Z", "2026-01-02T03:04:05.678+0200", "2026-01-02T03:04:05-07:00", "2026-01-02T03:04:05+00:00",
	"2026-01-02T03:04:05.5", "2026-01-02 03:04:05,678", "2026-01-02 03:04:05+02", "2026-01-02T03:04Z",
}

func timeCases() []pipelineCase {
	return []pipelineCase{
		timeCase("iso8601", "", isoTimes...),
		timeCase("auto", "Africa/Cairo", append(isoTimes, "1767322800", "1767322800.5", 1767322800123.0, "1767322800123456", "1767322800123456789", "12345")...),
		timeCase("unix_us", "", "1767322800123456", "1.5"),
		timeCase("unix_ns", "", "1767322800123456789"),
		timeCase("%Y-%m-%d %H:%M:%S,%f", "", "2026-01-02 03:04:05,678", "2026-01-02 03:04:05,678901", "2026-01-02 03:04:05", "2026-01-02T03:04:05"),
		timeCase("%Y-%m-%dT%H:%M:%S.%f%z", "", "2026-01-02T03:04:05.678Z", "2026-01-02T03:04:05.678+0000", "2026-01-02T03:04:05.678-07:00"),
		timeCase("%Y-%m-%dT%H:%M:%S.%LZ", "America/New_York", "2026-07-02T03:04:05.678Z"),
		timeCase("%d/%b/%Y:%H:%M:%S %z", "", "02/Jan/2026:03:04:05 +0200"),
		timeCase("%a %b %e %I:%M:%S %p %Y", "Asia/Tokyo", "Fri Jan  2 03:04:05 PM 2026", "Fri Jan 2 11:04:05 AM 2026"),
		timeCase("%A, %B %g %Y %R", "", "Friday, January 2 2026 03:04"),
		timeCase("%D %T", "", "01/02/2026 03:04:05", "1/2/26 3:4:5"),
		timeCase("[%F %X] %%", "", "[2026-01-02 03:04:05] %"),
		timeCase("%Y-%m-%d %H:%M:%S %Z", "", "2026-01-02 03:04:05 EST", "2026-01-02 03:04:05 UTC"),
	}
}

func traceCases() []pipelineCase {
	trace, span := "5B8EFFF798038103D269B633813FC60C", "eee19b7ec3c1b174"
	records := []Record{
		caseLog("pay", 9, `{"traceId":"`+trace+`","ctx":{"spanId":"`+span+`"}}`, map[string]any{"trace_id": trace, "span_id": span, "flags": "01"}),
		caseLog("pay", 9, "broken IDs", map[string]any{"trace_id": trace[1:], "span_id": "zzz19b7ec3c1b174", "flags": "sampled"}),
		caseLog("pay", 9, "no IDs", map[string]any{"trace_id": strings.Repeat("0", 32), "flags": 1.0}),
		{Timestamp: caseTime, Body: "has one", TraceID: strings.ToLower(trace), Attributes: map[string]any{"trace_id": "x"}, Resource: map[string]string{"service.name": "pay"}},
	}
	spec := func(steps ...PipelineStep) PipelineSpec { return stepsOf("", steps...) }
	return []pipelineCase{
		{name: "logs trace", signal: PipelineSignalLogs, records: records, spec: spec(PipelineStep{Type: StepTrace, TraceIDFrom: "attribute.trace_id", SpanIDFrom: "attribute.span_id", TraceFlagsFrom: "flags"})},
		{name: "logs trace from the body", signal: PipelineSignalLogs, records: records, spec: spec(PipelineStep{Type: StepTrace, TraceIDFrom: "body.traceId", SpanIDFrom: "body.ctx.spanId"}, PipelineStep{Type: StepSet, Where: "trace_id EXISTS", Fields: []StepField{field("trace_id", "linked")}})},
		{name: "logs trace for some", signal: PipelineSignalLogs, records: records, spec: spec(PipelineStep{Type: StepTrace, Where: "flags = '01'", SpanIDFrom: "attribute.span_id"})},
	}
}

var pipelineCases = append(slices.Concat(conditionCases(), bodyCases(), timeCases(), traceCases()),
	pipelineCase{name: "logs mask forms of secrets", signal: PipelineSignalLogs, spec: stepsOf("", PipelineStep{Type: StepMask, Data: []string{LogDataSecret}}), records: secretLogs},
	oldRulesCase(PipelineSignalLogs, `[{"type":"drop_log","attribute":"trace_id","attributeMatch":"x"},{"type":"drop_log","attribute":"search","attributeMin":5}]`, []Record{
		caseLog("a", 9, "1", map[string]any{"trace_id": "x"}), caseLog("a", 9, "2", map[string]any{"search": 7.0}), {Timestamp: caseTime, Body: "x", TraceID: "5b8efff798038103d269b633813fc60c"},
	}),
	oldRulesCase(PipelineSignalTraces, `[{"type":"drop_span","attribute":"kind","attributeMatch":"a"},{"type":"drop_span","attribute":"duration_ms"}]`, []Record{
		caseSpan(1, 1, "a", "Ok", 0, 1, map[string]any{"kind": "a"}), caseSpan(2, 2, "a", "Ok", 0, 1, map[string]any{"duration_ms": 1.0}), caseSpan(3, 3, "a", "Ok", 0, 1, nil),
	}),
	oldRulesCase(PipelineSignalMetrics, `[{"type":"rename_label","label":"pod","target":"k8s.cluster.name"}]`, casePoints),
	spanCase("mask names", "", PipelineStep{Type: StepMask, Patterns: []string{"GET|query"}}),
	spanCase("sample twice", "", PipelineStep{Type: StepSample, Percent: new(50.0)}, PipelineStep{Type: StepSample, Percent: new(50.0)}),
	oldRulesCase(PipelineSignalLogs, `[{"type":"drop_log","bodyMatch":"health"},{"type":"keep_log","service":"pay"},{"type":"parse_json"},{"type":"rename_attribute","key":"status","target":"code"},{"type":"redact_attribute","key":"k"},{"type":"hide_data","data":"email"},{"type":"drop_log","attribute":"card","attributeMin":5}]`, caseLogs),
	oldRulesCase(PipelineSignalTraces, `[{"type":"drop_span","nameMatch":"^bulk"},{"type":"set_attribute","key":"a","value":"b"},{"type":"tail_sample","keepErrors":true,"minDurationMs":499.5}]`, caseSpans),
	oldRulesCase(PipelineSignalMetrics, `[{"type":"drop_metric","match":"^x"},{"type":"drop_label","label":"pod"},{"type":"set_label","label":"tier","value":"a"},{"type":"rename_label","label":"service.name","target":"app"},{"type":"keep_label","label":"^(app|path|tier|team)$"}]`, casePoints),
	logCase("keep", "service.name = 'web'", PipelineStep{Type: StepKeep, Where: "body CONTAINS 'cart'"}),
	logCase("drop all of a filter", "service.name = 'web'", PipelineStep{Type: StepDrop}),
	logCase("parse json", "", PipelineStep{Type: StepParse, Format: ParseFormatJSON}),
	logCase("parse json with a prefix", "", PipelineStep{Type: StepParse, Format: ParseFormatJSON, Prefix: "app."}, PipelineStep{Type: StepDrop, Where: "app.status = 500"}),
	logCase("parse json and keep", "", PipelineStep{Type: StepSet, Fields: []StepField{fixed("status", "mine")}}, PipelineStep{Type: StepParse, Format: ParseFormatJSON, KeepExisting: true}),
	logCase("parse key value", "", PipelineStep{Type: StepParse, Format: ParseFormatKeyValue}),
	logCase("parse key value of a field", "", PipelineStep{Type: StepSet, Fields: []StepField{fixed("line", `a=1 b="two words" c='x'`)}}, PipelineStep{Type: StepParse, Format: ParseFormatKeyValue, From: "line", Prefix: "kv"}),
	logCase("parse regex", "", PipelineStep{Type: StepParse, Format: ParseFormatRegex, Pattern: `^(?P<verb>[A-Z]+) (?P<path>\S+) status=(?P<status>\d+)$`}, PipelineStep{Type: StepDrop, Where: "status = 200"}),
	logCase("parse grok", "", PipelineStep{Type: StepParse, Format: ParseFormatGrok, Pattern: `^%{WORD:http.verb} %{URIPATH:path} status=%{INT:status:int}$`}, PipelineStep{Type: StepDrop, Where: "status = 200"}),
	logCase("parse grok with a prefix", "", PipelineStep{Type: StepParse, Format: ParseFormatGrok, Prefix: "net", Pattern: `from %{IP:ip}`}),
	logCase("severity", "", PipelineStep{Type: StepParse, Format: ParseFormatJSON}, PipelineStep{Type: StepSeverity, From: "level", Values: []StepValue{{From: []string{"warn", "WARNING"}, To: "WARN"}, {From: []string{"e"}, To: "ERROR"}}}),
	logCase("severity for all others", "", PipelineStep{Type: StepSeverity, From: "env", Values: []StepValue{{From: []string{"dev"}, To: "TRACE"}}, Else: new("FATAL")}),
	logCase("time iso", "", PipelineStep{Type: StepTime, From: "ts", Format: "iso8601"}),
	logCase("time unix", "", PipelineStep{Type: StepTime, From: "ts", Format: "unix"}),
	logCase("time unix ms", "", PipelineStep{Type: StepSet, Fields: []StepField{{To: "ms", Value: "1767322800123", ValueType: "number"}}}, PipelineStep{Type: StepTime, From: "ms", Format: "unix_ms"}),
	logCase("map", "", PipelineStep{Type: StepMap, From: "env", To: "deployment", Values: []StepValue{{From: []string{"production", "prod"}, To: "prod"}, {From: []string{"staging"}, To: "test"}}}),
	logCase("map with else", "", PipelineStep{Type: StepMap, From: "env", To: "env", Values: []StepValue{{From: []string{"production"}, To: "prod"}, {From: []string{"prod"}, To: "again"}}, Else: new("other")}),
	logCase("map and remove", "env != 'dev'", PipelineStep{Type: StepMap, From: "env", To: "environment", RemoveFrom: true}),
	logCase("map the service", "", PipelineStep{Type: StepMap, From: "service.name", To: "service.name", Values: []StepValue{{From: []string{"pay"}, To: "web"}, {From: []string{"web"}, To: "shop"}}}),
	logCase("map an attribute to the service", "", PipelineStep{Type: StepMap, From: "env", To: "service.name"}),
	logCase("map the status to text", "", PipelineStep{Type: StepMap, From: "severity_number", To: "sev", Values: []StepValue{{From: []string{"9"}, To: "nine"}}}),
	logCase("set", "service.name = 'pay'", PipelineStep{Type: StepSet, Fields: []StepField{fixed("team", "core $1"), {To: "n", Value: "1.5", ValueType: "number"}, {To: "b", Value: "true", ValueType: "bool"}, field("env", "env2"), field("body", "copy"), field("service.name", "svc")}}),
	logCase("set when", "", PipelineStep{Type: StepSet, Fields: []StepField{{To: "env", Value: "none", IfExists: SetMissing}, {To: "level", Value: "x", IfExists: SetExists}, {From: "k", To: "env", IfExists: SetExists}}}),
	logCase("swap", "", PipelineStep{Type: StepSet, Fields: []StepField{field("env", "k"), field("k", "env")}}),
	logCase("set what the condition reads", "", PipelineStep{Type: StepSet, Where: "env = 'dev'", Fields: []StepField{fixed("env", "x"), fixed("seen", "y")}}, PipelineStep{Type: StepDrop, Where: "env = 'dev'"}),
	logCase("set what the filter reads", "env = 'dev' OR env = 'staging'", PipelineStep{Type: StepSet, Fields: []StepField{fixed("env", "x")}}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("seen", "y")}}),
	logCase("set the service by its name", "service.name = 'pay'", PipelineStep{Type: StepSet, Fields: []StepField{fixed("service.name", "bank"), fixed("x", "1")}}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("deployment.environment", "eu"), fixed("y", "1")}}),
	logCase("set the service by the text", "body CONTAINS 'status'", PipelineStep{Type: StepSet, Fields: []StepField{fixed("service.name", "http"), fixed("x", "1")}}),
	logCase("set the service when it is missing", "", PipelineStep{Type: StepSet, Fields: []StepField{{To: "service.name", Value: "unknown", IfExists: SetMissing}, {To: "deployment.environment", From: "env", IfExists: SetMissing}}}),
	logCase("set the body", "", PipelineStep{Type: StepSet, Where: "count EXISTS", Fields: []StepField{field("count", "body"), fixed("severity_text", "text")}}),
	logCase("set from the body", "", PipelineStep{Type: StepSet, Fields: []StepField{field("body.user.mail", "mail"), field("body.status", "code"), field("body.user", "user")}}),
	logCase("rename", "", PipelineStep{Type: StepRename, Fields: []StepField{field("env", "environment"), field("count", "env"), field("missing", "x")}}),
	logCase("rename to the resource", "", PipelineStep{Type: StepRename, Fields: []StepField{field("attribute.service.name", "service.name"), field("env", "deployment.environment")}}),
	logCase("rename in the resource", "", PipelineStep{Type: StepRename, Where: "service.name = 'pay'", Fields: []StepField{field("service.name", "resource.app"), field("k", "kk")}}),
	logCase("rename from the resource", "", PipelineStep{Type: StepRename, Fields: []StepField{field("service.name", "attribute.app")}}),
	logCase("remove", "", PipelineStep{Type: StepRemove, Fields: []StepField{{From: "env"}, {From: "resource.db.password"}, {From: `a"b`}}}),
	logCase("remove all others", "service.name = 'pay'", PipelineStep{Type: StepRemove, OnlyListed: true, IncludeResource: true, Pattern: "^le", Fields: []StepField{{From: "env"}}}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("after", "1")}}),
	logCase("remove by pattern", "service.name = 'pay'", PipelineStep{Type: StepRemove, IncludeResource: true, Pattern: "e"}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("after", "1")}}),
	logCase("mask", "", PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataCard, LogDataIPv4, LogDataSecret}}),
	logCase("mask with a hash", "", PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataSecret}, MaskWith: MaskWithHash}),
	clusterCase("mask the cluster of a record only", ""),
	clusterCase("mask the cluster of some records only", "body EXISTS"),
	logCase("mask some", "env EXISTS", PipelineStep{Type: StepMask, Data: []string{LogDataEmail, LogDataSecret}, Patterns: []string{`\d+`}, SkipFields: []string{"count"}}),
	logCase("mask a service", "service.name = 'pay'", PipelineStep{Type: StepMask, Patterns: []string{`pay|web|x$`}}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("after", "1")}}),
	logCase("sample by rules", "service.name = 'web'", PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "severity_number >= 13", Percent: 100}, {Where: "body CONTAINS 'health'", Percent: 0}, {Where: "body CONTAINS 'status'", Percent: 100}}}),
	logCase("turned off", "", PipelineStep{Type: StepDrop, Where: "env EXISTS", Disabled: true}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("x", "1")}}),
	pipelineCase{
		name: "logs parse csv and xml and delete empty", signal: PipelineSignalLogs,
		records: []Record{
			caseLog("web", 9, `10.0.0.1,GET,200`, map[string]any{"empty_str": "", "zero_num": 0.0, "false_bool": false, "kept": "yes"}),
			caseLog("web", 9, `10.0.0.2;POST;201`, map[string]any{"alt": "10.0.0.2;POST;201", "empty_list": []any{}, "empty_map": map[string]any{}}),
			caseLog("web", 5, `<event><action>login</action><user><name>alice</name></user><tag>a</tag><tag>b</tag></event>`, map[string]any{"env": "dev"}),
			caseLog("pay", 5, `debug noise`, map[string]any{"env": "production"}),
			caseLog("pay", 0, `text debug`, map[string]any{"env": "production"}),
		},
		spec: stepsOf("",
			PipelineStep{Type: StepParse, Format: ParseFormatCSV, CSVHeaders: []string{"client_ip", "method", "status"}},
			PipelineStep{Type: StepParse, Format: ParseFormatCSV, From: "alt", Prefix: "alt.", CSVDelimiter: ";", CSVHeaders: []string{"ip", "verb", "code"}},
			PipelineStep{Type: StepParse, Format: ParseFormatXML, Prefix: "xml."},
			PipelineStep{Type: StepDeleteEmpty, Fields: []StepField{{From: "empty_str"}, {From: "zero_num"}, {From: "false_bool"}, {From: "kept"}, {From: "empty_list"}, {From: "empty_map"}}},
			PipelineStep{Type: StepSeverityFilter, MinSeverity: "INFO", KeepWhere: "env = 'dev'"},
		),
	},

	spanCase("rename the span", "", PipelineStep{Type: StepSet, Where: "http.route EXISTS", Fields: []StepField{field("http.route", "name")}}, PipelineStep{Type: StepMap, From: "status_code_string", To: "status"}, PipelineStep{Type: StepMap, From: "has_error", To: "failed"}, PipelineStep{Type: StepMap, From: "duration_ms", To: "ms"}),
	spanCase("mask", "name = 'query'", PipelineStep{Type: StepMask, Data: []string{LogDataEmail}}),
	spanCase("sample", "", PipelineStep{Type: StepSample, Percent: new(25.0), Rules: []SampleRule{{Where: "name = 'GET /health' AND has_error = false", Percent: 0}, {Where: "has_error = true", Percent: 100}, {Where: "trace_duration_ms >= 500", Percent: 100}}}),
	spanCase("sample nothing else", "", PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "trace_duration_ms > 500", Percent: 100}, {Where: "vip = true", Percent: 50}}}),
	spanCase("sample a filter", "name = 'bulk'", PipelineStep{Type: StepSample, Percent: new(10.0)}),
	spanCase("sample a filter with rules", "http.route EXISTS", PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "db.statement EXISTS", Percent: 100}}}),
	spanCase("sample by duration and more", "", PipelineStep{Type: StepSample, Percent: new(50.0), Rules: []SampleRule{{Where: "trace_duration_ms >= 500 AND vip = true", Percent: 0}, {Where: "trace_duration_ms >= 500", Percent: 100}, {Where: "has_error = true AND trace_duration_ms >= 1", Percent: 100}, {Where: "vip = true", Percent: 0}}}),
	spanCase("sample what steps changed", "name = 'query'", PipelineStep{Type: StepSet, Fields: []StepField{fixed("name", "q")}}, PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "name = 'q'", Percent: 100}}}),
	spanCase("keep nothing", "", PipelineStep{Type: StepSample, Percent: new(0.0)}),
	spanCase("sample, then drop", "", PipelineStep{Type: StepSample, Percent: new(0.0), Rules: []SampleRule{{Where: "has_error = true", Percent: 100}}}, PipelineStep{Type: StepDrop, Where: "name = 'GET /health'"}),

	pointCase("remove and combine", "metric_name = 'http_requests'", PipelineStep{Type: StepRemove, Combine: "sum", Fields: []StepField{{From: "pod"}}}),
	pointCase("keep and combine", "path EXISTS", PipelineStep{Type: StepRemove, Combine: "max", OnlyListed: true, Fields: []StepField{{From: "code"}}}),
	pointCase("remove for all", "", PipelineStep{Type: StepRemove, Combine: "mean", Fields: []StepField{{From: "pod"}, {From: "code"}, {From: "path"}}}),
	pointCase("rename the metric", "metric_name LIKE 'http%'", PipelineStep{Type: StepRenameMetric, Fields: []StepField{field("http_requests", "http.requests"), field("http.requests", "x")}}, PipelineStep{Type: StepSet, Fields: []StepField{fixed("seen", "1")}}),
	pointCase("set and keep", "", PipelineStep{Type: StepSet, Fields: []StepField{fixed("tier", "a"), fixed("resource.team", "b")}}, PipelineStep{Type: StepKeep, Where: "metric_name = 'go_threads'"}),
	pointCase("move to the resource", "", PipelineStep{Type: StepRename, Fields: []StepField{field("pod", "k8s.pod.name")}}),
)
