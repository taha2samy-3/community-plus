package collectorfleettypes

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/plog/plogotlp"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/pmetric/pmetricotlp"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/collector/pdata/ptrace/ptraceotlp"
	"gopkg.in/yaml.v3"
)

const collectorCasePort = 14400

func TestPipelineCases_Compile(t *testing.T) {
	for _, tc := range pipelineCases {
		_, err := compilePipeline(tc.signal, "case", tc.spec)
		require.NoError(t, err, tc.name)
	}
}

// TestPreview_MatchesTheCollector sends the same data through a real collector. It needs Docker
// and SIGNOZ_TEST_COLLECTOR_IMAGE.
func TestPreview_MatchesTheCollector(t *testing.T) {
	image := os.Getenv("SIGNOZ_TEST_COLLECTOR_IMAGE")
	if image == "" {
		t.Skip("SIGNOZ_TEST_COLLECTOR_IMAGE is not set")
	}
	var mu sync.Mutex
	got := map[string][]Record{}
	var config []byte
	sink := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config" {
			_, _ = rw.Write(config)
			return
		}
		body, _ := io.ReadAll(r.Body)
		name := strings.Split(r.URL.Path, "/")[1]
		records := otlpRecords(t, pipelineCases[mustInt(name)].signal, body)
		mu.Lock()
		got[name] = append(got[name], records...)
		mu.Unlock()
		rw.Header().Set("Content-Type", "application/x-protobuf")
	}))
	defer sink.Close()

	receivers, processors, exporters, pipelines := map[string]any{}, map[string]any{}, map[string]any{}, map[string]any{}
	for i, tc := range pipelineCases {
		name := strconv.Itoa(i)
		compiled, err := compilePipeline(tc.signal, "case"+name, tc.spec)
		require.NoError(t, err, tc.name)
		var steps []string
		for _, processor := range compiled.processors() {
			if _, ok := processor.Config["decision_wait"]; ok {
				processor.Config["decision_wait"] = "1s"
			}
			processors[processor.Name] = processor.Config
			steps = append(steps, processor.Name)
		}
		receivers["otlp/"+name] = map[string]any{"protocols": map[string]any{"http": map[string]any{"endpoint": fmt.Sprintf("127.0.0.1:%d", collectorCasePort+i)}}}
		exporters["otlphttp/"+name] = map[string]any{
			"endpoint": sink.URL + "/" + name, "compression": "none",
			"sending_queue": map[string]any{"enabled": false}, "retry_on_failure": map[string]any{"enabled": false},
		}
		pipelines[tc.signal+"/"+name] = map[string]any{"receivers": []string{"otlp/" + name}, "processors": steps, "exporters": []string{"otlphttp/" + name}}
	}
	var err error
	config, err = yaml.Marshal(map[string]any{
		"receivers": receivers, "processors": processors, "exporters": exporters,
		"service": map[string]any{"pipelines": pipelines, "telemetry": map[string]any{"metrics": map[string]any{"level": "none"}}},
	})
	require.NoError(t, err)
	container := fmt.Sprintf("signoz-preview-test-%d", os.Getpid())
	out, err := exec.Command("docker", "run", "-d", "--name", container, "--network", "host", image, "--config", sink.URL+"/config").CombinedOutput()
	require.NoError(t, err, string(out))
	defer func() { _ = exec.Command("docker", "rm", "-f", container).Run() }()
	logs := func() string {
		out, _ := exec.Command("docker", "logs", container).CombinedOutput()
		return string(out)
	}

	for i, tc := range pipelineCases {
		url := fmt.Sprintf("http://127.0.0.1:%d/v1/%s", collectorCasePort+i, tc.signal)
		require.Eventually(t, func() bool {
			resp, err := http.Post(url, "application/x-protobuf", bytes.NewReader(otlpRequest(t, tc)))
			if err != nil {
				return false
			}
			defer resp.Body.Close()
			return resp.StatusCode == http.StatusOK
		}, 30*time.Second, 200*time.Millisecond, "%s: %s", tc.name, logs)
	}
	// Traces wait for their decision.
	time.Sleep(4 * time.Second)
	mu.Lock()
	defer mu.Unlock()
	for i, tc := range pipelineCases {
		t.Run(tc.name, func(t *testing.T) {
			_, run, err := simulate(tc.signal, PreviewData{Records: tc.records}, []PreviewPipeline{{ID: "case" + strconv.Itoa(i), Draft: true, Spec: tc.spec}}, 100)
			require.NoError(t, err)
			var want []Record
			for _, state := range run.states {
				if state.left() {
					want = append(want, state.cur)
				}
			}
			records := got[strconv.Itoa(i)]
			if tc.objects {
				// A masked object keeps the name of the field, which the preview of the text hides too.
				for j := range records {
					records[j].Body = strings.ReplaceAll(records[j].Body, `"password":"****"`, "****")
				}
			}
			assert.Equal(t, recordLines(want), recordLines(records))
		})
	}
	if t.Failed() {
		t.Log(logs())
	}
}

