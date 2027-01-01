package collectorfleettypes

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/pipelinetypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func convertOne(t *testing.T, filter, config string) MovablePipeline {
	t.Helper()
	var req pipelinetypes.PostablePipelines
	require.NoError(t, json.Unmarshal([]byte(`{"pipelines":[{"name":"old","enabled":true,"filter":`+filter+`,"config":`+config+`}]}`), &req))
	out := ConvertLogPipelines(req)
	require.Len(t, out, 1)
	return out[0]
}

const anyLog = `{"op":"AND","items":[]}`

func TestConvertLogPipelines_ReadsALogLikeBefore(t *testing.T) {
	got := convertOne(t, `{"op":"AND","items":[{"key":{"key":"k8s.deployment.name","type":"resource"},"op":"=","value":"api"}]}`, `[
		{"type":"json_parser","enabled":true,"parse_from":"body","parse_to":"attributes","enable_flattening":true},
		{"type":"add","enabled":true,"field":"attributes.trace_id","value":"EXPR(attributes.traceId)"},
		{"type":"remove","enabled":true,"field":"attributes.traceId"},
		{"type":"add","enabled":true,"field":"attributes.workspace","value":"EXPR(attributes[\"domain.workspace\"])"},
		{"type":"remove","enabled":true,"field":"attributes.domain.workspace"},
		{"type":"trace_parser","enabled":true,"trace_id":{"parse_from":"attributes.trace_id"},"span_id":{"parse_from":"attributes.spanId"},"trace_flags":{"parse_from":""}},
		{"type":"severity_parser","enabled":true,"parse_from":"attributes.level","overwrite_text":true,"mapping":{"info":["30"],"error":["5xx"]}},
		{"type":"time_parser","enabled":true,"parse_from":"attributes.time","layout_type":"strptime","layout":"%Y-%m-%d %H:%M:%S,%f"},
		{"type":"remove","enabled":false,"field":"attributes.pid"}
	]`)
	assert.Empty(t, got.Problems)
	assert.Empty(t, got.Notes)
	var types []string
	for _, step := range got.Steps {
		types = append(types, step.Type)
	}
	assert.Equal(t, []string{"parse", "rename", "trace", "severity", "time", "remove"}, types)
	assert.Equal(t, []StepField{field("attribute.traceId", "attribute.trace_id"), field("attribute.domain.workspace", "attribute.workspace")}, got.Steps[1].Fields)
	assert.True(t, got.Steps[5].Disabled)

	record := caseLog("api", 0, `{"traceId":"5b8efff798038103d269b633813fc60c","spanId":"eee19b7ec3c1b174","domain":{"workspace":"w"},"level":503,"time":"2026-01-02 03:04:05,678","pid":1}`, nil)
	record.Resource["k8s.deployment.name"] = "api"
	_, run, err := simulate(PipelineSignalLogs, PreviewData{Records: []Record{record}}, []PreviewPipeline{{Draft: true, Spec: got.PipelineSpec}}, 1)
	require.NoError(t, err)
	after := run.states[0].cur
	assert.Equal(t, "5b8efff798038103d269b633813fc60c", after.TraceID)
	assert.Equal(t, "eee19b7ec3c1b174", after.SpanID)
	assert.Equal(t, "ERROR", after.SeverityText)
	assert.Equal(t, time.Date(2026, 1, 2, 3, 4, 5, 678e6, time.UTC), after.Timestamp)
	assert.Equal(t, "w", after.Attributes["workspace"])
	assert.Contains(t, after.Attributes, "pid")
	assert.NotContains(t, after.Attributes, "domain.workspace")
}

