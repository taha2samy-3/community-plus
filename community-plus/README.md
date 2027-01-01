<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`afd61bd40`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53063957927).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 60.0 ms | 48.7 ms | -19% |
| Server memory per request, typical | 2.8 MB | 969.0 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 858.5 KB | 859.6 KB | +0% |
| Page load, typical page | 813 ms | 832 ms | +2% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 87.4 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 88.3 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.3 MB per request (-20%)
- 🟢 faster: `fields: log field names` 37.6 → 14.5 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 194.4 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 115.4 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 59.2 → 17.3 ms (-71%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 581.0 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 139.2 KB per request (-88%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 123.4 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 98.2 → 76.6 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 943.0 KB per request (-53%)
- 🟢 less memory: `logs: count over time, cached` 1.4 MB → 325.7 KB per request (-78%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-38%)
- 🟢 faster: `logs: rare text search` 45.5 → 33.7 ms (-26%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.1 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-34%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 362.1 KB per request (-74%)
- 🟢 faster: `metrics: average CPU by pod` 117 → 98.7 ms (-15%)
- and 25 more

### ⚠️ Worth a look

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
| dashboards: panel with 4 queries | 591 | 547 | -7% | 716 | 674 | 5.4 MB | 4.3 MB | 0 |  |
| traces: flame graph, 5000 spans | 497 | 477 | -4% | 635 | 534 | 39.8 MB | 39.9 MB | 0 |  |
| traces: open 5000-span trace | 664 | 458 | -31% | 769 | 519 | 118.7 MB | 105.3 MB | 0 | 🟢 faster |
| metrics: request rate by route | 301 | 298 | -1% | 349 | 354 | 1.8 MB | 816.3 KB | 0 |  |
| logs: newest 1000 | 214 | 206 | -4% | 268 | 252 | 16.9 MB | 16.1 MB | 0 |  |
| logs: text search | 212 | 198 | -7% | 302 | 246 | 2.9 MB | 1.9 MB | 0 |  |
| logs: count every 5 seconds | 180 | 160 | -11% | 229 | 221 | 9.0 MB | 7.9 MB | 0 |  |
| traces: newest 100 spans | 177 | 155 | -12% | 232 | 209 | 4.7 MB | 3.7 MB | 0 | 🟢 faster |
| logs: newest 100 | 154 | 151 | -2% | 180 | 195 | 2.7 MB | 1.7 MB | 0 |  |
| traces: attribute filter | 193 | 153 | -21% | 237 | 189 | 6.3 MB | 5.5 MB | 0 | 🟢 faster |
| logs: count over time by service | 137 | 128 | -7% | 192 | 182 | 2.0 MB | 943.0 KB | 0 |  |
| services: list | 145 | 128 | -12% | 180 | 158 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| logs: top 100 users | 114 | 106 | -7% | 154 | 149 | 1.4 MB | 362.1 KB | 0 |  |
| traces: failed spans | 149 | 125 | -17% | 174 | 148 | 5.8 MB | 5.0 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 117 | 98.7 | -15% | 143 | 121 | 12.1 MB | 10.8 MB | 0 | 🟢 faster |
| traces: open small trace | 81.7 | 81.6 | -0% | 110 | 118 | 1.3 MB | 304.2 KB | 0 |  |
| logs: attribute filter | 98.2 | 76.6 | -22% | 121 | 101 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| services: top operations | 97.7 | 76.2 | -22% | 121 | 97.0 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 80.1 | 69.9 | -13% | 105 | 90.2 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 63.9 | 55.7 | -13% | 84.7 | 71.4 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 45.5 | 33.7 | -26% | 69.0 | 46.7 | 1.4 MB | 368.1 KB | 0 | 🟢 faster |
| services: dependency graph | 22.7 | 21.4 | -6% | 31.8 | 30.6 | 1.2 MB | 142.0 KB | 0 |  |
| fields: trace field names | 59.2 | 17.3 | -71% | 80.2 | 26.5 | 1.7 MB | 581.0 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 19.3 | 17.7 | -8% | 28.4 | 25.6 | 1.4 MB | 338.6 KB | 0 |  |
| fields: trace values of service.name | 16.2 | 15.1 | -7% | 23.6 | 22.7 | 1.2 MB | 139.2 KB | 0 |  |
| fields: log field names | 37.6 | 14.5 | -61% | 52.6 | 21.1 | 1.3 MB | 194.4 KB | 0 | 🟢 faster |
| fields: values of service.name | 13.9 | 12.8 | -8% | 21.3 | 19.8 | 1.1 MB | 123.4 KB | 0 |  |
| fields: metric field names | 12.6 | 11.3 | -11% | 20.6 | 17.3 | 1.1 MB | 115.4 KB | 0 |  |
| metrics: list names | 9.4 | 8.2 | -12% | 16.2 | 13.7 | 1.1 MB | 102.8 KB | 0 |  |
| logs: count over time, cached | 4.2 | 2.7 | -37% | 9.6 | 8.8 | 1.4 MB | 325.7 KB | 0 |  |
| dashboards: list | 3.3 | 2.7 | -18% | 8.8 | 8.3 | 1.1 MB | 88.3 KB | 0 |  |
| alerts: list rules | 2.9 | 2.0 | -30% | 8.5 | 8.0 | 1.1 MB | 87.4 KB | 0 |  |
| saved views: list | 2.6 | 1.8 | -32% | 8.0 | 7.9 | 1.1 MB | 79.7 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 127 ms | 123 ms | -3% |  |
| Peak memory | 424.1 MB | 452.4 MB | +7% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (31,924/s) |  |  |
| Stored metrics |  | 408,000 (168,751/s) |  |  |
| Stored traces |  | 205,529 (37,033/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: d725cb3327d9ddebf4e84c1774e45bcfe6c94137
Type: cpu
Time: 2027-01-01 01:00:40 UTC
Duration: 297s, Total samples = 191.40s (64.44%)
Showing nodes accounting for 61.90s, 32.34% of 191.40s total
Dropped 3161 nodes (cum <= 0.96s)
Showing top 25 nodes out of 515
      flat  flat%   sum%        cum   cum%
    12.48s  6.52%  6.52%     12.48s  6.52%  internal/runtime/syscall/linux.Syscall6
     5.81s  3.04%  9.56%      8.55s  4.47%  runtime.tryDeferToSpanScan
        5s  2.61% 12.17%         5s  2.61%  runtime.memmove
     3.22s  1.68% 13.85%      6.64s  3.47%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.75s  1.44% 15.29%      9.54s  4.98%  text/tabwriter.(*Writer).Write
     2.58s  1.35% 16.64%      3.25s  1.70%  runtime.step
     2.50s  1.31% 17.94%      2.50s  1.31%  runtime.futex
     2.16s  1.13% 19.07%      2.16s  1.13%  runtime.procyieldAsm
     2.11s  1.10% 20.17%      2.16s  1.13%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.03s  1.06% 21.23%      2.03s  1.06%  runtime.memclrNoHeapPointers
     1.92s  1.00% 22.24%      6.21s  3.24%  runtime.pcvalue
     1.85s  0.97% 23.20%      7.50s  3.92%  runtime.scanObject
     1.84s  0.96% 24.16%      1.84s  0.96%  internal/runtime/maps.memHashAES
     1.84s  0.96% 25.13%      2.11s  1.10%  runtime.typePointers.next
     1.82s  0.95% 26.08%     17.59s  9.19%  runtime.mallocgc
     1.50s  0.78% 26.86%      2.51s  1.31%  runtime.mallocgcSmallScanNoHeaderSC2
     1.32s  0.69% 27.55%      2.12s  1.11%  internal/runtime/maps.(*Iter).Next
     1.28s  0.67% 28.22%      1.39s  0.73%  runtime.heapArenaOf (inline)
     1.23s  0.64% 28.86%     25.50s 13.32%  modernc.org/sqlite/lib._yy_reduce
     1.20s  0.63% 29.49%      2.42s  1.26%  runtime.mallocgcSmallScanNoHeaderSC5
     1.17s  0.61% 30.10%      1.20s  0.63%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.15s   0.6% 30.70%      2.13s  1.11%  regexp.(*Regexp).tryBacktrack
     1.12s  0.59% 31.29%      1.14s   0.6%  github.com/klauspost/compress/flate.hashLen (inline)
     1.01s  0.53% 31.81%      1.01s  0.53%  encoding/json/internal/jsonwire.ConsumeWhitespace
     1.01s  0.53% 32.34%      1.94s  1.01%  runtime.mallocgcTinySC2
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: d725cb3327d9ddebf4e84c1774e45bcfe6c94137
Type: alloc_space
Time: 2027-01-01 01:02:32 UTC
Showing nodes accounting for 25272.51MB, 62.43% of 40483.50MB total
Dropped 1866 nodes (cum <= 202.42MB)
Showing top 25 nodes out of 294
      flat  flat%   sum%        cum   cum%
 2084.08MB  5.15%  5.15%  3566.17MB  8.81%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2023.87MB  5.00% 10.15%  2023.87MB  5.00%  reflect.growslice
 1891.64MB  4.67% 14.82%  1891.64MB  4.67%  bytes.Clone (inline)
 1792.15MB  4.43% 19.25%  3033.52MB  7.49%  encoding/json/jsontext.(*encoderState).reformatObject
 1614.77MB  3.99% 23.24%  1614.77MB  3.99%  reflect.unsafe_New
 1416.35MB  3.50% 26.73% 11403.20MB 28.17%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1372.83MB  3.39% 30.13%  1561.33MB  3.86%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1263.58MB  3.12% 33.25%  1671.10MB  4.13%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1232.25MB  3.04% 36.29%  1232.25MB  3.04%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1051.36MB  2.60% 38.89%  3034.02MB  7.49%  encoding/json/jsontext.(*encoderState).reformatValue
  865.70MB  2.14% 41.03%   940.21MB  2.32%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  824.51MB  2.04% 43.06%   827.09MB  2.04%  regexp.(*Regexp).replaceAll
  820.40MB  2.03% 45.09%   820.40MB  2.03%  github.com/json-iterator/go.(*Stream).Write
  796.41MB  1.97% 47.06%   796.41MB  1.97%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  754.50MB  1.86% 48.92%   825.54MB  2.04%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  753.21MB  1.86% 50.78%   753.21MB  1.86%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  747.56MB  1.85% 52.63%  1705.89MB  4.21%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  615.28MB  1.52% 54.15%  1921.43MB  4.75%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  563.51MB  1.39% 55.54%   585.18MB  1.45%  runtime/pprof.printStackRecord
  549.02MB  1.36% 56.89%   832.52MB  2.06%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  496.62MB  1.23% 58.12%  1154.74MB  2.85%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  469.66MB  1.16% 59.28%   469.66MB  1.16%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  437.06MB  1.08% 60.36%   437.06MB  1.08%  strings.(*Builder).WriteString (inline)
  420.77MB  1.04% 61.40%   420.77MB  1.04%  github.com/klauspost/compress/flate.newFastEnc
  415.44MB  1.03% 62.43%   415.44MB  1.03%  github.com/json-iterator/go.(*Stream).WriteString
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 572 | 125.1 | 280.8 | 13% | 500,000 | 8.6 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 206 | 306.5 | 553.5 | 12% | 398,464 | 66.6 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 425 | 122.9 | 162 | 10% | 624,144 | 29.4 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 517 | 86.9 | 165 | 8% | 70,025 | 21.9 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 583 | 60.2 | 171.6 | 6% | 305,529 | 8.0 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1219 | 28.7 | 159 | 6% | 92,050 | 20.9 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 86 | 378.8 | 445 | 6% | 115,084 | 154.1 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1605 | 18 | 26 | 5% | 1,045 | 4.0 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 714 | 40.1 | 112.4 | 5% | 305,529 | 4.3 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 312 | 91.2 | 136.4 | 5% | 500,000 | 4.0 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 6060 | 4.5 | 9 | 5% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 234 | 113.9 | 158.4 | 5% | 412,389 | 33.1 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2987 | 8.4 | 12 | 5% | 446 | 96.7 KB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 4068 | 5.5 | 9 | 4% | 6,800 | 46.4 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 239 | 93.6 | 120 | 4% | 197,471 | 26.6 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 859.6 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
| All CSS | 249.1 KB | 250.8 KB | +1% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| index.js | 138.5 KB | 139.4 KB |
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
| traces | 1360 | 1360 | 298 | 282 | 47.6 MB | 2690 | 250 |  |
| logs | 1236 | 1260 | 166 | 163 | 48.7 MB | 2315 | 250 |  |
| logs-6h | 1268 | 1240 | 175 | 167 | 47.5 MB | 2240 | 250 |  |
| metrics-6h | 800 | 1116 | 113 | 113 | 27.6 MB | 1122 | 168 | 🔴 slower |
| metrics | 836 | 1088 | 104 | 116 | 28.5 MB | 1134 | 168 | 🔴 slower |
| alerts | 1012 | 948 | 154 | 195 | 31.9 MB | 1442 | 184 |  |
| trace-details | 936 | 872 | 274 | 255 | 49.7 MB | 2928 | 207 |  |
| dashboards | 700 | 840 | 143 | 144 | 27.6 MB | 1024 | 120 |  |
| exceptions | 940 | 800 | 292 | 240 | 24.8 MB | 1730 | 165 |  |
| home | 800 | 776 | 108 | 103 | 24.0 MB | 2943 | 115 |  |
| settings | 652 | 636 | 76 | 78 | 18.3 MB | 911 | 98 |  |
| service-details | 512 | 488 | 300 | 226 | 35.2 MB | 1681 | 233 |  |
| service-map | 468 | 472 | 160 | 151 | 17.4 MB | 713 | 73 |  |
| services | 500 | 468 | 173 | 162 | 18.1 MB | 951 | 85 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53063957927/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 9V45 96-Core Processor                
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       126536.0n ± 24%   343.9n ± 21%  -99.73% (p=0.002 n=6)
Compress/20000_bytes-4       131.73µ ±  7%   18.96µ ±  1%  -85.61% (p=0.002 n=6)
Compress/1000000_bytes-4      1.675m ±  2%   1.172m ±  1%  -30.04% (p=0.002 n=6)
geomean                       303.4µ         19.70µ        -93.51%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076777.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076778.0 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076878.0 ± 0%   573.0 ± 1%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        509.3       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              237.8µ ±  9%   246.8µ ±  0%        ~ (p=0.065 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.508µ ±  3%   1.643µ ± 18%   +8.96% (p=0.002 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           254.0µ ± 17%   249.8µ ±  1%        ~ (p=1.000 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      63.66µ ± 16%   23.75µ ±  2%  -62.69% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    601.7µ ±  3%   218.2µ ± 20%  -63.73% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    5.955m ± 43%   2.075m ±  5%  -65.16% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    62.40m ±  1%   23.24m ±  3%  -62.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     5.663m ±  5%   1.529m ±  1%  -73.00% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           488.5µ ± 13%   524.5µ ±  3%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          7.839m ±  4%   8.514m ± 11%   +8.62% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         43.87m ± 20%   46.85m ±  3%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   65.27m ±  6%   69.04m ±  2%   +5.77% (p=0.009 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              64.16n ±  2%   68.84n ±  4%   +7.29% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         63.13n ±  6%   67.73n ± 15%   +7.28% (p=0.004 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          102.2n ±  3%   109.4n ±  1%   +7.05% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                547.0n ±  1%   578.1n ±  2%   +5.69% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            57.70n ±  1%   60.50n ±  1%   +4.86% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           202.3n ±  3%   217.1n ±  3%   +7.32% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          547.0n ±  5%   581.7n ±  2%   +6.35% (p=0.009 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.411µ ± 10%   1.453µ ±  2%        ~ (p=0.394 n=6)
GetUniqueSeriesKey/50_labels-4                                          3.850µ ±  3%   3.819µ ±  1%        ~ (p=0.310 n=6)
BucketCache_ConcurrentOperations-4                                      177.6µ ±  6%   111.9µ ±  5%  -37.00% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.517µ ±  4%   2.697µ ±  3%   +7.17% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       44.45µ ±  2%   48.76µ ±  2%   +9.71% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      187.7µ ±  3%   196.5µ ± 15%   +4.71% (p=0.002 n=6)
geomean                                                                 37.57µ         31.06µ        -17.33%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.561 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.734 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.6Ki ± 0%  -24.50% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.726Mi ± 1%   2.847Mi ± 0%  -23.58% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.28Mi ± 4%   33.86Mi ± 1%  -17.99% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.595Mi ± 1%   2.618Mi ± 1%  -27.18% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.699 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.94Mi ± 0%   69.90Mi ± 0%   -0.06% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.9Ki ± 0%   210.1Ki ± 0%  -14.57% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.42Ki        37.93Ki        -6.16%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.582 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.310 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.366k ± 0%   1.379k ± 0%  -59.05% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.13%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          2.477µ ± 5%
QueryStringToKeysSelectors/complex-4         6.700µ ± 1%
AddLogsCursorCondition-4                     617.5n ± 3%
StepIntervalForMetric/recommended_1h-4       35.55n ± 1%
StepIntervalForMetric/recommended_24h-4      43.52n ± 6%
StepIntervalForMetric/min_allowed_1h_30s-4   63.12n ± 0%
geomean                                      316.3n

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
PostgresFormatter/JSONExtractString-4     273.1n ± 2%
PostgresFormatter/JSONExtractMapValue-4   130.3n ± 2%
PostgresFormatter/EscapeLikePattern-4     1.146µ ± 3%
geomean                                   344.2n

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
SQLiteFormatter/JSONExtractString-4     90.34n ±  3%   95.11n ± 42%  +5.28% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.194µ ± 21%   1.221µ ±  3%       ~ (p=0.310 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.148µ ± 27%   1.158µ ±  6%       ~ (p=0.589 n=6)
geomean                                 498.3n         512.3n        +2.80%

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
EvolutionCache_Get/hit-4               1.667µ ± 13%
EvolutionCache_Get/full_miss-4         4.464µ ±  6%
EvolutionCache_Get/expired_refetch-4   3.106µ ±  3%
EvolutionCache_Get/concurrent_hit-4    1.821µ ± 22%
geomean                                2.547µ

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
CachedData_JSONMarshal_10kbuckets-4                       17.25m ±  6%   17.33m ± 12%        ~ (p=0.589 n=6)
CachedData_Clone_10kbuckets-4                             1.876m ± 20%   1.664m ±  8%        ~ (p=0.065 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   4.081 ±  5%    3.998 ±  2%   -2.04% (p=0.015 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   83.41m ±  3%   88.32m ± 11%        ~ (p=0.180 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.068 ±  6%    1.089 ±  3%        ~ (p=0.132 n=6)
FormulaEvaluator_10k_Series_Complex-4                      4.183 ±  4%    4.086 ± 10%        ~ (p=0.394 n=6)
FormulaEvaluator_Memory_Reuse-4                           43.89m ±  4%   42.28m ± 11%        ~ (p=0.065 n=6)
FormulaEvaluator_LookupBuilding-4                         203.3m ± 13%   198.6m ±  2%        ~ (p=0.310 n=6)
FormulaEvaluator_EvaluationOnly-4                          5.340 ± 20%    4.788 ±  3%  -10.32% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      510.0µ ±  6%   144.6µ ±  7%  -71.64% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   24.356m ±  4%   7.121m ±  6%  -70.76% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             479.0µ ± 18%   443.9µ ±  3%   -7.34% (p=0.002 n=6)
geomean                                                   70.05m         55.38m        -20.94%

                                                       │   baseline   │               current               │
                                                       │     B/op     │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ± 9%   38.28Mi ± 4%        ~ (p=0.394 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ± 0%   5.877Mi ± 0%        ~ (p=0.193 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ± 0%   674.3Mi ± 0%        ~ (p=0.093 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ± 0%   67.35Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ± 0%   336.8Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ± 0%   834.5Mi ± 0%        ~ (p=0.065 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ± 0%   19.61Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ± 0%   190.5Mi ± 0%        ~ (p=0.251 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ± 0%   476.8Mi ± 0%        ~ (p=0.327 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.5Ki ± 0%   198.2Ki ± 0%  -26.19% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.97Mi ± 8%   10.11Mi ± 5%  -22.03% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.2Ki ± 0%   417.4Ki ± 0%        ~ (p=0.132 n=6)
geomean                                                  37.24Mi        35.55Mi        -4.51%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.565 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%   -0.00% (p=0.022 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.487 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.556 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.788 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   436.9k ± 0%        ~ (p=0.924 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.080 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.054 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.260k ± 0%   1.171k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.332k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   129.66m ± 5%   35.46m ± 1%  -72.65% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