func mustInt(text string) int {
	number, err := strconv.Atoi(text)
	if err != nil {
		panic(err)
	}
	return number
}

func recordLines(records []Record) []string {
	lines := []string{}
	for _, record := range records {
		record = record.clone()
		record.Timestamp = record.Timestamp.UTC()
		line, _ := json.Marshal(record)
		lines = append(lines, string(line))
	}
	slices.Sort(lines)
	return lines
}

func setAny(to pcommon.Map, from map[string]any) {
	_ = to.FromRaw(from)
}

func setText(to pcommon.Map, from map[string]string) {
	for _, key := range slices.Sorted(maps.Keys(from)) {
		to.PutStr(key, from[key])
	}
}

func textMap(from pcommon.Map) map[string]string {
	out := map[string]string{}
	for key, value := range from.All() {
		out[key] = value.AsString()
	}
	return out
}

func anyMap(from pcommon.Map) map[string]any {
	out := map[string]any{}
	for key, value := range from.All() {
		switch value.Type() {
		case pcommon.ValueTypeEmpty:
			// It has no value, so it is as if it was not there.
		case pcommon.ValueTypeInt:
			out[key] = float64(value.Int())
		default:
			out[key] = value.AsRaw()
		}
	}
	return out
}

func traceID(text string) (id pcommon.TraceID) {
	_, _ = hex.Decode(id[:], []byte(text))
	return id
}

func spanID(text string) (id pcommon.SpanID) {
	_, _ = hex.Decode(id[:], []byte(text))
	return id
}

// byResource keeps records with the same resource together, as SDKs send them.
func byResource(records []Record) [][]Record {
	var out [][]Record
	for _, record := range records {
		i := slices.IndexFunc(out, func(group []Record) bool { return maps.Equal(group[0].Resource, record.Resource) })
		if i < 0 {
			i, out = len(out), append(out, nil)
		}
		out[i] = append(out[i], record)
	}
	return out
}

var spanKinds = map[string]ptrace.SpanKind{"": ptrace.SpanKindUnspecified, "Server": ptrace.SpanKindServer, "Client": ptrace.SpanKindClient, "Internal": ptrace.SpanKindInternal}

var spanStatusCodes = map[string]ptrace.StatusCode{"Unset": ptrace.StatusCodeUnset, "Ok": ptrace.StatusCodeOk, "Error": ptrace.StatusCodeError}

