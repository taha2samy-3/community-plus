<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`c825977ca`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53080279074).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 74.4 ms | 59.5 ms | -20% |
| Server memory per request, typical | 2.9 MB | 1006.9 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 859.7 KB | +0% |
| Page load, typical page | 971 ms | 1004 ms | +3% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 89.2 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 90.2 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.6 MB → 4.6 MB per request (-19%)
- 🟢 faster: `fields: log field names` 49.0 → 18.9 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 201.5 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 119.8 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 74.8 → 22.5 ms (-70%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 591.1 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 129.8 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 129.0 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 126 → 101 ms (-20%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 faster: `logs: count every 5 seconds` 233 → 208 ms (-11%)
- 🟢 faster: `logs: count over time by service` 189 → 159 ms (-16%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 967.5 KB per request (-53%)
- 🟢 faster: `logs: count over time, cached` 5.7 → 3.5 ms (-38%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 349.2 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-34%)
- 🟢 faster: `logs: rare text search` 61.1 → 43.3 ms (-29%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 379.7 KB per request (-74%)
- and 31 more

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
| dashboards: panel with 4 queries | 730 | 694 | -5% | 904 | 874 | 5.6 MB | 4.6 MB | 0 |  |
| traces: open 5000-span trace | 922 | 679 | -26% | 1146 | 790 | 123.2 MB | 112.7 MB | 0 | 🟢 faster |
| traces: flame graph, 5000 spans | 632 | 600 | -5% | 764 | 671 | 41.1 MB | 40.7 MB | 0 |  |
| metrics: request rate by route | 368 | 357 | -3% | 427 | 449 | 1.9 MB | 922.2 KB | 0 |  |
| logs: newest 1000 | 254 | 255 | +1% | 315 | 309 | 17.4 MB | 16.7 MB | 0 |  |
| logs: text search | 273 | 252 | -8% | 338 | 306 | 3.0 MB | 2.0 MB | 0 |  |
| logs: count every 5 seconds | 233 | 208 | -11% | 302 | 271 | 9.1 MB | 8.1 MB | 0 | 🟢 faster |
| logs: count over time by service | 189 | 159 | -16% | 242 | 248 | 2.0 MB | 967.5 KB | 0 | 🟢 faster |
| traces: attribute filter | 242 | 190 | -21% | 314 | 231 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: newest 100 | 187 | 178 | -4% | 238 | 230 | 2.7 MB | 1.8 MB | 0 |  |
| logs: top 100 users | 144 | 134 | -7% | 208 | 207 | 1.4 MB | 406.9 KB | 0 |  |
| traces: failed spans | 179 | 146 | -18% | 221 | 197 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| services: list | 171 | 144 | -16% | 212 | 180 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 173 | 146 | -16% | 213 | 174 | 5.0 MB | 4.1 MB | 0 |  |
| metrics: average CPU by pod | 150 | 123 | -18% | 184 | 156 | 12.0 MB | 10.9 MB | 0 | 🟢 faster |
| services: top operations | 124 | 97.6 | -21% | 155 | 134 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 126 | 101 | -20% | 157 | 129 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: open small trace | 103 | 91.8 | -11% | 131 | 128 | 1.4 MB | 321.5 KB | 0 |  |
| traces: p99 over time by service | 98.0 | 81.2 | -17% | 119 | 110 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 81.3 | 66.3 | -18% | 108 | 86.2 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 61.1 | 43.3 | -29% | 79.0 | 59.1 | 1.4 MB | 379.7 KB | 0 | 🟢 faster |
| services: dependency graph | 25.2 | 24.6 | -3% | 37.1 | 34.5 | 1.2 MB | 149.1 KB | 0 |  |
| fields: trace field names | 74.8 | 22.5 | -70% | 98.0 | 31.9 | 1.7 MB | 591.1 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 24.0 | 21.4 | -11% | 35.6 | 30.8 | 1.4 MB | 350.3 KB | 0 | 🟢 faster |
| fields: log field names | 49.0 | 18.9 | -61% | 67.6 | 28.0 | 1.3 MB | 201.5 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 17.6 | 17.1 | -3% | 26.5 | 26.0 | 1.2 MB | 129.8 KB | 0 |  |
| fields: values of service.name | 17.7 | 16.4 | -7% | 25.7 | 24.1 | 1.2 MB | 129.0 KB | 0 |  |
| fields: metric field names | 15.8 | 14.3 | -9% | 24.5 | 22.3 | 1.1 MB | 119.8 KB | 0 |  |
| metrics: list names | 10.1 | 8.9 | -12% | 17.2 | 14.9 | 1.1 MB | 104.0 KB | 0 |  |
| alerts: list rules | 3.6 | 2.5 | -32% | 11.0 | 11.2 | 1.1 MB | 89.2 KB | 0 |  |
| dashboards: list | 4.1 | 3.0 | -27% | 11.6 | 11.2 | 1.1 MB | 90.2 KB | 0 |  |
| saved views: list | 3.3 | 2.3 | -31% | 10.8 | 11.0 | 1.1 MB | 81.5 KB | 0 |  |
| logs: count over time, cached | 5.7 | 3.5 | -38% | 13.1 | 10.9 | 1.5 MB | 349.2 KB | 0 | 🟢 faster |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 244 ms | 252 ms | +3% |  |
| Peak memory | 416.2 MB | 461.3 MB | +11% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (31,590/s) |  |  |
| Stored metrics |  | 408,000 (156,886/s) |  |  |
| Stored traces |  | 225,529 (14,394/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 7ffacde14c55f88cb207e650091123094127297d
Type: cpu
Time: 2027-01-01 03:20:50 UTC
Duration: 297.15s, Total samples = 248.42s (83.60%)
Showing nodes accounting for 75.79s, 30.51% of 248.42s total
Dropped 3284 nodes (cum <= 1.24s)
Showing top 25 nodes out of 536
      flat  flat%   sum%        cum   cum%
    13.14s  5.29%  5.29%     13.14s  5.29%  internal/runtime/syscall/linux.Syscall6
     6.38s  2.57%  7.86%      6.38s  2.57%  runtime.procyieldAsm
     4.97s  2.00%  9.86%      7.86s  3.16%  runtime.tryDeferToSpanScan
     4.91s  1.98% 11.83%      4.91s  1.98%  runtime.memmove
     3.52s  1.42% 13.25%     71.71s 28.87%  modernc.org/sqlite/lib._yy_reduce
     3.04s  1.22% 14.48%      7.10s  2.86%  runtime.scanObjectsSmall
     2.84s  1.14% 15.62%         6s  2.42%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.84s  1.14% 16.76%      4.51s  1.82%  modernc.org/sqlite/lib._sqlite3GetToken
     2.66s  1.07% 17.83%      2.66s  1.07%  runtime.futex
     2.61s  1.05% 18.88%      2.98s  1.20%  modernc.org/libc.(*TLS).Alloc
     2.35s  0.95% 19.83%      8.68s  3.49%  modernc.org/sqlite/lib._sqlite3VdbeExec
     2.32s  0.93% 20.76%      3.29s  1.32%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.27s  0.91% 21.68%      2.27s  0.91%  runtime.memclrNoHeapPointers
     2.20s  0.89% 22.56%      2.20s  0.89%  modernc.org/libc.Xmemcpy
     2.18s  0.88% 23.44%     18.60s  7.49%  runtime.mallocgc
     2.15s  0.87% 24.31%     72.46s 29.17%  modernc.org/sqlite/lib._sqlite3Parser
     1.97s  0.79% 25.10%      7.29s  2.93%  runtime.scanObject
     1.95s  0.78% 25.88%      8.79s  3.54%  internal/sync.(*Mutex).lockSlow
     1.92s  0.77% 26.66%      2.53s  1.02%  modernc.org/sqlite/lib._yy_find_shift_action
     1.72s  0.69% 27.35%      2.25s  0.91%  runtime.typePointers.next
     1.70s  0.68% 28.03%      2.91s  1.17%  runtime.mallocgcSmallScanNoHeaderSC2
     1.67s  0.67% 28.71%      1.67s  0.67%  modernc.org/sqlite/lib._keywordCode
     1.52s  0.61% 29.32%      9.32s  3.75%  modernc.org/sqlite/lib._sqlite3AddColumn
     1.50s   0.6% 29.92%      2.73s  1.10%  regexp.(*Regexp).tryBacktrack
     1.46s  0.59% 30.51%      1.47s  0.59%  encoding/json/internal/jsonwire.ConsumeSimpleString
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 7ffacde14c55f88cb207e650091123094127297d
Type: alloc_space
Time: 2027-01-01 03:22:43 UTC
Showing nodes accounting for 20060.01MB, 60.97% of 32901.55MB total
Dropped 1905 nodes (cum <= 164.51MB)
Showing top 25 nodes out of 296
      flat  flat%   sum%        cum   cum%
 1711.43MB  5.20%  5.20%  2954.54MB  8.98%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 1595.33MB  4.85% 10.05%  1595.33MB  4.85%  bytes.Clone (inline)
 1527.01MB  4.64% 14.69%  1527.01MB  4.64%  reflect.growslice
 1390.80MB  4.23% 18.92%  2534.50MB  7.70%  encoding/json/jsontext.(*encoderState).reformatObject
 1282.21MB  3.90% 22.82%  1282.21MB  3.90%  reflect.unsafe_New
 1124.65MB  3.42% 26.23%  9480.32MB 28.81%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1056.06MB  3.21% 29.44%  1392.58MB  4.23%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1002.81MB  3.05% 32.49%  1002.81MB  3.05%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
  981.23MB  2.98% 35.47%  1121.74MB  3.41%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
  960.08MB  2.92% 38.39%  2534.50MB  7.70%  encoding/json/jsontext.(*encoderState).reformatValue
  668.92MB  2.03% 40.43%   668.92MB  2.03%  github.com/json-iterator/go.(*Stream).WriteString
  665.51MB  2.02% 42.45%   670.64MB  2.04%  regexp.(*Regexp).replaceAll
  637.65MB  1.94% 44.39%   694.16MB  2.11%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  604.66MB  1.84% 46.22%   664.23MB  2.02%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  566.92MB  1.72% 47.95%  1365.20MB  4.15%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  544.65MB  1.66% 49.60%   544.65MB  1.66%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath
  501.61MB  1.52% 51.13%  1626.27MB  4.94%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  500.01MB  1.52% 52.65%   520.15MB  1.58%  runtime/pprof.printStackRecord
  472.26MB  1.44% 54.08%   472.26MB  1.44%  github.com/json-iterator/go.(*Stream).Write
  430.01MB  1.31% 55.39%   652.02MB  1.98%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  424.56MB  1.29% 56.68%   424.56MB  1.29%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  369.58MB  1.12% 57.80%   848.67MB  2.58%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  360.66MB  1.10% 58.90%   360.66MB  1.10%  github.com/klauspost/compress/flate.newFastEnc
  350.37MB  1.06% 59.96%   350.37MB  1.06%  github.com/json-iterator/go.(*Stream).writeByte (inline)
  331.01MB  1.01% 60.97%   755.56MB  2.30%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 458 | 162.8 | 377.7 | 14% | 500,000 | 4.3 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 169 | 376.6 | 683.2 | 12% | 391,824 | 51.2 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 350 | 151.4 | 196.6 | 10% | 598,072 | 20.7 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 434 | 105 | 242.7 | 8% | 63,106 | 24.8 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 952 | 38 | 208 | 7% | 91,133 | 16.7 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 495 | 62.2 | 180 | 6% | 245,529 | 16.2 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 4950 | 6.2 | 12 | 6% | 1 | 8.8 KB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 65 | 463 | 579.8 | 6% | 129,101 | 153.8 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 242 | 120.4 | 189.8 | 5% | 500,000 | 4.1 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1404 | 20.4 | 28 | 5% | 1,045 | 4.0 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2357 | 11.3 | 17 | 5% | 446 | 96.6 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 232 | 111.5 | 159.4 | 5% | 305,506 | 13.7 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 598 | 43.1 | 130.1 | 5% | 245,529 | 16.8 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 194 | 122.5 | 150.7 | 4% | 187,624 | 14.0 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 1795 | 12.1 | 18 | 4% | 7 | 104.1 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 859.7 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
| All CSS | 249.1 KB | 251.0 KB | +1% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| index.js | 138.5 KB | 139.5 KB |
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
| traces | 1672 | 1656 | 499 | 473 | 48.3 MB | 2696 | 250 |  |
| logs | 1532 | 1528 | 301 | 274 | 47.0 MB | 2250 | 250 |  |
| logs-6h | 1488 | 1488 | 321 | 314 | 45.8 MB | 2277 | 250 |  |
| metrics | 1000 | 1316 | 160 | 200 | 29.3 MB | 1139 | 168 | 🔴 slower |
| metrics-6h | 1000 | 1316 | 203 | 186 | 28.6 MB | 1121 | 168 | 🔴 slower |
| alerts | 1284 | 1136 | 319 | 336 | 29.8 MB | 1438 | 184 | 🟢 faster |
| trace-details | 1044 | 1052 | 387 | 381 | 58.6 MB | 3484 | 208 |  |
| dashboards | 852 | 988 | 209 | 267 | 17.8 MB | 930 | 120 |  |
| exceptions | 956 | 976 | 310 | 319 | 25.2 MB | 1726 | 165 |  |
| home | 1004 | 960 | 203 | 186 | 24.1 MB | 2922 | 115 |  |
| settings | 788 | 756 | 132 | 126 | 18.2 MB | 910 | 98 |  |
| service-details | 620 | 600 | 394 | 363 | 30.7 MB | 1677 | 233 |  |
| services | 568 | 576 | 235 | 248 | 18.3 MB | 951 | 85 |  |
| service-map | 572 | 564 | 230 | 226 | 17.4 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53080279074/after.traces.png) |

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
Compress/300_bytes-4       146924.5n ± 11%   369.4n ±  2%  -99.75% (p=0.002 n=6)
Compress/20000_bytes-4       185.11µ ± 10%   25.37µ ± 14%  -86.30% (p=0.002 n=6)
Compress/1000000_bytes-4      2.238m ± 38%   1.564m ± 22%  -30.13% (p=0.002 n=6)
geomean                       393.4µ         24.47µ        -93.78%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076780.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076781.0 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076922.0 ± 0%   602.5 ± 3%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        517.9       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              334.1µ ± 11%   343.9µ ±  1%        ~ (p=0.065 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             2.001µ ±  1%   1.945µ ±  2%   -2.82% (p=0.002 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           342.2µ ±  2%   346.9µ ±  1%        ~ (p=0.093 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      87.32µ ±  1%   32.21µ ± 20%  -63.11% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    909.4µ ± 20%   273.1µ ±  1%  -69.97% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    8.347m ±  1%   2.623m ±  1%  -68.57% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    86.86m ±  3%   28.90m ±  1%  -66.73% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     7.949m ±  1%   1.961m ±  1%  -75.33% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           706.8µ ±  6%   727.5µ ±  1%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          11.13m ±  2%   11.33m ±  1%   +1.78% (p=0.015 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         60.98m ±  2%   61.55m ±  2%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   89.24m ±  1%   89.49m ±  2%        ~ (p=0.394 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              83.96n ±  1%   81.69n ±  2%   -2.70% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         90.83n ±  1%   86.66n ±  3%   -4.59% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          129.3n ±  1%   128.5n ± 11%        ~ (p=0.132 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                716.0n ±  3%   709.9n ±  2%        ~ (p=0.310 n=6)
GetUniqueSeriesKey/1_label-4                                            76.09n ±  1%   78.33n ±  1%   +2.93% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           262.2n ±  1%   263.1n ±  0%        ~ (p=0.420 n=6)
GetUniqueSeriesKey/10_labels-4                                          740.0n ±  1%   738.5n ±  1%        ~ (p=0.162 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.866µ ±  1%   1.859µ ±  1%        ~ (p=0.894 n=6)
GetUniqueSeriesKey/50_labels-4                                          5.101µ ±  1%   5.069µ ±  1%   -0.62% (p=0.030 n=6)
BucketCache_ConcurrentOperations-4                                      241.1µ ±  4%   147.3µ ±  7%  -38.89% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.985µ ±  1%   2.907µ ±  2%   -2.63% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       65.98µ ±  1%   63.55µ ±  1%   -3.68% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      273.3µ ±  1%   265.2µ ±  2%   -2.98% (p=0.002 n=6)
geomean                                                                 51.34µ         39.68µ        -22.71%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.121 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%   -0.02% (p=0.017 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.6Ki ± 0%   287.7Ki ± 0%  -24.41% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.728Mi ± 1%   2.853Mi ± 1%  -23.47% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    40.48Mi ± 5%   32.45Mi ± 5%  -19.82% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.587Mi ± 1%   2.610Mi ± 1%  -27.25% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.671 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.513 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.89Mi ± 0%   69.89Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.4Ki ± 0%   210.1Ki ± 0%  -14.41% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.38Ki        37.86Ki        -6.23%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.618k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.15k ± 0%   53.17k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    674.5 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.801 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.818 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.258 n=6)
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
geomean                                                                   335.6         187.5       -44.13%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          2.549µ ± 37%
QueryStringToKeysSelectors/complex-4         7.138µ ± 17%
AddLogsCursorCondition-4                     763.5n ±  2%
StepIntervalForMetric/recommended_1h-4       45.28n ±  1%
StepIntervalForMetric/recommended_24h-4      54.37n ±  1%
StepIntervalForMetric/min_allowed_1h_30s-4   80.23n ±  0%
geomean                                      374.1n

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
PostgresFormatter/JSONExtractString-4     361.1n ± 1%
PostgresFormatter/JSONExtractMapValue-4   160.7n ± 1%
PostgresFormatter/EscapeLikePattern-4     1.403µ ± 2%
geomean                                   433.4n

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
SQLiteFormatter/JSONExtractString-4     128.8n ±  0%   126.9n ± 31%       ~ (p=0.383 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.618µ ±  4%   1.581µ ±  2%       ~ (p=0.132 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.566µ ± 42%   1.514µ ±  5%       ~ (p=0.240 n=6)
geomean                                 688.4n         672.1n        -2.36%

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
EvolutionCache_Get/hit-4               2.034µ ±  1%
EvolutionCache_Get/full_miss-4         5.637µ ±  4%
EvolutionCache_Get/expired_refetch-4   3.924µ ± 16%
EvolutionCache_Get/concurrent_hit-4    2.404µ ±  3%
geomean                                3.225µ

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
                                                       │   baseline    │               current               │
                                                       │    sec/op     │    sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                       24.43m ±  6%   23.96m ±  7%        ~ (p=0.310 n=6)
CachedData_Clone_10kbuckets-4                             2.260m ± 12%   1.895m ±  4%  -16.13% (p=0.002 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.084 ±  2%    4.925 ±  3%   -3.12% (p=0.026 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   109.0m ±  5%   109.9m ±  7%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.313 ±  3%    1.306 ±  2%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.308 ±  2%    5.171 ±  5%        ~ (p=0.093 n=6)
FormulaEvaluator_Memory_Reuse-4                           55.98m ±  3%   56.09m ±  1%        ~ (p=0.818 n=6)
FormulaEvaluator_LookupBuilding-4                         285.2m ±  8%   277.8m ± 12%        ~ (p=0.240 n=6)
FormulaEvaluator_EvaluationOnly-4                          6.571 ±  2%    6.200 ±  1%   -5.64% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      676.8µ ±  2%   201.2µ ±  5%  -70.28% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   31.924m ±  2%   9.659m ±  2%  -69.75% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             624.6µ ±  1%   600.5µ ±  1%   -3.86% (p=0.002 n=6)
geomean                                                   90.50m         71.78m        -20.68%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  6%   37.15Mi ± 4%        ~ (p=0.065 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.348 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%   -0.00% (p=0.041 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.310 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.736 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.390 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.6Ki ±  0%   198.1Ki ± 0%  -26.25% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.636Mi ± 10%   9.940Mi ± 3%  -21.34% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             418.8Ki ±  0%   418.0Ki ± 0%   -0.20% (p=0.015 n=6)
geomean                                                   37.16Mi         35.42Mi        -4.69%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%        ~ (p=0.134 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.253 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.816 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.563 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.554 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   437.0k ± 0%        ~ (p=0.448 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.911 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.413 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.258k ± 0%   1.169k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.332k ± 0%   -2.94% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   158.08m ± 4%   44.43m ± 1%  -71.89% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.00Mi ± 0%   54.46Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


