<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`b3804df2c`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/52908518739).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 52.2 ms | 43.4 ms | -17% |
| Server memory per request, typical | 2.8 MB | 959.7 KB | -67% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 858.5 KB | 858.9 KB | +0% |
| Page load, typical page | 959 ms | 945 ms | -1% |

### ❌ Problems

- `logs: attribute filter` returns **different data** than the baseline
- `logs: newest 100` returns **different data** than the baseline
- `logs: newest 1000` returns **different data** than the baseline
- `logs: text search` returns **different data** than the baseline

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 87.4 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 88.3 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.1 MB per request (-24%)
- 🟢 faster: `fields: log field names` 35.5 → 14.8 ms (-58%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 197.9 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 115.9 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 52.1 → 17.5 ms (-66%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 587.0 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 135.0 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 124.2 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 94.6 → 71.9 ms (-24%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 1.9 MB per request (-35%)
- 🟢 less memory: `logs: count every 5 seconds` 9.1 MB → 7.4 MB per request (-18%)
- 🟢 faster: `logs: count over time by service` 120 → 105 ms (-12%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 870.8 KB per request (-57%)
- 🟢 less memory: `logs: count over time, cached` 1.4 MB → 332.3 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 44.8 → 32.8 ms (-27%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.5 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-34%)
- and 26 more

### ⚠️ Worth a look

- `services: list` returned different data for the same request, in the same version
- page `home`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `services`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `service-details`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `service-map`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `logs`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `logs-6h`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `traces`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `trace-details`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `exceptions`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `metrics`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `metrics-6h`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `dashboards`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `alerts`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `settings`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)

### Server under load

Real ClickHouse and server, 4 parallel requests, median of all rounds, slowest first. Times in ms, memory is what the server allocates per request.

| Request | p50 before | p50 now | Change | p95 before | p95 now | Memory before | Memory now | Failed |  |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dashboards: panel with 4 queries | 499 | 468 | -6% | 617 | 562 | 5.4 MB | 4.1 MB | 0 |  |
| traces: flame graph, 5000 spans | 413 | 416 | +1% | 472 | 518 | 40.6 MB | 39.8 MB | 0 |  |
| traces: open 5000-span trace | 537 | 384 | -29% | 583 | 438 | 118.3 MB | 107.6 MB | 0 | 🟢 faster |
| metrics: request rate by route | 261 | 260 | -1% | 306 | 296 | 1.8 MB | 779.9 KB | 0 |  |
| logs: text search | 183 | 165 | -10% | 217 | 207 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 180 | 168 | -7% | 242 | 206 | 16.9 MB | 15.9 MB | 0 |  |
| logs: count every 5 seconds | 148 | 135 | -9% | 191 | 179 | 9.1 MB | 7.4 MB | 0 |  |
| traces: attribute filter | 164 | 134 | -18% | 190 | 160 | 6.3 MB | 5.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 128 | 121 | -6% | 161 | 150 | 2.7 MB | 1.7 MB | 0 |  |
| logs: count over time by service | 120 | 105 | -12% | 159 | 148 | 2.0 MB | 870.8 KB | 0 | 🟢 faster |
| traces: failed spans | 135 | 113 | -16% | 168 | 141 | 5.8 MB | 4.9 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 133 | 110 | -17% | 176 | 140 | 4.9 MB | 3.9 MB | 0 | 🟢 faster |
| logs: top 100 users | 95.5 | 90.7 | -5% | 131 | 127 | 1.4 MB | 349.9 KB | 0 |  |
| services: list | 116 | 97.9 | -16% | 143 | 123 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 99.4 | 87.1 | -12% | 123 | 111 | 11.8 MB | 10.1 MB | 0 | 🟢 faster |
| logs: attribute filter | 94.6 | 71.9 | -24% | 127 | 104 | 3.0 MB | 1.9 MB | 0 | 🟢 faster |
| traces: open small trace | 72.1 | 73.0 | +1% | 104 | 101 | 1.3 MB | 306.9 KB | 0 |  |
| services: top operations | 83.9 | 71.8 | -14% | 105 | 96.3 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 63.8 | 58.2 | -9% | 81.6 | 84.5 | 2.3 MB | 1.2 MB | 0 |  |
| traces: count over time by service | 54.8 | 46.0 | -16% | 69.9 | 60.7 | 2.2 MB | 1.1 MB | 0 | 🟢 faster |
| logs: rare text search | 44.8 | 32.8 | -27% | 62.5 | 45.0 | 1.4 MB | 368.5 KB | 0 | 🟢 faster |
| services: dependency graph | 20.0 | 19.3 | -3% | 28.1 | 26.2 | 1.2 MB | 144.1 KB | 0 |  |
| fields: trace field names | 52.1 | 17.5 | -66% | 74.5 | 25.4 | 1.7 MB | 587.0 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 18.7 | 16.8 | -10% | 27.4 | 24.3 | 1.4 MB | 339.8 KB | 0 |  |
| fields: log field names | 35.5 | 14.8 | -58% | 46.8 | 22.6 | 1.3 MB | 197.9 KB | 0 | 🟢 faster |
| fields: values of service.name | 13.8 | 12.9 | -6% | 20.5 | 19.5 | 1.1 MB | 124.2 KB | 0 |  |
| fields: metric field names | 12.7 | 11.7 | -7% | 20.0 | 19.2 | 1.1 MB | 115.9 KB | 0 |  |
| fields: trace values of service.name | 14.4 | 13.1 | -9% | 20.8 | 19.1 | 1.2 MB | 135.0 KB | 0 |  |
| metrics: list names | 7.8 | 6.9 | -12% | 13.7 | 13.3 | 1.1 MB | 101.1 KB | 0 |  |
| logs: count over time, cached | 3.4 | 2.4 | -30% | 8.3 | 7.9 | 1.4 MB | 332.3 KB | 0 |  |
| dashboards: list | 2.8 | 2.4 | -14% | 7.7 | 7.1 | 1.1 MB | 88.3 KB | 0 |  |
| alerts: list rules | 2.5 | 2.1 | -16% | 7.3 | 6.7 | 1.1 MB | 87.4 KB | 0 |  |
| saved views: list | 2.4 | 1.9 | -20% | 7.3 | 6.6 | 1.1 MB | 79.7 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 126 ms | 224 ms | +78% |  |
| Peak memory | 450.8 MB | 428.2 MB | -5% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (48,740/s) |  |  |
| Stored metrics |  | 408,000 (238,338/s) |  |  |
| Stored traces |  | 205,529 (45,767/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 16ba14df77d483442c991223010e07e33d0ff1ee
Type: cpu
Time: 2026-12-31 06:00:28 UTC
Duration: 297s, Total samples = 203.14s (68.40%)
Showing nodes accounting for 64.65s, 31.83% of 203.14s total
Dropped 3201 nodes (cum <= 1.02s)
Showing top 25 nodes out of 535
      flat  flat%   sum%        cum   cum%
    14.28s  7.03%  7.03%     14.28s  7.03%  internal/runtime/syscall/linux.Syscall6
     4.99s  2.46%  9.49%      4.99s  2.46%  runtime.memmove
     4.91s  2.42% 11.90%      7.83s  3.85%  runtime.tryDeferToSpanScan
     3.50s  1.72% 13.63%      7.27s  3.58%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     3.18s  1.57% 15.19%      3.18s  1.57%  runtime.procyieldAsm
     2.78s  1.37% 16.56%      3.51s  1.73%  internal/sync.(*Mutex).Unlock (inline)
     2.73s  1.34% 17.90%      3.41s  1.68%  runtime.step
     2.64s  1.30% 19.20%      7.59s  3.74%  runtime.scanObject
     2.37s  1.17% 20.37%      2.37s  1.17%  runtime.futex
     1.88s  0.93% 21.30%      1.88s  0.93%  internal/runtime/maps.memHashAES
     1.82s   0.9% 22.19%         6s  2.95%  runtime.pcvalue
     1.78s  0.88% 23.07%      1.85s  0.91%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.72s  0.85% 23.91%      7.03s  3.46%  text/tabwriter.(*Writer).Write
     1.64s  0.81% 24.72%      2.95s  1.45%  runtime.mallocgcSmallScanNoHeaderSC2
     1.47s  0.72% 25.45%      1.47s  0.72%  runtime.memclrNoHeapPointers
     1.46s  0.72% 26.16%      1.78s  0.88%  runtime.typePointers.next
     1.41s  0.69% 26.86%     18.37s  9.04%  runtime.mallocgc
     1.35s  0.66% 27.52%      2.10s  1.03%  internal/runtime/maps.(*Iter).Next
     1.35s  0.66% 28.19%      1.89s  0.93%  runtime.gcmarknewobject
     1.34s  0.66% 28.85%     32.58s 16.04%  modernc.org/sqlite/lib._yy_reduce
     1.28s  0.63% 29.48%      1.28s  0.63%  runtime.spanClass.sizeclass (inline)
     1.26s  0.62% 30.10%      1.28s  0.63%  github.com/klauspost/compress/flate.hashLen (inline)
     1.24s  0.61% 30.71%      1.24s  0.61%  modernc.org/libc.Xmemcpy
     1.16s  0.57% 31.28%      2.17s  1.07%  runtime.mallocgcTinySC2
     1.11s  0.55% 31.83%      1.11s  0.55%  runtime.nextFreeFast (inline)
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 16ba14df77d483442c991223010e07e33d0ff1ee
Type: alloc_space
Time: 2026-12-31 06:02:17 UTC
Showing nodes accounting for 28.04GB, 63.41% of 44.22GB total
Dropped 1799 nodes (cum <= 0.22GB)
Showing top 25 nodes out of 288
      flat  flat%   sum%        cum   cum%
    2.45GB  5.53%  5.53%     3.72GB  8.40%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    2.18GB  4.93% 10.46%     2.18GB  4.93%  reflect.growslice
    2.16GB  4.89% 15.36%     2.16GB  4.89%  bytes.Clone (inline)
    2.15GB  4.87% 20.22%     3.49GB  7.88%  encoding/json/jsontext.(*encoderState).reformatObject
    1.81GB  4.10% 24.32%     1.81GB  4.10%  reflect.unsafe_New
    1.55GB  3.50% 27.82%    12.79GB 28.93%  github.com/json-iterator/go.(*frozenConfig).Marshal
    1.45GB  3.27% 31.09%     1.66GB  3.76%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
    1.42GB  3.22% 34.31%     1.87GB  4.22%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    1.30GB  2.93% 37.24%     1.30GB  2.93%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    1.10GB  2.48% 39.72%     3.49GB  7.88%  encoding/json/jsontext.(*encoderState).reformatValue
    0.98GB  2.21% 41.94%     1.07GB  2.43%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
    0.92GB  2.09% 44.03%     0.93GB  2.10%  regexp.(*Regexp).replaceAll
    0.91GB  2.07% 46.09%     0.91GB  2.07%  github.com/json-iterator/go.(*Stream).Write
    0.91GB  2.05% 48.14%     0.91GB  2.05%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
    0.86GB  1.94% 50.08%     0.94GB  2.13%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.82GB  1.85% 51.93%     0.82GB  1.85%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.81GB  1.83% 53.76%     1.93GB  4.37%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.73GB  1.65% 55.41%     2.21GB  4.99%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.58GB  1.32% 56.73%     0.91GB  2.05%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.56GB  1.27% 58.00%     1.25GB  2.83%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
    0.55GB  1.23% 59.23%     0.56GB  1.27%  runtime/pprof.printStackRecord
    0.51GB  1.16% 60.39%     0.51GB  1.16%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.45GB  1.02% 61.42%     0.97GB  2.18%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
    0.45GB  1.02% 62.43%     0.45GB  1.02%  github.com/klauspost/compress/flate.newFastEnc
    0.43GB  0.98% 63.41%     0.61GB  1.38%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 696 | 95.7 | 239.2 | 13% | 500,000 | 12.4 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 234 | 256.7 | 444.8 | 12% | 391,824 | 53.9 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 518 | 94 | 126 | 10% | 607,312 | 26.0 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 584 | 71.1 | 122 | 8% | 59,392 | 26.6 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1283 | 25.4 | 133 | 6% | 95,820 | 20.7 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 92 | 327.1 | 400.5 | 6% | 83,453 | 153.2 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 6810 | 4.2 | 8 | 6% | 1 | 8.8 KB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 689 | 40.5 | 110.6 | 6% | 205,529 | 12.9 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1819 | 14.3 | 20 | 5% | 1,045 | 4.0 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 327 | 79.4 | 102 | 5% | 288,982 | 16.4 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 397 | 65.2 | 97.2 | 5% | 500,000 | 4.1 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2896 | 8.1 | 12 | 5% | 446 | 96.6 KB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 862 | 27.2 | 77.9 | 5% | 205,529 | 12.5 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 277 | 79.5 | 100.2 | 4% | 180,969 | 12.4 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 321 | 65.3 | 83 | 4% | 189,955 | 17.0 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 858.9 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +0% |
| All CSS | 249.1 KB | 249.6 KB | +0% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| index.js | 138.5 KB | 138.9 KB |
| yAxisConfig.js | 138.6 KB | 138.6 KB |
| vendor--base-ui-react.js | 129.3 KB | 129.3 KB |
| json.worker.js | 118.4 KB | 118.4 KB |
| dist.js | 116.1 KB | 116.1 KB |
| OnboardingPageV2.js | 107.0 KB | 107.0 KB |
| vendor-antd.js | 91.0 KB | 91.0 KB |
| GeoMapPanelBody.js | 89.7 KB | 89.7 KB |

</details>

Cold load in Chromium, median of all rounds, slowest first. Times in ms.

| Page | LCP before | LCP now | Blocked before | Blocked now | Memory | DOM nodes | Requests |  |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| traces | 1576 | 1576 | 384 | 418 | 46.7 MB | 2690 | 250 |  |
| logs-6h | 1424 | 1456 | 268 | 273 | 44.7 MB | 2301 | 250 |  |
| logs | 1436 | 1444 | 270 | 289 | 49.5 MB | 2213 | 250 |  |
| alerts | 1224 | 1256 | 278 | 286 | 30.3 MB | 1444 | 185 |  |
| metrics-6h | 976 | 1016 | 185 | 156 | 30.1 MB | 1116 | 169 |  |
| trace-details | 1024 | 996 | 347 | 331 | 54.2 MB | 3464 | 208 |  |
| metrics | 984 | 980 | 159 | 147 | 29.9 MB | 1116 | 169 |  |
| home | 952 | 960 | 146 | 174 | 24.1 MB | 2894 | 118 |  |
| dashboards | 972 | 956 | 236 | 240 | 23.9 MB | 1022 | 121 |  |
| exceptions | 940 | 912 | 300 | 294 | 24.8 MB | 1728 | 167 |  |
| settings | 772 | 760 | 115 | 110 | 16.2 MB | 877 | 100 |  |
| service-details | 596 | 576 | 437 | 305 | 32.3 MB | 1678 | 235 |  |
| service-map | 632 | 556 | 216 | 207 | 17.3 MB | 715 | 75 |  |
| services | 568 | 540 | 231 | 225 | 18.1 MB | 953 | 87 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/52908518739/browser-logs.png)


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       168576.0n ±  3%   739.8n ± 25%  -99.56% (p=0.002 n=6)
Compress/20000_bytes-4       283.62µ ± 18%   37.93µ ±  0%  -86.63% (p=0.002 n=6)
Compress/1000000_bytes-4      3.119m ±  1%   1.956m ±  2%  -37.30% (p=0.002 n=6)
geomean                       530.3µ         38.00µ        -92.83%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076781.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076787.0 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076975.0 ± 0%   628.0 ± 2%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        525.5       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               482.9µ ±  1%   483.9µ ±  6%        ~ (p=0.132 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.487µ ±  1%   2.507µ ± 22%        ~ (p=0.394 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            488.1µ ± 11%   488.7µ ±  1%        ~ (p=0.937 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      110.85µ ± 10%   36.65µ ±  0%  -66.94% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     989.5µ ±  1%   343.9µ ±  1%  -65.24% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                     9.805m ±  1%   3.359m ±  1%  -65.74% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    103.12m ±  3%   37.57m ±  4%  -63.57% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                      9.297m ±  1%   2.539m ±  1%  -72.69% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.013m ±  0%   1.009m ±  1%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           15.37m ±  2%   15.24m ±  1%   -0.81% (p=0.026 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          79.48m ±  1%   79.57m ±  1%        ~ (p=0.818 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    111.5m ±  1%   112.5m ±  2%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               121.1n ±  1%   120.4n ±  1%        ~ (p=0.084 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          120.7n ±  1%   120.1n ±  1%        ~ (p=0.699 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           186.9n ±  2%   183.9n ±  2%   -1.58% (p=0.048 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 988.6n ±  1%   974.6n ±  0%   -1.42% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                             97.98n ±  1%   97.89n ±  1%        ~ (p=0.413 n=6)
GetUniqueSeriesKey/5_labels-4                                            349.2n ±  7%   343.9n ±  1%   -1.53% (p=0.009 n=6)
GetUniqueSeriesKey/10_labels-4                                           951.4n ±  2%   946.0n ±  2%        ~ (p=0.485 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.316µ ±  1%   2.312µ ±  2%        ~ (p=0.853 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.246µ ±  1%   6.167µ ±  1%   -1.26% (p=0.002 n=6)
BucketCache_ConcurrentOperations-4                                       356.4µ ±  7%   234.4µ ±  3%  -34.22% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.291µ ±  2%   3.196µ ±  2%   -2.87% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        89.20µ ±  3%   87.51µ ±  1%        ~ (p=0.065 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       376.6µ ±  2%   369.9µ ±  2%   -1.77% (p=0.015 n=6)
geomean                                                                  66.81µ         52.35µ        -21.63%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.937 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%   -0.02% (p=0.015 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.6Ki ± 0%  -24.49% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.712Mi ± 0%   2.851Mi ± 0%  -23.20% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.81Mi ± 6%   33.23Mi ± 5%  -20.52% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.589Mi ± 1%   2.630Mi ± 1%  -26.73% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.329 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.871Mi ± 0%   4.870Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%   -0.00% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.92Mi ± 0%   69.90Mi ± 0%        ~ (p=0.394 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.9Ki ± 1%   210.2Ki ± 0%  -14.15% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.42Ki        37.91Ki        -6.22%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60595.0 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.141 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%   -0.00% (p=0.045 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.104 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.366k ± 0%   1.380k ± 0%  -59.00% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          3.698µ ± 1%
QueryStringToKeysSelectors/complex-4         9.915µ ± 1%
AddLogsCursorCondition-4                     1.062µ ± 1%
StepIntervalForMetric/recommended_1h-4       55.95n ± 0%
StepIntervalForMetric/recommended_24h-4      64.24n ± 5%
StepIntervalForMetric/min_allowed_1h_30s-4   98.58n ± 1%
geomean                                      489.8n

                                           │    current     │
                                           │      B/op      │
QueryStringToKeysSelectors/simple-4          2.078Ki ± 0%
QueryStringToKeysSelectors/complex-4         4.320Ki ± 0%
AddLogsCursorCondition-4                     1.008Ki ± 0%
StepIntervalForMetric/recommended_1h-4         0.000 ± 0%
StepIntervalForMetric/recommended_24h-4        0.000 ± 0%
StepIntervalForMetric/min_allowed_1h_30s-4     0.000 ± 0%
geomean                                                   ¹
¹ summaries must be >0 to compute geomean

                                           │   current    │
                                           │  allocs/op   │
QueryStringToKeysSelectors/simple-4          25.00 ± 0%
QueryStringToKeysSelectors/complex-4         45.00 ± 0%
AddLogsCursorCondition-4                     23.00 ± 0%
StepIntervalForMetric/recommended_1h-4       0.000 ± 0%
StepIntervalForMetric/recommended_24h-4      0.000 ± 0%
StepIntervalForMetric/min_allowed_1h_30s-4   0.000 ± 0%
geomean                                                 ¹
¹ summaries must be >0 to compute geomean

pkg: github.com/SigNoz/signoz/pkg/sqlstore/postgressqlstore
                                        │   current    │
                                        │    sec/op    │
PostgresFormatter/JSONExtractString-4     479.8n ± 19%
PostgresFormatter/JSONExtractMapValue-4   281.1n ± 23%
PostgresFormatter/EscapeLikePattern-4     1.816µ ±  2%
geomean                                   625.6n

                                        │   current    │
                                        │     B/op     │
PostgresFormatter/JSONExtractString-4       304.0 ± 0%
PostgresFormatter/JSONExtractMapValue-4     152.0 ± 0%
PostgresFormatter/EscapeLikePattern-4     6.633Ki ± 0%
geomean                                     679.6

                                        │  current   │
                                        │ allocs/op  │
PostgresFormatter/JSONExtractString-4     13.00 ± 0%
PostgresFormatter/JSONExtractMapValue-4   6.000 ± 0%
PostgresFormatter/EscapeLikePattern-4     8.000 ± 0%
geomean                                   8.545

pkg: github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore
                                      │   baseline   │              current               │
                                      │    sec/op    │    sec/op     vs base              │
SQLiteFormatter/JSONExtractString-4     163.4n ±  1%   157.7n ±  1%  -3.49% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.989µ ±  1%   2.031µ ±  3%  +2.11% (p=0.013 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.968µ ± 47%   1.855µ ± 28%       ~ (p=0.485 n=6)
geomean                                 861.5n         840.5n        -2.44%

                                      │   baseline   │               current                │
                                      │     B/op     │     B/op      vs base                │
SQLiteFormatter/JSONExtractString-4       128.0 ± 0%     128.0 ± 0%       ~ (p=1.000 n=6) ¹
SQLiteFormatter/JSONExtractMapValue-4   6.673Ki ± 0%   6.673Ki ± 0%       ~ (p=1.000 n=6) ¹
SQLiteFormatter/EscapeLikePattern-4     6.633Ki ± 0%   6.633Ki ± 0%       ~ (p=1.000 n=6) ¹
geomean                                 1.769Ki        1.769Ki       +0.00%
¹ all samples are equal

                                      │  baseline  │              current               │
                                      │ allocs/op  │ allocs/op   vs base                │
SQLiteFormatter/JSONExtractString-4     4.000 ± 0%   4.000 ± 0%       ~ (p=1.000 n=6) ¹
SQLiteFormatter/JSONExtractMapValue-4   12.00 ± 0%   12.00 ± 0%       ~ (p=1.000 n=6) ¹
SQLiteFormatter/EscapeLikePattern-4     8.000 ± 0%   8.000 ± 0%       ~ (p=1.000 n=6) ¹
geomean                                 7.268        7.268       +0.00%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/telemetrymetadata
                                     │   current   │
                                     │   sec/op    │
EvolutionCache_Get/hit-4               2.528µ ± 2%
EvolutionCache_Get/full_miss-4         8.231µ ± 7%
EvolutionCache_Get/expired_refetch-4   5.082µ ± 2%
EvolutionCache_Get/concurrent_hit-4    3.036µ ± 1%
geomean                                4.233µ

                                     │   current    │
                                     │     B/op     │
EvolutionCache_Get/hit-4               1.836Ki ± 0%
EvolutionCache_Get/full_miss-4         3.617Ki ± 0%
EvolutionCache_Get/expired_refetch-4   3.617Ki ± 0%
EvolutionCache_Get/concurrent_hit-4    1.836Ki ± 0%
geomean                                2.577Ki

                                     │  current   │
                                     │ allocs/op  │
EvolutionCache_Get/hit-4               20.00 ± 0%
EvolutionCache_Get/full_miss-4         43.00 ± 0%
EvolutionCache_Get/expired_refetch-4   43.00 ± 0%
EvolutionCache_Get/concurrent_hit-4    20.00 ± 0%
geomean                                29.33

pkg: github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5
                                                       │   baseline   │               current               │
                                                       │    sec/op    │    sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                      30.88m ±  3%   30.56m ±  2%        ~ (p=0.180 n=6)
CachedData_Clone_10kbuckets-4                            2.199m ± 18%   2.255m ± 16%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  7.130 ±  2%    7.244 ±  1%   +1.61% (p=0.026 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  144.2m ±  3%   146.1m ±  4%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.823 ±  3%    1.839 ±  2%        ~ (p=0.093 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.667 ±  1%    7.772 ±  2%        ~ (p=0.132 n=6)
FormulaEvaluator_Memory_Reuse-4                          71.76m ±  2%   72.89m ±  1%        ~ (p=0.132 n=6)
FormulaEvaluator_LookupBuilding-4                        309.6m ±  6%   317.3m ±  2%        ~ (p=0.240 n=6)
FormulaEvaluator_EvaluationOnly-4                         8.814 ±  2%    8.745 ±  2%   -0.78% (p=0.041 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     787.1µ ±  1%   271.5µ ±  2%  -65.50% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   36.25m ±  3%   11.82m ±  3%  -67.40% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            798.6µ ±  1%   765.5µ ±  1%   -4.15% (p=0.002 n=6)
geomean                                                  113.0m         94.67m        -16.25%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  8%   38.28Mi ± 0%        ~ (p=0.310 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.693 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.738 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.35Mi ± 0%   +0.01% (p=0.041 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.143 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.673 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.126 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.6Ki ±  1%   198.4Ki ± 0%  -26.15% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.50Mi ± 11%   10.12Mi ± 6%  -19.09% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.2Ki ±  0%   417.6Ki ± 0%        ~ (p=0.310 n=6)
geomean                                                  37.12Mi         35.56Mi        -4.21%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.394 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.660 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.853 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.613 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.552 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.593 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.258 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.141 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.258k ± 0%   1.173k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   213.27m ± 1%   61.94m ± 1%  -70.96% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