func otlpRequest(t *testing.T, tc pipelineCase) []byte {
	signal, records := tc.signal, tc.records
	var body []byte
	var err error
	switch signal {
	case PipelineSignalLogs:
		logs := plog.NewLogs()
		for _, group := range byResource(records) {
			resource := logs.ResourceLogs().AppendEmpty()
			setText(resource.Resource().Attributes(), group[0].Resource)
			scope := resource.ScopeLogs().AppendEmpty()
			for _, record := range group {
				log := scope.LogRecords().AppendEmpty()
				log.SetTimestamp(pcommon.NewTimestampFromTime(record.Timestamp))
				var object map[string]any
				if tc.objects && json.Unmarshal([]byte(record.Body), &object) == nil {
					setAny(log.Body().SetEmptyMap(), object)
				} else if record.Body != "" {
					log.Body().SetStr(record.Body)
				}
				log.SetSeverityText(record.SeverityText)
				log.SetSeverityNumber(plog.SeverityNumber(record.SeverityNumber))
				log.SetTraceID(traceID(record.TraceID))
				log.SetSpanID(spanID(record.SpanID))
				setAny(log.Attributes(), record.Attributes)
			}
		}
		body, err = plogotlp.NewExportRequestFromLogs(logs).MarshalProto()
	case PipelineSignalTraces:
		traces := ptrace.NewTraces()
		for _, group := range byResource(records) {
			resource := traces.ResourceSpans().AppendEmpty()
			setText(resource.Resource().Attributes(), group[0].Resource)
			scope := resource.ScopeSpans().AppendEmpty()
			for _, record := range group {
				span := scope.Spans().AppendEmpty()
				span.SetStartTimestamp(pcommon.NewTimestampFromTime(record.Timestamp))
				span.SetEndTimestamp(pcommon.NewTimestampFromTime(record.Timestamp.Add(time.Duration(record.DurationMs * 1e6))))
				span.SetName(record.Name)
				span.SetKind(spanKinds[record.Kind])
				span.SetTraceID(traceID(record.TraceID))
				span.SetSpanID(spanID(record.SpanID))
				span.Status().SetCode(spanStatusCodes[record.StatusCode])
				setAny(span.Attributes(), record.Attributes)
			}
		}
		body, err = ptraceotlp.NewExportRequestFromTraces(traces).MarshalProto()
	default:
		metrics := pmetric.NewMetrics()
		for _, group := range byResource(records) {
			resource := metrics.ResourceMetrics().AppendEmpty()
			setText(resource.Resource().Attributes(), group[0].Resource)
			scope := resource.ScopeMetrics().AppendEmpty()
			byName := map[string]pmetric.Metric{}
			for _, record := range group {
				metric, ok := byName[record.Name]
				if !ok {
					metric = scope.Metrics().AppendEmpty()
					metric.SetName(record.Name)
					metric.SetEmptyGauge()
					byName[record.Name] = metric
				}
				point := metric.Gauge().DataPoints().AppendEmpty()
				point.SetTimestamp(pcommon.NewTimestampFromTime(record.Timestamp))
				point.SetDoubleValue(*record.Value)
				setAny(point.Attributes(), record.Attributes)
			}
		}
		body, err = pmetricotlp.NewExportRequestFromMetrics(metrics).MarshalProto()
	}
	require.NoError(t, err)
	return body
}

