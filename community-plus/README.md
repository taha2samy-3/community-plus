<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`695cbc629`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53055954704).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 73.6 ms | 61.3 ms | -17% |
| Server memory per request, typical | 2.8 MB | 971.6 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 858.5 KB | 859.5 KB | +0% |
| Page load, typical page | 724 ms | 756 ms | +4% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.1 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.1 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.2 MB per request (-22%)
- 🟢 faster: `fields: log field names` 44.9 → 17.3 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 199.1 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 114.8 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 68.6 → 19.8 ms (-71%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 583.5 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.1 MB → 137.6 KB per request (-88%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 123.3 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 113 → 88.1 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 faster: `logs: count every 5 seconds` 218 → 191 ms (-12%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 929.5 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 338.8 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 55.6 → 40.6 ms (-27%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.7 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-33%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 357.3 KB per request (-75%)
- and 30 more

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
| traces: flame graph, 5000 spans | 640 | 652 | +2% | 958 | 952 | 40.8 MB | 39.4 MB | 0 |  |
| traces: open 5000-span trace | 946 | 710 | -25% | 1074 | 868 | 117.9 MB | 105.1 MB | 0 | 🟢 faster |
| dashboards: panel with 4 queries | 733 | 713 | -3% | 923 | 834 | 5.4 MB | 4.2 MB | 0 |  |
| metrics: request rate by route | 353 | 351 | -1% | 448 | 407 | 1.8 MB | 783.1 KB | 0 |  |
| logs: text search | 238 | 225 | -5% | 307 | 296 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 218 | 220 | +1% | 279 | 274 | 16.9 MB | 16.2 MB | 0 |  |
| logs: count every 5 seconds | 218 | 191 | -12% | 261 | 250 | 9.1 MB | 8.1 MB | 0 | 🟢 faster |
| traces: attribute filter | 248 | 202 | -19% | 303 | 250 | 6.3 MB | 5.5 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 195 | 166 | -15% | 242 | 224 | 4.7 MB | 3.7 MB | 0 | 🟢 faster |
| services: list | 203 | 179 | -12% | 247 | 223 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| logs: count over time by service | 162 | 151 | -7% | 224 | 213 | 2.0 MB | 929.5 KB | 0 |  |
| logs: newest 100 | 156 | 154 | -1% | 196 | 196 | 2.7 MB | 1.7 MB | 0 |  |
| logs: top 100 users | 136 | 125 | -8% | 191 | 187 | 1.4 MB | 357.3 KB | 0 |  |
| traces: failed spans | 178 | 143 | -20% | 206 | 177 | 5.9 MB | 4.9 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 139 | 114 | -18% | 174 | 143 | 12.1 MB | 10.6 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 118 | 105 | -11% | 148 | 136 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| services: top operations | 125 | 101 | -19% | 154 | 128 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 101 | 98.2 | -3% | 134 | 126 | 1.3 MB | 298.7 KB | 0 |  |
| logs: attribute filter | 113 | 88.1 | -22% | 141 | 115 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: count over time by service | 90.1 | 76.8 | -15% | 113 | 108 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 55.6 | 40.6 | -27% | 71.4 | 57.4 | 1.4 MB | 368.7 KB | 0 | 🟢 faster |
| services: dependency graph | 26.4 | 25.4 | -4% | 36.1 | 35.1 | 1.2 MB | 146.5 KB | 0 |  |
| fields: trace field names | 68.6 | 19.8 | -71% | 96.5 | 29.6 | 1.7 MB | 583.5 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 22.1 | 19.7 | -11% | 32.1 | 28.3 | 1.4 MB | 337.1 KB | 0 | 🟢 faster |
| fields: log field names | 44.9 | 17.3 | -61% | 58.9 | 24.9 | 1.3 MB | 199.1 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 16.8 | 15.8 | -6% | 24.3 | 22.4 | 1.1 MB | 137.6 KB | 0 |  |
| fields: values of service.name | 17.0 | 15.2 | -10% | 25.0 | 21.3 | 1.2 MB | 123.3 KB | 0 |  |
| fields: metric field names | 15.0 | 13.3 | -12% | 22.6 | 20.0 | 1.1 MB | 114.8 KB | 0 |  |
| metrics: list names | 9.4 | 8.4 | -11% | 15.8 | 13.6 | 1.1 MB | 100.6 KB | 0 |  |
| dashboards: list | 4.8 | 4.6 | -4% | 12.2 | 11.8 | 1.1 MB | 89.1 KB | 0 |  |
| alerts: list rules | 4.3 | 3.9 | -9% | 11.9 | 11.4 | 1.1 MB | 88.1 KB | 0 |  |
| saved views: list | 4.1 | 3.7 | -9% | 11.8 | 11.0 | 1.1 MB | 80.4 KB | 0 |  |
| logs: count over time, cached | 5.2 | 3.4 | -34% | 12.0 | 10.6 | 1.5 MB | 338.8 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 237 ms | 635 ms | +168% |  |
| Peak memory | 403.1 MB | 363.3 MB | -10% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (24,418/s) |  |  |
| Stored metrics |  | 408,000 (151,162/s) |  |  |
| Stored traces |  | 220,529 (21,888/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: ffcae538bb6d7cd3289ccd53472568fe5cd84c3a
Type: cpu
Time: 2026-12-31 23:49:18 UTC
Duration: 297s, Total samples = 182.13s (61.32%)
Showing nodes accounting for 55.82s, 30.65% of 182.13s total
Dropped 3170 nodes (cum <= 0.91s)
Showing top 25 nodes out of 502
      flat  flat%   sum%        cum   cum%
     8.48s  4.66%  4.66%      8.48s  4.66%  internal/runtime/syscall/linux.Syscall6
     5.63s  3.09%  7.75%      5.63s  3.09%  runtime.memmove
     5.32s  2.92% 10.67%      7.40s  4.06%  runtime.tryDeferToSpanScan
     2.96s  1.63% 12.29%      7.75s  4.26%  runtime.scanObject
     2.86s  1.57% 13.86%      3.63s  1.99%  runtime.step
     2.52s  1.38% 15.25%      5.33s  2.93%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.18s  1.20% 16.44%      7.11s  3.90%  text/tabwriter.(*Writer).Write
     2.07s  1.14% 17.58%      2.07s  1.14%  runtime.memclrNoHeapPointers
     1.90s  1.04% 18.62%      1.90s  1.04%  runtime.futex
     1.74s  0.96% 19.58%      3.29s  1.81%  runtime.mallocgcSmallScanNoHeaderSC2
     1.74s  0.96% 20.53%      6.56s  3.60%  runtime.pcvalue
     1.73s  0.95% 21.48%      1.73s  0.95%  internal/runtime/maps.memHashAES
     1.72s  0.94% 22.43%      2.26s  1.24%  internal/sync.(*Mutex).Unlock (inline)
     1.65s  0.91% 23.33%      1.84s  1.01%  runtime.typePointers.next
     1.59s  0.87% 24.21%      1.64s   0.9%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.45s   0.8% 25.00%      2.02s  1.11%  internal/runtime/maps.(*Iter).Next
     1.37s  0.75% 25.76%      1.38s  0.76%  encoding/json/internal/jsonwire.ConsumeSimpleString (inline)
     1.34s  0.74% 26.49%      1.99s  1.09%  runtime.gcmarknewobject
     1.27s   0.7% 27.19%      2.39s  1.31%  runtime.mallocgcTinySC2
     1.20s  0.66% 27.85%     17.89s  9.82%  runtime.mallocgc
     1.13s  0.62% 28.47%      1.13s  0.62%  runtime.procyieldAsm
     1.07s  0.59% 29.06%      2.23s  1.22%  regexp.(*Regexp).tryBacktrack
     1.05s  0.58% 29.63%     22.39s 12.29%  modernc.org/sqlite/lib._yy_reduce
     0.94s  0.52% 30.15%      0.98s  0.54%  runtime.findfunc
     0.91s   0.5% 30.65%      4.26s  2.34%  encoding/json/jsontext.(*encoderState).reformatObject
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: ffcae538bb6d7cd3289ccd53472568fe5cd84c3a
Type: alloc_space
Time: 2026-12-31 23:51:10 UTC
Showing nodes accounting for 20059.68MB, 63.02% of 31833.18MB total
Dropped 1772 nodes (cum <= 159.17MB)
Showing top 25 nodes out of 295
      flat  flat%   sum%        cum   cum%
 1754.98MB  5.51%  5.51%  2947.52MB  9.26%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 1604.87MB  5.04% 10.55%  1604.87MB  5.04%  bytes.Clone (inline)
 1510.69MB  4.75% 15.30%  2589.38MB  8.13%  encoding/json/jsontext.(*encoderState).reformatObject
 1490.23MB  4.68% 19.98%  1490.23MB  4.68%  reflect.growslice
 1324.72MB  4.16% 24.14%  1324.72MB  4.16%  reflect.unsafe_New
 1115.38MB  3.50% 27.65%  9043.23MB 28.41%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1047.56MB  3.29% 30.94%  1370.58MB  4.31%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
  956.92MB  3.01% 33.94%   956.92MB  3.01%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
  941.23MB  2.96% 36.90%  1058.73MB  3.33%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
  929.15MB  2.92% 39.82%  2589.38MB  8.13%  encoding/json/jsontext.(*encoderState).reformatValue
  682.51MB  2.14% 41.96%   685.56MB  2.15%  regexp.(*Regexp).replaceAll
  654.50MB  2.06% 44.02%  1509.28MB  4.74%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  602.92MB  1.89% 45.91%   635.92MB  2.00%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  597.64MB  1.88% 47.79%   652.14MB  2.05%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  588.36MB  1.85% 49.64%   588.36MB  1.85%  github.com/json-iterator/go.(*Stream).Write
  561.19MB  1.76% 51.40%  1730.84MB  5.44%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  551.65MB  1.73% 53.13%   551.65MB  1.73%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  507.81MB  1.60% 54.73%   507.81MB  1.60%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  492.51MB  1.55% 56.28%   514.67MB  1.62%  runtime/pprof.printStackRecord
  389.51MB  1.22% 57.50%   604.02MB  1.90%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  368.59MB  1.16% 58.66%   788.67MB  2.48%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  367.04MB  1.15% 59.81%   367.04MB  1.15%  strings.(*Builder).WriteString (inline)
  350.95MB  1.10% 60.91%   350.95MB  1.10%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  337.76MB  1.06% 61.98%   337.76MB  1.06%  github.com/klauspost/compress/flate.newFastEnc
  331.01MB  1.04% 63.02%   681.95MB  2.14%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 480 | 158.9 | 390 | 13% | 500,000 | 12.1 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 177 | 370.1 | 655.6 | 11% | 391,824 | 52.4 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 407 | 127.4 | 167.7 | 9% | 582,421 | 12.9 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 421 | 120.3 | 348 | 9% | 77,712 | 65.2 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 402 | 103.7 | 308.9 | 7% | 466,058 | 12.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 965 | 38 | 190.8 | 6% | 95,001 | 12.2 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 522 | 62.3 | 200.2 | 6% | 466,058 | 12.7 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 62 | 514.5 | 725.5 | 6% | 218,607 | 193.8 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1363 | 22.4 | 29 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 284 | 100.2 | 149.8 | 5% | 500,000 | 4.0 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 4842 | 5.6 | 12 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2571 | 10.4 | 14 | 5% | 446 | 93.2 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 217 | 120.2 | 157.6 | 5% | 549,703 | 29.4 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 183 | 121.9 | 162.8 | 4% | 234,351 | 34.8 MB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 208 | 105.6 | 138.6 | 4% | 466,250 | 4.1 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 859.5 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +0% |
| All CSS | 249.1 KB | 249.9 KB | +0% |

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
| traces | 1144 | 1260 | 166 | 216 | 45.7 MB | 2673 | 250 |  |
| logs-6h | 1096 | 1064 | 74 | 87 | 37.6 MB | 2379 | 250 |  |
| logs | 1124 | 1048 | 99 | 78 | 37.6 MB | 2355 | 250 |  |
| metrics | 752 | 1016 | 51 | 80 | 27.1 MB | 1124 | 168 | 🔴 slower |
| metrics-6h | 768 | 1004 | 86 | 86 | 28.8 MB | 1134 | 168 | 🔴 slower |
| alerts | 968 | 904 | 124 | 117 | 32.1 MB | 1442 | 184 |  |
| dashboards | 664 | 800 | 133 | 109 | 27.5 MB | 1024 | 120 | 🔴 slower |
| home | 752 | 764 | 71 | 105 | 23.7 MB | 2913 | 115 |  |
| trace-details | 764 | 760 | 157 | 187 | 49.7 MB | 2928 | 207 |  |
| exceptions | 744 | 744 | 94 | 89 | 30.7 MB | 1684 | 165 |  |
| settings | 612 | 604 | 57 | 56 | 18.2 MB | 898 | 98 |  |
| service-details | 440 | 432 | 159 | 194 | 36.1 MB | 1689 | 233 |  |
| services | 432 | 412 | 116 | 126 | 18.2 MB | 951 | 85 |  |
| service-map | 416 | 412 | 102 | 116 | 17.4 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53055954704/after.traces.png) |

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
Compress/300_bytes-4       123379.5n ±  9%   369.0n ±  1%  -99.70% (p=0.002 n=6)
Compress/20000_bytes-4       183.52µ ± 32%   28.17µ ± 19%  -84.65% (p=0.002 n=6)
Compress/1000000_bytes-4      2.226m ± 33%   1.473m ±  5%  -33.86% (p=0.002 n=6)
geomean                       369.4µ         24.83µ        -93.28%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076776.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076782.0 ± 0%   497.5 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076912.5 ± 0%   594.0 ± 3%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        515.7       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              333.0µ ±  0%   343.7µ ±  1%   +3.20% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.897µ ±  3%   1.883µ ±  1%        ~ (p=0.167 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           336.9µ ±  1%   346.8µ ± 11%   +2.95% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      85.11µ ±  1%   30.02µ ± 20%  -64.73% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    847.4µ ± 12%   268.3µ ±  2%  -68.34% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    8.116m ±  1%   2.581m ±  1%  -68.20% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    85.13m ±  2%   28.65m ±  3%  -66.35% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     7.720m ±  1%   1.928m ±  3%  -75.02% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           700.1µ ±  1%   733.4µ ±  1%   +4.76% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          11.06m ±  2%   11.23m ±  1%        ~ (p=0.093 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         60.17m ±  3%   60.51m ±  1%        ~ (p=0.180 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   87.04m ±  1%   87.52m ±  2%        ~ (p=0.132 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              80.36n ±  2%   83.26n ±  2%   +3.61% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         85.51n ±  3%   89.81n ±  4%   +5.03% (p=0.004 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          124.5n ±  1%   130.1n ±  1%   +4.58% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                688.0n ±  2%   726.4n ± 13%   +5.58% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            74.88n ±  1%   78.17n ±  1%   +4.40% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           261.4n ±  2%   262.5n ±  1%        ~ (p=0.169 n=6)
GetUniqueSeriesKey/10_labels-4                                          771.9n ±  3%   752.5n ±  1%   -2.51% (p=0.015 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.933µ ±  7%   1.865µ ±  2%        ~ (p=0.329 n=6)
GetUniqueSeriesKey/50_labels-4                                          5.286µ ±  4%   5.023µ ±  3%   -4.97% (p=0.004 n=6)
BucketCache_ConcurrentOperations-4                                      242.2µ ± 16%   147.9µ ±  5%  -38.92% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.907µ ±  3%   2.786µ ±  2%   -4.15% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       64.34µ ±  3%   63.92µ ±  2%        ~ (p=0.485 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      260.8µ ±  3%   264.9µ ±  3%        ~ (p=0.240 n=6)
geomean                                                                 50.36µ         39.46µ        -21.64%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.310 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.548 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ± 0%   287.7Ki ± 0%  -24.43% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.730Mi ± 0%   2.846Mi ± 0%  -23.69% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    40.48Mi ± 5%   33.79Mi ± 5%  -16.53% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.594Mi ± 1%   2.611Mi ± 1%  -27.37% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.781 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.180 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.937 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.89Mi ± 0%   69.88Mi ± 0%        ~ (p=0.699 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.3Ki ± 1%   210.1Ki ± 0%  -14.35% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.38Ki        37.92Ki        -6.10%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.15k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60595.0 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.052 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.723 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=1.000 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.366k ± 0%   1.379k ± 0%  -59.04% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          2.466µ ± 1%
QueryStringToKeysSelectors/complex-4         6.581µ ± 2%
AddLogsCursorCondition-4                     725.8n ± 2%
StepIntervalForMetric/recommended_1h-4       45.25n ± 0%
StepIntervalForMetric/recommended_24h-4      54.37n ± 4%
StepIntervalForMetric/min_allowed_1h_30s-4   80.00n ± 0%
geomean                                      363.8n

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
PostgresFormatter/JSONExtractString-4     344.6n ± 1%
PostgresFormatter/JSONExtractMapValue-4   160.8n ± 1%
PostgresFormatter/EscapeLikePattern-4     1.355µ ± 4%
geomean                                   421.9n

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
SQLiteFormatter/JSONExtractString-4     128.9n ±  1%   128.7n ± 35%       ~ (p=1.000 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.570µ ±  5%   1.599µ ±  2%       ~ (p=0.452 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.555µ ± 42%   1.520µ ±  4%       ~ (p=0.240 n=6)
geomean                                 680.3n         678.8n        -0.22%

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
EvolutionCache_Get/hit-4               1.948µ ± 2%
EvolutionCache_Get/full_miss-4         5.507µ ± 4%
EvolutionCache_Get/expired_refetch-4   3.800µ ± 1%
EvolutionCache_Get/concurrent_hit-4    2.268µ ± 8%
geomean                                3.100µ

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
CachedData_JSONMarshal_10kbuckets-4                       24.43m ±  5%   24.23m ± 20%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                             1.923m ±  8%   1.708m ± 11%  -11.15% (p=0.009 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   4.931 ±  1%    4.929 ±  3%        ~ (p=0.699 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   109.8m ±  5%   108.9m ±  5%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.315 ±  2%    1.310 ±  4%        ~ (p=0.818 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.300 ±  1%    5.193 ±  3%        ~ (p=0.180 n=6)
FormulaEvaluator_Memory_Reuse-4                           57.90m ±  2%   55.81m ±  2%   -3.61% (p=0.002 n=6)
FormulaEvaluator_LookupBuilding-4                         289.5m ±  9%   284.1m ±  9%        ~ (p=0.132 n=6)
FormulaEvaluator_EvaluationOnly-4                          6.979 ± 14%    6.358 ±  2%   -8.90% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      655.6µ ±  5%   212.6µ ±  2%  -67.57% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   32.105m ±  5%   9.870m ±  2%  -69.26% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             594.1µ ±  1%   582.3µ ±  1%   -1.99% (p=0.002 n=6)
geomean                                                   89.36m         71.75m        -19.71%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  6%   38.28Mi ± 0%   +0.00% (p=0.037 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.907 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%   -0.00% (p=0.026 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.143 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.310 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.853 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.589 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.3Ki ±  0%   198.4Ki ± 0%  -26.06% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.325Mi ± 21%   9.833Mi ± 6%        ~ (p=0.065 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             418.3Ki ±  1%   419.0Ki ± 1%        ~ (p=0.937 n=6)
geomean                                                   37.08Mi         35.49Mi        -4.29%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.05k ± 0%   30.06k ± 0%        ~ (p=0.113 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.082 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.251 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.366 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.132 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.723 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.256k ± 0%   1.169k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.332k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   154.61m ± 2%   44.70m ± 1%  -71.09% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


