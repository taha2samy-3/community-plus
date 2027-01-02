<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`b6d201c5e`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53279779529).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 76.7 ms | 63.3 ms | -18% |
| Server memory per request, typical | 2.6 MB | 890.2 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.1 KB | +0% |
| Page load, typical page | 679 ms | 692 ms | +2% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 89.3 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 90.3 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.6 MB → 4.6 MB per request (-18%)
- 🟢 faster: `fields: log field names` 35.9 → 19.1 ms (-47%)
- 🟢 less memory: `fields: log field names` 1.2 MB → 187.9 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 122.0 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 82.9 → 24.7 ms (-70%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 590.1 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 129.8 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 129.5 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 67.0 → 51.9 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 1.5 MB → 401.6 KB per request (-73%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 1.0 MB per request (-49%)
- 🟢 faster: `logs: count over time, cached` 6.1 → 3.6 ms (-41%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 344.3 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-35%)
- 🟢 faster: `logs: rare text search` 62.5 → 46.5 ms (-26%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 380.2 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.2 MB per request (-28%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 408.0 KB per request (-71%)
- and 26 more

### ⚠️ Worth a look

- `services: list` returned different data for the same request, in the same version
- `traces: flame graph, 5000 spans` returned different data for the same request, in the same version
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
| dashboards: panel with 4 queries | 844 | 879 | +4% | 1075 | 1145 | 5.6 MB | 4.6 MB | 0 |  |
| traces: flame graph, 5000 spans | 711 | 692 | -3% | 1075 | 1052 | 40.9 MB | 40.6 MB | 0 |  |
| metrics: request rate by route | 386 | 376 | -3% | 462 | 461 | 1.9 MB | 952.3 KB | 0 |  |
| logs: count every 5 seconds | 305 | 296 | -3% | 435 | 410 | 9.1 MB | 7.9 MB | 0 |  |
| logs: count over time by service | 258 | 248 | -4% | 375 | 400 | 2.0 MB | 1.0 MB | 0 |  |
| logs: text search | 276 | 260 | -6% | 344 | 351 | 3.0 MB | 2.2 MB | 0 |  |
| logs: newest 1000 | 256 | 248 | -3% | 305 | 325 | 17.1 MB | 16.7 MB | 0 |  |
| services: list | 236 | 198 | -16% | 290 | 262 | 2.4 MB | 1.4 MB | 0 | 🟢 faster |
| traces: attribute filter | 267 | 209 | -22% | 342 | 262 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 214 | 192 | -10% | 294 | 256 | 5.0 MB | 4.0 MB | 0 | 🟢 faster |
| logs: top 100 users | 174 | 161 | -8% | 246 | 244 | 1.4 MB | 408.0 KB | 0 |  |
| logs: newest 100 | 178 | 181 | +2% | 233 | 226 | 2.7 MB | 1.8 MB | 0 |  |
| traces: open 5000-span trace | 164 | 157 | -4% | 209 | 207 | 10.0 MB | 9.4 MB | 0 |  |
| traces: failed spans | 216 | 159 | -26% | 267 | 195 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 163 | 130 | -20% | 199 | 168 | 12.0 MB | 11.0 MB | 0 | 🟢 faster |
| services: top operations | 142 | 115 | -19% | 179 | 144 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 129 | 110 | -15% | 159 | 140 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 97.9 | 92.0 | -6% | 130 | 128 | 1.4 MB | 316.1 KB | 0 |  |
| traces: count over time by service | 99.8 | 83.6 | -16% | 135 | 110 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 67.0 | 51.9 | -22% | 94.3 | 70.3 | 1.5 MB | 401.6 KB | 0 | 🟢 faster |
| logs: rare text search | 62.5 | 46.5 | -26% | 84.1 | 62.8 | 1.4 MB | 380.2 KB | 0 | 🟢 faster |
| services: dependency graph | 29.8 | 27.9 | -6% | 43.4 | 39.4 | 1.2 MB | 149.5 KB | 0 |  |
| fields: trace field names | 82.9 | 24.7 | -70% | 114 | 37.6 | 1.7 MB | 590.1 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 26.4 | 23.9 | -9% | 37.5 | 34.8 | 1.4 MB | 346.3 KB | 0 |  |
| fields: log field names | 35.9 | 19.1 | -47% | 49.9 | 30.7 | 1.2 MB | 187.9 KB | 0 | 🟢 faster |
| fields: metric field names | 18.4 | 18.9 | +3% | 30.6 | 30.1 | 1.1 MB | 122.0 KB | 0 |  |
| fields: values of service.name | 19.7 | 18.0 | -9% | 29.4 | 27.4 | 1.2 MB | 129.5 KB | 0 |  |
| fields: trace values of service.name | 19.6 | 18.3 | -7% | 29.4 | 27.2 | 1.2 MB | 129.8 KB | 0 |  |
| metrics: list names | 11.9 | 10.4 | -12% | 19.7 | 19.6 | 1.1 MB | 105.2 KB | 0 |  |
| dashboards: list | 4.2 | 3.3 | -23% | 12.0 | 12.2 | 1.1 MB | 90.3 KB | 0 |  |
| alerts: list rules | 3.9 | 2.7 | -32% | 11.8 | 11.8 | 1.1 MB | 89.3 KB | 0 |  |
| logs: count over time, cached | 6.1 | 3.6 | -41% | 14.1 | 11.6 | 1.5 MB | 344.3 KB | 0 | 🟢 faster |
| saved views: list | 3.4 | 2.3 | -33% | 11.1 | 11.6 | 1.1 MB | 81.5 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 247 ms | 247 ms | +0% |  |
| Peak memory | 200.1 MB | 205.9 MB | +3% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 520,000 (18,953/s) |  |  |
| Stored metrics |  | 408,000 (159,284/s) |  |  |
| Stored traces |  | 226,058 (14,099/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: a8671198af99c8e900f9f0cf0bfdceded8cbf43b
Type: cpu
Time: 2027-01-02 09:48:36 UTC
Duration: 297.09s, Total samples = 235.96s (79.42%)
Showing nodes accounting for 71s, 30.09% of 235.96s total
Dropped 3379 nodes (cum <= 1.18s)
Showing top 25 nodes out of 530
      flat  flat%   sum%        cum   cum%
    12.76s  5.41%  5.41%     12.76s  5.41%  internal/runtime/syscall/linux.Syscall6
     6.86s  2.91%  8.31%      6.86s  2.91%  runtime.procyieldAsm
     4.15s  1.76% 10.07%     77.28s 32.75%  modernc.org/sqlite/lib._yy_reduce
     3.54s  1.50% 11.57%      6.02s  2.55%  runtime.tryDeferToSpanScan
     3.45s  1.46% 13.04%      3.45s  1.46%  runtime.memmove
     2.73s  1.16% 14.19%      4.30s  1.82%  modernc.org/sqlite/lib._sqlite3GetToken
     2.70s  1.14% 15.34%      2.70s  1.14%  runtime.futex
     2.64s  1.12% 16.46%      2.64s  1.12%  modernc.org/libc.Xmemcpy
     2.52s  1.07% 17.52%      2.88s  1.22%  modernc.org/libc.(*TLS).Alloc
     2.42s  1.03% 18.55%      3.59s  1.52%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.35s     1% 19.55%      9.16s  3.88%  modernc.org/sqlite/lib._sqlite3VdbeExec
     2.35s     1% 20.54%      2.88s  1.22%  modernc.org/sqlite/lib._yy_find_shift_action
     2.14s  0.91% 21.45%      5.10s  2.16%  runtime.scanObjectsSmall
     2.08s  0.88% 22.33%     78.01s 33.06%  modernc.org/sqlite/lib._sqlite3Parser
     2.04s  0.86% 23.19%      4.32s  1.83%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     1.98s  0.84% 24.03%      9.47s  4.01%  internal/sync.(*Mutex).lockSlow
     1.98s  0.84% 24.87%     15.11s  6.40%  runtime.mallocgc
     1.95s  0.83% 25.70%      6.98s  2.96%  runtime.scanObject
     1.56s  0.66% 26.36%      1.56s  0.66%  modernc.org/sqlite/lib._keywordCode
     1.56s  0.66% 27.02%     78.55s 33.29%  modernc.org/sqlite/lib._sqlite3RunParser
     1.49s  0.63% 27.65%      2.06s  0.87%  runtime.typePointers.next
     1.46s  0.62% 28.27%      1.46s  0.62%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.45s  0.61% 28.89%      3.60s  1.53%  runtime.pcvalue
     1.43s  0.61% 29.49%      2.35s     1%  modernc.org/memory.(*Allocator).UintptrFree
     1.41s   0.6% 30.09%     10.14s  4.30%  modernc.org/sqlite/lib._sqlite3AddColumn
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: a8671198af99c8e900f9f0cf0bfdceded8cbf43b
Type: alloc_space
Time: 2027-01-02 09:50:28 UTC
Showing nodes accounting for 15.46GB, 63.28% of 24.43GB total
Dropped 1823 nodes (cum <= 0.12GB)
Showing top 25 nodes out of 300
      flat  flat%   sum%        cum   cum%
    1.43GB  5.85%  5.85%     2.43GB  9.96%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    1.40GB  5.71% 11.57%     1.40GB  5.71%  bytes.Clone (inline)
    1.34GB  5.47% 17.04%     2.19GB  8.98%  encoding/json/jsontext.(*encoderState).reformatObject
    1.20GB  4.90% 21.94%     1.20GB  4.90%  reflect.growslice
    1.11GB  4.55% 26.49%     1.11GB  4.55%  reflect.unsafe_New
    0.98GB  4.00% 30.49%     0.98GB  4.00%  github.com/SigNoz/signoz/pkg/types/spantypes.NewWaterfallSpanFromMinimal
    0.88GB  3.61% 34.11%     1.15GB  4.70%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    0.75GB  3.06% 37.17%     0.75GB  3.06%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    0.75GB  3.06% 40.23%     6.18GB 25.30%  github.com/json-iterator/go.(*frozenConfig).Marshal
    0.71GB  2.92% 43.15%     2.19GB  8.98%  encoding/json/jsontext.(*encoderState).reformatValue
    0.53GB  2.19% 45.34%     0.57GB  2.35%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.53GB  2.19% 47.53%     0.54GB  2.20%  regexp.(*Regexp).replaceAll
    0.51GB  2.10% 49.63%     1.20GB  4.92%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.44GB  1.78% 51.41%     0.46GB  1.88%  runtime/pprof.printStackRecord
    0.42GB  1.73% 53.14%     1.29GB  5.28%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.33GB  1.34% 54.49%     0.33GB  1.34%  github.com/klauspost/compress/flate.newFastEnc (inline)
    0.31GB  1.27% 55.75%     0.31GB  1.27%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.26GB  1.07% 56.82%     0.26GB  1.07%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.26GB  1.05% 57.87%     0.26GB  1.05%  github.com/klauspost/compress/flate.(*fastGen).addBlock
    0.25GB  1.00% 58.87%     0.25GB  1.00%  strings.(*Builder).WriteString (inline)
    0.24GB  0.99% 59.87%     0.35GB  1.43%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
    0.22GB  0.89% 60.75%     0.61GB  2.49%  github.com/klauspost/compress/flate.NewWriter
    0.22GB  0.88% 61.64%     0.22GB  0.88%  internal/bytealg.MakeNoZero
    0.20GB  0.83% 62.46%     0.33GB  1.34%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.20GB  0.81% 63.28%     0.51GB  2.08%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(multiIf(resource.'service.name' IS NOT NULL, resource.'s` | 317 | 286.2 | 705.6 | 16% | 520,000 | 12.3 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 154 | 415.5 | 885 | 11% | 391,824 | 52.4 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 356 | 148.4 | 197.5 | 9% | 604,276 | 12.8 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 372 | 104.7 | 319.3 | 7% | 446,587 | 8.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 846 | 44.3 | 235 | 7% | 95,648 | 16.2 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 57 | 569.8 | 815.8 | 6% | 220,124 | 194.7 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 466 | 66.7 | 211.8 | 6% | 446,587 | 8.6 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_` | 220 | 139.7 | 209.3 | 5% | 520,000 | 4.2 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 381 | 80.6 | 107 | 5% | 46,399 | 17.2 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1235 | 23.4 | 33 | 5% | 1,045 | 4.0 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 4185 | 6.6 | 13 | 5% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 196 | 135.1 | 197.2 | 5% | 516,531 | 28.9 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 1859 | 13.8 | 23 | 5% | 446 | 96.6 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 173 | 138.9 | 172.4 | 4% | 206,117 | 12.4 MB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 184 | 122.4 | 163.8 | 4% | 446,779 | 874.9 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.1 KB | +0% |
| All JavaScript | 5.8 MB | 5.9 MB | +2% |
| All CSS | 249.1 KB | 255.6 KB | +3% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| index.js | 138.5 KB | 139.6 KB |
| yAxisConfig.js | 138.6 KB | 138.6 KB |
| vendor--base-ui-react.js | 129.3 KB | 129.3 KB |
| json.worker.js | 118.4 KB | 118.4 KB |
| dist.js | 116.1 KB | 116.2 KB |
| OnboardingPageV2.js | 107.0 KB | 106.6 KB |
| vendor-antd.js | 91.0 KB | 91.0 KB |
| GeoMapPanelBody.js | 89.7 KB | 89.7 KB |

</details>

Cold load in Chromium, median of all rounds, slowest first. Times in ms.

| Page | LCP before | LCP now | Blocked before | Blocked now | Memory | DOM nodes | Requests |  |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| traces | 1136 | 1156 | 221 | 194 | 37.7 MB | 2455 | 250 |  |
| logs-6h | 1036 | 1048 | 110 | 112 | 42.4 MB | 2304 | 250 |  |
| logs | 1044 | 1028 | 118 | 112 | 42.5 MB | 2328 | 250 |  |
| metrics-6h | 696 | 920 | 88 | 88 | 28.1 MB | 1156 | 168 | 🔴 slower |
| metrics | 692 | 916 | 55 | 78 | 27.4 MB | 1130 | 168 | 🔴 slower |
| alerts | 864 | 792 | 86 | 138 | 28.4 MB | 1455 | 184 |  |
| dashboards | 604 | 712 | 94 | 91 | 28.3 MB | 1037 | 120 | 🔴 slower |
| home | 704 | 680 | 75 | 71 | 24.1 MB | 2914 | 116 |  |
| exceptions | 672 | 664 | 148 | 135 | 26.7 MB | 1736 | 166 |  |
| settings | 568 | 552 | 57 | 55 | 18.5 MB | 927 | 98 |  |
| trace-details | 740 | 548 | 181 | 176 | 54.8 MB | 3488 | 209 |  |
| service-details | 424 | 428 | 174 | 211 | 35.7 MB | 1687 | 234 |  |
| services | 416 | 408 | 134 | 120 | 18.4 MB | 960 | 85 |  |
| service-map | 408 | 408 | 109 | 105 | 17.5 MB | 722 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53279779529/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 9V74 80-Core Processor                
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       134750.5n ± 12%   502.7n ± 26%  -99.63% (p=0.002 n=6)
Compress/20000_bytes-4       166.82µ ± 16%   25.50µ ±  1%  -84.72% (p=0.002 n=6)
Compress/1000000_bytes-4      2.259m ± 38%   1.477m ±  1%  -34.64% (p=0.002 n=6)
geomean                       370.3µ         26.65µ        -92.80%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076777.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076782.0 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076921.0 ± 0%   594.0 ± 0%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        515.5       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              323.8µ ±  2%   346.3µ ± 12%   +6.93% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             2.115µ ± 12%   1.917µ ± 20%        ~ (p=0.310 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           329.2µ ± 12%   339.8µ ±  1%        ~ (p=0.065 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      85.67µ ±  2%   27.90µ ±  1%  -67.44% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    840.4µ ±  2%   257.3µ ±  1%  -69.38% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    8.077m ±  1%   2.537m ±  2%  -68.59% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    86.28m ±  3%   28.39m ±  3%  -67.09% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     7.753m ±  2%   2.062m ±  2%  -73.41% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           707.5µ ±  3%   729.0µ ±  3%   +3.04% (p=0.004 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          11.30m ±  2%   11.43m ±  2%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         59.81m ±  2%   61.39m ±  3%   +2.64% (p=0.015 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   88.67m ±  2%   89.27m ±  4%        ~ (p=0.180 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              86.10n ±  2%   92.76n ±  4%   +7.74% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         87.94n ±  4%   94.09n ±  2%   +7.00% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          129.1n ±  1%   136.1n ±  3%   +5.46% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                709.4n ±  2%   755.5n ±  2%   +6.51% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            75.81n ±  1%   81.20n ±  3%   +7.10% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           263.4n ±  5%   275.5n ±  2%   +4.59% (p=0.026 n=6)
GetUniqueSeriesKey/10_labels-4                                          742.0n ±  1%   791.1n ±  3%   +6.62% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.830µ ±  1%   1.970µ ±  1%   +7.68% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          5.047µ ±  1%   5.415µ ±  2%   +7.29% (p=0.002 n=6)
BucketCache_ConcurrentOperations-4                                      240.8µ ± 10%   164.7µ ±  5%  -31.61% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.896µ ±  1%   3.106µ ±  5%   +7.27% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       63.37µ ±  3%   68.67µ ±  4%   +8.37% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      267.6µ ±  4%   289.8µ ±  3%   +8.27% (p=0.002 n=6)
geomean                                                                 50.68µ         40.84µ        -19.41%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.169 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.589 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.06Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.8Ki ± 0%  -24.45% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.731Mi ± 2%   2.842Mi ± 1%  -23.82% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    43.48Mi ± 7%   33.46Mi ± 4%  -23.06% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.581Mi ± 1%   2.623Mi ± 1%  -26.74% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.727 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ± 0%   69.89Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.5Ki ± 0%   210.1Ki ± 0%  -14.43% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.49Ki        37.91Ki        -6.38%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.420k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60595.0 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.989 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.266 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.485 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.368k ± 0%   1.379k ± 0%  -59.05% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          2.703µ ±  3%
QueryStringToKeysSelectors/complex-4         7.224µ ±  5%
AddLogsCursorCondition-4                     933.8n ± 17%
StepIntervalForMetric/recommended_1h-4       48.77n ±  3%
StepIntervalForMetric/recommended_24h-4      58.81n ±  1%
StepIntervalForMetric/min_allowed_1h_30s-4   85.39n ±  5%
geomean                                      405.8n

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
                                        │   current   │
                                        │   sec/op    │
PostgresFormatter/JSONExtractString-4     384.2n ± 2%
PostgresFormatter/JSONExtractMapValue-4   173.6n ± 1%
PostgresFormatter/EscapeLikePattern-4     1.583µ ± 2%
geomean                                   472.6n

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
                                      │  baseline   │               current               │
                                      │   sec/op    │    sec/op     vs base               │
SQLiteFormatter/JSONExtractString-4     129.0n ± 1%   134.7n ±  2%   +4.38% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.583µ ± 4%   1.771µ ± 41%  +11.88% (p=0.002 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.542µ ± 7%   1.639µ ±  7%        ~ (p=0.093 n=6)
geomean                                 680.3n        731.1n         +7.47%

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
                                     │   current    │
                                     │    sec/op    │
EvolutionCache_Get/hit-4               2.163µ ± 10%
EvolutionCache_Get/full_miss-4         6.109µ ±  5%
EvolutionCache_Get/expired_refetch-4   4.117µ ±  3%
EvolutionCache_Get/concurrent_hit-4    2.566µ ±  5%
geomean                                3.437µ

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
                                                       │  baseline   │               current               │
                                                       │   sec/op    │    sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                      24.14m ± 8%   24.88m ±  5%        ~ (p=0.310 n=6)
CachedData_Clone_10kbuckets-4                            1.902m ± 9%   1.857m ± 19%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  4.925 ± 1%    5.182 ±  3%   +5.22% (p=0.002 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  111.0m ± 2%   116.4m ±  5%        ~ (p=0.065 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.321 ± 2%    1.349 ±  5%        ~ (p=0.093 n=6)
FormulaEvaluator_10k_Series_Complex-4                     5.325 ± 2%    5.516 ±  2%   +3.59% (p=0.002 n=6)
FormulaEvaluator_Memory_Reuse-4                          57.08m ± 1%   60.13m ±  1%   +5.34% (p=0.002 n=6)
FormulaEvaluator_LookupBuilding-4                        293.4m ± 7%   297.9m ±  7%        ~ (p=0.310 n=6)
FormulaEvaluator_EvaluationOnly-4                         6.337 ± 4%    7.882 ± 14%  +24.38% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     673.8µ ± 3%   221.5µ ±  2%  -67.13% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   32.86m ± 3%   10.25m ±  3%  -68.82% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            602.7µ ± 2%   611.2µ ±  8%        ~ (p=0.240 n=6)
geomean                                                  89.09m        76.57m        -14.05%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ± 12%   38.28Mi ± 0%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.634 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.058 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.193 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.675 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%   +0.00% (p=0.050 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.6Ki ±  0%   198.2Ki ± 0%  -26.22% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.01Mi ± 16%   10.04Mi ± 6%  -16.37% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.7Ki ±  0%   417.3Ki ± 0%   -0.34% (p=0.004 n=6)
geomean                                                  37.00Mi         35.53Mi        -3.97%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=1.000 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.658 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.286 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.115 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.113 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.784 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.790 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%   +0.00% (p=0.022 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.251k ± 0%   1.171k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.333k ± 0%   -2.88% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   160.40m ± 2%   49.67m ± 5%  -69.03% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