func otlpRecords(t *testing.T, signal string, body []byte) []Record {
	var out []Record
	switch signal {
	case PipelineSignalLogs:
		request := plogotlp.NewExportRequest()
		assert.NoError(t, request.UnmarshalProto(body))
		for _, resource := range request.Logs().ResourceLogs().All() {
			for _, scope := range resource.ScopeLogs().All() {
				for _, log := range scope.LogRecords().All() {
					record := Record{
						Timestamp: log.Timestamp().AsTime(), Body: log.Body().AsString(), SeverityText: log.SeverityText(), SeverityNumber: int(log.SeverityNumber()),
						Attributes: anyMap(log.Attributes()), Resource: textMap(resource.Resource().Attributes()),
					}
					if !log.TraceID().IsEmpty() {
						record.TraceID = log.TraceID().String()
					}
					if !log.SpanID().IsEmpty() {
						record.SpanID = log.SpanID().String()
					}
					record.TraceFlags = int(log.Flags())
					out = append(out, record)
				}
			}
		}
	case PipelineSignalTraces:
		request := ptraceotlp.NewExportRequest()
		assert.NoError(t, request.UnmarshalProto(body))
		for _, resource := range request.Traces().ResourceSpans().All() {
			for _, scope := range resource.ScopeSpans().All() {
				for _, span := range scope.Spans().All() {
					record := Record{
						Timestamp: span.StartTimestamp().AsTime(), Name: span.Name(), StatusCode: span.Status().Code().String(), TraceID: span.TraceID().String(), SpanID: span.SpanID().String(),
						DurationMs: float64(span.EndTimestamp()-span.StartTimestamp()) / 1e6,
						Attributes: anyMap(span.Attributes()), Resource: textMap(resource.Resource().Attributes()),
					}
					if span.Kind() != ptrace.SpanKindUnspecified {
						record.Kind = span.Kind().String()
					}
					out = append(out, record)
				}
			}
		}
	default:
		request := pmetricotlp.NewExportRequest()
		assert.NoError(t, request.UnmarshalProto(body))
		for _, resource := range request.Metrics().ResourceMetrics().All() {
			for _, scope := range resource.ScopeMetrics().All() {
				for _, metric := range scope.Metrics().All() {
					for _, point := range metric.Gauge().DataPoints().All() {
						value := point.DoubleValue()
						out = append(out, Record{
							Timestamp: point.Timestamp().AsTime(), Name: metric.Name(), Value: &value,
							Attributes: anyMap(point.Attributes()), Resource: textMap(resource.Resource().Attributes()),
						})
					}
				}
			}
		}
	}
	return out
}

// TestConfigs_StartTheCollector needs the same as TestPreview_MatchesTheCollector.
func TestConfigs_StartTheCollector(t *testing.T) {
	image := os.Getenv("SIGNOZ_TEST_COLLECTOR_IMAGE")
	if image == "" {
		t.Skip("SIGNOZ_TEST_COLLECTOR_IMAGE is not set")
	}
	first, others, _, err := BuildClusterConfigs(CollectorCluster{Name: "c", DataEndpoint: "http://signoz:4318"}, allSources(), sampleSteps(t), map[string]string{"db": "/etc/signoz-secrets/db"})
	require.NoError(t, err)
	others[RoleStandalone] = first
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	authority := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	for role, config := range others {
		t.Run(role, func(t *testing.T) {
			if strings.HasSuffix(role, windowsSuffix) {
				t.Skip("the image is for Linux")
			}
			t.Parallel()
			file := t.TempDir() + "/config.yaml"
			require.NoError(t, os.WriteFile(file, []byte(config), 0o644))
			require.NoError(t, os.WriteFile(file+".secret", []byte("a: #b\n"), 0o644))
			require.NoError(t, os.WriteFile(file+".crt", authority, 0o644))
			require.NoError(t, os.WriteFile(file+".token", []byte("token"), 0o644))
			out, err := exec.Command("docker", "run", "--rm", "--network", "none", "-e", "K8S_NODE_NAME=n", "-v", file+":/config.yaml:ro,z",
				"-v", file+".secret:/etc/signoz-secrets/db:ro,z",
				"-v", file+".crt:/etc/signoz-secrets/ca.pem:ro,z",
				"-e", "KUBERNETES_SERVICE_HOST=127.0.0.1", "-e", "KUBERNETES_SERVICE_PORT=1",
				"-v", file+".crt:/var/run/secrets/kubernetes.io/serviceaccount/ca.crt:ro,z",
				"-v", file+".token:/var/run/secrets/kubernetes.io/serviceaccount/token:ro,z", image, "validate", "--config", "/config.yaml").CombinedOutput()
			assert.NoError(t, err, string(out))
		})
	}
}
