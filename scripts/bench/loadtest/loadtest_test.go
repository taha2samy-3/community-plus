package main

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func newSeeder() *seeder {
	start := time.Unix(1700000000, 0)
	return &seeder{rng: rand.New(rand.NewSource(1)), start: start, end: start.Add(window)}
}

func TestFingerprint(t *testing.T) {
	base := `{"status":"success","data":{"meta":{"durationMs":12},"rows":[{"a":1.00000001,"b":"x"},{"a":2,"b":"y"}]}}`

	testCases := []struct {
		name string
		text string
		same bool
	}{
		{"OtherTiming", `{"status":"success","data":{"meta":{"durationMs":99},"rows":[{"a":1.00000001,"b":"x"},{"a":2,"b":"y"}]}}`, true},
		{"OtherCursor", `{"status":"success","data":{"meta":{},"nextCursor":"abc","rows":[{"a":1,"b":"x"},{"a":2,"b":"y"}]}}`, true},
		{"OtherOrder", `{"status":"success","data":{"meta":{},"rows":[{"b":"y","a":2},{"b":"x","a":1}]}}`, true},
		{"OtherValue", `{"status":"success","data":{"meta":{},"rows":[{"a":1,"b":"x"},{"a":3,"b":"y"}]}}`, false},
		{"MissingRow", `{"status":"success","data":{"meta":{},"rows":[{"a":1,"b":"x"}]}}`, false},
		{"OtherType", `{"status":"success","data":{"meta":{},"rows":[{"a":"1","b":"x"},{"a":2,"b":"y"}]}}`, false},
	}

	want, empty := fingerprint([]byte(base))
	assert.False(t, empty)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, _ := fingerprint([]byte(testCase.text))
			assert.Equal(t, testCase.same, want == got)
		})
	}
}

func TestFingerprint_TableCells(t *testing.T) {
	table := func(rows string) string {
		return `{"data":{"type":"scalar","data":{"results":[{"columns":[{"name":"errors"},{"name":"calls"}],"data":` + rows + `}]}}}`
	}
	want, empty := fingerprint([]byte(table(`[[1,2],[3,4]]`)))
	assert.False(t, empty)

	otherOrder, _ := fingerprint([]byte(table(`[[3,4],[1,2]]`)))
	assert.Equal(t, want, otherOrder)
	swapped, _ := fingerprint([]byte(table(`[[2,1],[3,4]]`)))
	assert.NotEqual(t, want, swapped)
}

func TestFingerprint_FieldNamedLikeMetadata_IsData(t *testing.T) {
	rows := func(meta string) string {
		return `{"data":{"data":{"results":[{"queryName":"A","nextCursor":"x","rows":[{"data":{"meta":"` + meta + `"}}]}]}}}`
	}
	one, _ := fingerprint([]byte(rows("a")))
	two, _ := fingerprint([]byte(rows("b")))
	assert.NotEqual(t, one, two)
}

func TestFingerprintEmpty(t *testing.T) {
	for _, text := range []string{
		`{"data":{"type":"raw","data":{"results":[{"queryName":"A","rows":[]}]}}}`,
		`{"data":{"type":"scalar","data":{"results":[{"queryName":"A","columns":[{"name":"x"}],"data":[]}]}}}`,
		`{"data":{"type":"time_series","data":{"results":[{"queryName":"A","aggregations":[{"index":0,"series":[{"labels":[{"value":"x"}],"values":[]}]}]}]}}}`,
		`{"data":null}`, `{"data":{"rows":[]}}`, `not json`, `[]`} {
		_, empty := fingerprint([]byte(text))
		assert.True(t, empty, text)
	}
	for _, text := range []string{
		`[{"serviceName":"frontend"}]`,
		`{"data":{"type":"raw","data":{"results":[{"queryName":"A","rows":[{"data":{}}]}]}}}`,
		`{"data":{"type":"time_series","data":{"results":[{"queryName":"A","aggregations":[{"index":0,"series":[{"values":[{"value":1}]}]}]}]}}}`,
	} {
		_, empty := fingerprint([]byte(text))
		assert.False(t, empty, text)
	}
}

func TestPercentile(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	assert.Equal(t, 5.0, percentile(values, 0.50))
	assert.Equal(t, 10.0, percentile(values, 0.95))
	assert.Equal(t, 7.0, percentile([]float64{7}, 0.99))
	assert.Equal(t, 1.0, percentile(values, 0))
}

func TestMeasureCountsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/broken" {
			http.Error(rw, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = rw.Write([]byte(`{"data":[1]}`))
	}))
	defer server.Close()
	c := &client{base: server.URL, http: server.Client()}

	broken := c.measure(scenario{method: http.MethodGet, path: "/broken"}, 20*time.Millisecond, 2)
	require.Positive(t, broken.Requests)
	assert.Equal(t, broken.Requests, total(broken.Errors))
	assert.Empty(t, broken.Hash)

	working := c.measure(scenario{method: http.MethodGet, path: "/"}, 20*time.Millisecond, 2)
	assert.Zero(t, total(working.Errors))
	assert.False(t, working.Empty)
	assert.NotEmpty(t, working.Hash)
}

func TestScenarioNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenarios(manifest{StartMs: 1, EndMs: 2}) {
		assert.False(t, seen[s.name], s.name)
		seen[s.name] = true
	}
}

func TestPhase2ScenariosAreValid(t *testing.T) {
	all := scenarios(manifest{StartMs: 1000, EndMs: 2000, SmallTraceID: "small", LargeTraceID: "large"})
	byName := make(map[string]scenario, len(all))
	for _, s := range all {
		assert.Contains(t, []string{http.MethodGet, http.MethodPost}, s.method, s.name)
		assert.True(t, strings.HasPrefix(s.path, "/api/"), "%s: %s", s.name, s.path)
		if s.body != nil {
			_, err := json.Marshal(s.body)
			require.NoError(t, err, s.name)
		}
		byName[s.name] = s
	}
	assert.Len(t, all, 33)
	for _, required := range []string{
		"traces: attribute filter",
		"traces: count over time by service",
		"services: top operations",
		"services: dependency graph",
		"fields: trace field names",
		"fields: metric field names",
		"fields: trace values of service.name",
		"alerts: list rules",
		"saved views: list",
	} {
		assert.Contains(t, byName, required)
	}
}

func TestSeededTraces(t *testing.T) {
	batches, small, large := newSeeder().traces(100)
	spans := map[string]int{}
	roots := map[string]int{}
	records := 0
	for _, b := range batches {
		records += b.records
		assert.LessOrEqual(t, b.records, batchRecords)
		for _, resourceSpans := range b.message.(*tracepb.TracesData).ResourceSpans {
			for _, span := range resourceSpans.ScopeSpans[0].Spans {
				id := hex.EncodeToString(span.TraceId)
				spans[id]++
				if len(span.ParentSpanId) == 0 {
					roots[id]++
				}
				assert.Greater(t, span.EndTimeUnixNano, span.StartTimeUnixNano)
			}
		}
	}

	total := 0
	for id, count := range spans {
		total += count
		assert.Equal(t, 1, roots[id], "a trace has one root span")
	}
	assert.Len(t, spans, 101)
	assert.Equal(t, records, total)
	assert.Equal(t, largeTrace, spans[large])
	assert.NotZero(t, spans[small])
}

func TestSeededLogs(t *testing.T) {
	s := newSeeder()
	seen := map[uint64]bool{}
	for _, b := range s.logs(12000) {
		for _, resourceLogs := range b.message.(*logspb.LogsData).ResourceLogs {
			for _, record := range resourceLogs.ScopeLogs[0].LogRecords {
				assert.False(t, seen[record.TimeUnixNano], "timestamps are unique")
				seen[record.TimeUnixNano] = true
				assert.Less(t, record.TimeUnixNano, uint64(s.end.UnixNano()))
			}
		}
	}
	assert.Len(t, seen, 12000)
}

func TestTotalAlloc(t *testing.T) {
	body := "heap profile: 1: 2 [3: 4] @ heap/1048576\n# runtime.MemStats\n# Alloc = 5\n# TotalAlloc = 123456\n# Sys = 7\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
	defer server.Close()

	got, err := totalAlloc(server.URL)
	if err != nil || got != 123456 {
		t.Fatalf("got %d, %v", got, err)
	}

	body = "404 page not found"
	if _, err := totalAlloc(server.URL); err == nil {
		t.Fatal("expected an error")
	}
}

func fakeClickHouse(t *testing.T, answer func(sql string) (int, string)) *seeder {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sql, _ := io.ReadAll(r.Body)
		status, text := answer(string(sql))
		w.WriteHeader(status)
		_, _ = io.WriteString(w, text)
	}))
	t.Cleanup(server.Close)
	return &seeder{clickhouse: server.URL}
}