// Every processor that an old pipeline can have must have an equal step.
func TestConvertLogPipelines_KnowsEveryProcessor(t *testing.T) {
	for name, tc := range map[string]struct {
		config string
		want   []PipelineStep
	}{
		"regex": {
			`{"type":"regex_parser","regex":"^(?P<verb>\\w+)","parse_from":"body","parse_to":"attributes.http"}`,
			[]PipelineStep{{Type: StepParse, Format: ParseFormatRegex, Pattern: `^(?P<verb>\w+)`, Prefix: "http"}},
		},
		"grok": {
			`{"type":"grok_parser","pattern":"%{IP:client}","parse_from":"attributes.line","parse_to":"attributes"}`,
			[]PipelineStep{{Type: StepParse, Format: ParseFormatGrok, Pattern: "%{IP:client}", From: "attribute.line"}},
		},
		"copy": {
			`{"type":"copy","from":"body.user","to":"attributes.user"}`,
			[]PipelineStep{{Type: StepSet, Fields: []StepField{field("body.user", "attribute.user")}}},
		},
		"move": {
			`{"type":"move","from":"attributes.a","to":"resource.b"}`,
			[]PipelineStep{{Type: StepRename, Fields: []StepField{field("attribute.a", "resource.b")}}},
		},
		"move to the body": {
			`{"type":"move","from":"attributes.msg","to":"body"}`,
			[]PipelineStep{{Type: StepMap, From: "attribute.msg", To: "body", RemoveFrom: true}},
		},
		"retain": {
			`{"type":"retain","fields":["attributes.a","attributes['b.c']"]}`,
			[]PipelineStep{{Type: StepRemove, OnlyListed: true, Fields: []StepField{{From: "attribute.a"}, {From: "attribute.b.c"}}}},
		},
		"epoch in microseconds": {
			`{"type":"time_parser","parse_from":"attributes.t","layout_type":"epoch","layout":"us"}`,
			[]PipelineStep{{Type: StepTime, From: "attribute.t", Format: TimeFormatUnixUs}},
		},
		"epoch with a fraction": {
			`{"type":"time_parser","parse_from":"attributes.t","layout_type":"epoch","layout":"s.ms"}`,
			[]PipelineStep{{Type: StepTime, From: "attribute.t", Format: TimeFormatUnix}},
		},
		"json mapping": {
			`{"type":"json_parser","parse_from":"body","parse_to":"attributes","enable_flattening":true,"enable_paths":true,"path_prefix":"app","mapping":{"service":["svc","service"],"trace_id":["tid"],"message":["msg"]}}`,
			[]PipelineStep{
				{Type: StepParse, Format: ParseFormatJSON, Prefix: "app"},
				{Type: StepRename, Fields: []StepField{field("attribute.app.service", "resource.service.name")}},
				{Type: StepRename, Fields: []StepField{field("attribute.app.svc", "resource.service.name")}},
				{Type: StepTrace, TraceIDFrom: "attribute.app.tid"},
				{Type: StepMap, From: "attribute.app.msg", To: "body", RemoveFrom: true},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := convertOne(t, anyLog, `[`+tc.config[:len(tc.config)-1]+`,"enabled":true}]`)
			assert.Empty(t, got.Problems)
			assert.Equal(t, tc.want, got.Steps)
		})
	}
}

func TestConvertLogPipelines_TellsWhatIsLeftOut(t *testing.T) {
	got := convertOne(t, `{"op":"AND","items":[{"key":{"key":"app","type":"tag"},"op":"=","value":"x"}]}`, `[
		{"type":"add","enabled":true,"name":"difference","field":"attributes.a","value":"EXPR(attributes.b-c)"},
		{"type":"add","enabled":true,"name":"total","field":"attributes.a","value":"EXPR(attributes.b + 1)"},
		{"type":"json_parser","enabled":true,"parse_from":"body","parse_to":"body"},
		{"type":"remove","enabled":true,"field":"resource.pod"},
		{"type":"add","enabled":true,"field":"attributes.env","value":"prod"}
	]`)
	require.Len(t, got.Problems, 4)
	assert.Contains(t, got.Problems[1], "Processor 2, total")
	assert.Equal(t, []PipelineStep{{Type: StepSet, Fields: []StepField{fixed("attribute.env", "prod")}}}, got.Steps)

	broken := convertOne(t, `{"op":"AND","items":[{"key":{"key":"a","type":"tag"},"op":"has","value":"x"}]}`, `[{"type":"remove","enabled":true,"field":"attributes.a"}]`)
	assert.Empty(t, broken.Steps, "without its filter it would change all logs")
	assert.Len(t, broken.Problems, 1)
}

func TestConvertLogPipelines_ChoosesTheSameLogs(t *testing.T) {
	got := convertOne(t, `{"op":"AND","items":[
		{"key":{"key":"app","type":"tag"},"op":"nin","value":["it's","b"]},
		{"key":{"key":"body"},"op":"ncontains","value":"Health"},
		{"key":{"key":"body.user"},"op":"exists","value":""},
		{"key":{"key":"code","type":"tag"},"op":">=","value":500}
	]}`, `[{"type":"add","enabled":true,"field":"attributes.seen","value":"yes"}]`)
	require.Empty(t, got.Problems)
	assert.Equal(t, `(attribute.app EXISTS AND attribute.app NOT IN ['it\'s', 'b']) AND (body EXISTS AND body NOT CONTAINS 'Health') AND body.user EXISTS AND attribute.code >= 500`, got.Filter)
	filter, err := ParseFilter(PipelineSignalLogs, got.Filter)
	require.NoError(t, err)
	log := func(app string) Record {
		return caseLog("pay", 9, `{"user":"u"}`, map[string]any{"app": app, "code": 503.0})
	}
	assert.True(t, filter.Matches(log("c")))
	assert.False(t, filter.Matches(log("it's")))
}