func TestSettleMergesUntilOnePartIsLeft(t *testing.T) {
	left := map[string]int{"signoz_logs.logs_v2": 2, "signoz_traces.signoz_index_v3": 1}
	s := fakeClickHouse(t, func(sql string) (int, string) {
		if table, ok := strings.CutPrefix(sql, "OPTIMIZE TABLE "); ok {
			left[strings.TrimSuffix(table, " FINAL")]--
			return http.StatusOK, ""
		}
		var tables string
		for table, rounds := range left {
			if rounds > 0 {
				tables += table + "\n"
			}
		}
		return http.StatusOK, tables
	})
	if err := s.settle(time.Minute); err != nil {
		t.Fatal(err)
	}
	for table, rounds := range left {
		if rounds != 0 {
			t.Errorf("%s: %d merges left", table, rounds)
		}
	}
}

func TestSettleFails(t *testing.T) {
	s := fakeClickHouse(t, func(string) (int, string) { return http.StatusOK, "signoz_logs.logs_v2\n" })
	if err := s.settle(0); err == nil || !strings.Contains(err.Error(), "signoz_logs.logs_v2") {
		t.Errorf("timeout: %v", err)
	}
	s = fakeClickHouse(t, func(string) (int, string) { return http.StatusInternalServerError, "broken" })
	if err := s.settle(time.Minute); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("failed query: %v", err)
	}
}

func TestSend(t *testing.T) {
	batches := []batch{{message: &logspb.LogsData{}, records: 10}}

	testCases := []struct {
		name   string
		counts []string // the last one repeats
		status int
		err    string
	}{
		{name: "CountsOnlyItsOwnRecords", counts: []string{"0", "4", "10"}, status: http.StatusOK},
		{name: "LostRecords", counts: []string{"0", "4"}, status: http.StatusOK, err: "only 4 of 10 records were stored"},
		{name: "FailedBatch", counts: []string{"0"}, status: http.StatusServiceUnavailable, err: "1 of 1 batches failed"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			counts := testCase.counts
			s := fakeClickHouse(t, func(sql string) (int, string) {
				assert.Contains(t, sql, "distributed_logs_v2 WHERE startsWith(trace_id, '0000002a')")
				count := counts[0]
				if len(counts) > 1 {
					counts = counts[1:]
				}
				return http.StatusOK, count
			})
			collector := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
				rw.WriteHeader(testCase.status)
			}))
			defer collector.Close()
			s.otlp, s.patience, s.run = collector.URL, 300*time.Millisecond, 42

			result, err := s.send("/v1/logs", "logs", batches)

			if testCase.err != "" {
				require.ErrorContains(t, err, testCase.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, int64(10), result.Stored)
		})
	}
}

func TestStoredSeed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	size := [3]int{1, 2, 3}
	counts := map[string]string{"signoz_traces": "10", "signoz_logs": "20", "signoz_metrics": "30"}
	s := fakeClickHouse(t, func(sql string) (int, string) {
		for database, count := range counts {
			if strings.Contains(sql, database) {
				return http.StatusOK, count
			}
		}
		return http.StatusBadRequest, sql
	})
	assert.False(t, s.isStored(path, size), "no manifest")
	require.ErrorContains(t, s.checkEmpty(), "10 rows of traces")

	require.NoError(t, os.WriteFile(path, []byte(`{"size":[1,2,3],"ingestion":{"traces":{"sent":10},"logs":{"sent":20},"metrics":{"sent":30}}}`), 0o600))
	assert.True(t, s.isStored(path, size))
	assert.False(t, s.isStored(path, [3]int{1, 0, 3}), "another size")
	counts["signoz_metrics"] = "29"
	assert.False(t, s.isStored(path, size), "lost metrics")

	counts = map[string]string{"signoz_traces": "0", "signoz_logs": "0", "signoz_metrics": "7"}
	assert.False(t, s.isStored(path, size), "the stack was removed")
	require.NoError(t, s.checkEmpty(), "the collector reports metrics of its own")
}

func TestLogs_NoRecords(t *testing.T) {
	assert.Empty(t, newSeeder().logs(0))
}

func TestSeed_MarksItsRecords(t *testing.T) {
	s := newSeeder()
	s.run = 42
	spans, small, large := s.traces(3)
	for _, resource := range spans[0].message.(*tracepb.TracesData).ResourceSpans {
		for _, span := range resource.ScopeSpans[0].Spans {
			assert.Equal(t, []byte{0, 0, 0, 42}, span.TraceId[:4])
		}
	}
	assert.True(t, strings.HasPrefix(small, "0000002a"))
	assert.True(t, strings.HasPrefix(large, "0000002a"))
	for _, resource := range s.logs(10)[0].message.(*logspb.LogsData).ResourceLogs {
		assert.Equal(t, []byte{0, 0, 0, 42}, resource.ScopeLogs[0].LogRecords[0].TraceId[:4])
	}
	assert.Contains(t, s.metrics(1)[0].message.(*metricspb.MetricsData).ResourceMetrics[0].Resource.String(), "bench-0000002a")
}
