<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`623829b20`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53049002114).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 54.2 ms | 44.6 ms | -18% |
| Server memory per request, typical | 2.8 MB | 967.0 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 858.5 KB | 859.5 KB | +0% |
| Page load, typical page | 643 ms | 689 ms | +7% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.3 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.4 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.2 MB per request (-21%)
- 🟢 faster: `fields: log field names` 34.6 → 13.9 ms (-60%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 195.7 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 115.2 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 53.8 → 15.7 ms (-71%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 583.5 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 134.6 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 123.3 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 85.9 → 67.0 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-35%)
- 🟢 faster: `logs: count every 5 seconds` 164 → 144 ms (-12%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 895.0 KB per request (-55%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 347.2 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-37%)
- 🟢 faster: `logs: rare text search` 43.9 → 31.9 ms (-27%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.0 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-34%)
- 🟢 faster: `logs: top 100 users` 108 → 94.6 ms (-12%)
- and 30 more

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
| dashboards: panel with 4 queries | 541 | 517 | -4% | 661 | 677 | 5.4 MB | 4.2 MB | 0 |  |
| traces: flame graph, 5000 spans | 466 | 448 | -4% | 573 | 558 | 40.4 MB | 40.0 MB | 0 |  |
| traces: open 5000-span trace | 600 | 431 | -28% | 634 | 500 | 119.9 MB | 106.3 MB | 0 | 🟢 faster |
| metrics: request rate by route | 288 | 281 | -2% | 342 | 340 | 1.8 MB | 769.2 KB | 0 |  |
| logs: text search | 181 | 160 | -11% | 231 | 197 | 2.9 MB | 1.9 MB | 0 |  |
| logs: count every 5 seconds | 164 | 144 | -12% | 212 | 195 | 9.0 MB | 7.9 MB | 0 | 🟢 faster |
| logs: newest 1000 | 155 | 156 | +1% | 191 | 189 | 16.8 MB | 16.4 MB | 0 |  |
| logs: count over time by service | 126 | 116 | -8% | 173 | 171 | 2.0 MB | 895.0 KB | 0 |  |
| logs: top 100 users | 108 | 94.6 | -12% | 140 | 143 | 1.4 MB | 337.9 KB | 0 | 🟢 faster |
| traces: attribute filter | 152 | 111 | -27% | 191 | 140 | 6.3 MB | 5.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 104 | 103 | -1% | 131 | 133 | 2.7 MB | 1.7 MB | 0 |  |
| services: list | 121 | 96.5 | -20% | 158 | 128 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 101 | 93.7 | -7% | 131 | 122 | 12.0 MB | 10.7 MB | 0 |  |
| traces: failed spans | 111 | 87.2 | -22% | 141 | 113 | 5.8 MB | 4.9 MB | 0 | 🟢 faster |
| traces: open small trace | 85.6 | 81.7 | -4% | 105 | 106 | 1.3 MB | 313.1 KB | 0 |  |
| traces: newest 100 spans | 94.4 | 74.0 | -22% | 118 | 99.4 | 5.0 MB | 3.9 MB | 0 | 🟢 faster |
| services: top operations | 87.6 | 68.7 | -22% | 110 | 89.9 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 85.9 | 67.0 | -22% | 107 | 88.0 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 69.6 | 57.0 | -18% | 88.4 | 85.4 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 55.3 | 44.8 | -19% | 70.4 | 60.2 | 2.2 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 43.9 | 31.9 | -27% | 60.7 | 42.7 | 1.4 MB | 368.0 KB | 0 | 🟢 faster |
| services: dependency graph | 18.4 | 16.9 | -8% | 26.8 | 24.8 | 1.2 MB | 140.6 KB | 0 |  |
| fields: trace field names | 53.8 | 15.7 | -71% | 72.5 | 24.4 | 1.7 MB | 583.5 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 18.1 | 15.6 | -14% | 26.2 | 23.0 | 1.4 MB | 344.2 KB | 0 | 🟢 faster |
| fields: log field names | 34.6 | 13.9 | -60% | 47.1 | 20.4 | 1.3 MB | 195.7 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 14.0 | 12.3 | -12% | 21.7 | 18.8 | 1.2 MB | 134.6 KB | 0 |  |
| fields: values of service.name | 13.8 | 12.1 | -12% | 19.9 | 18.2 | 1.1 MB | 123.3 KB | 0 |  |
| fields: metric field names | 12.4 | 10.8 | -13% | 20.2 | 16.6 | 1.1 MB | 115.2 KB | 0 |  |
| metrics: list names | 7.9 | 6.8 | -14% | 13.9 | 12.3 | 1.1 MB | 100.9 KB | 0 |  |
| dashboards: list | 4.4 | 4.3 | -0% | 11.1 | 10.2 | 1.1 MB | 89.4 KB | 0 |  |
| saved views: list | 3.4 | 4.0 | +16% | 10.0 | 10.1 | 1.1 MB | 81.0 KB | 0 |  |
| alerts: list rules | 3.9 | 3.9 | -0% | 10.5 | 9.7 | 1.1 MB | 88.3 KB | 0 |  |
| logs: count over time, cached | 4.1 | 2.8 | -32% | 10.1 | 9.6 | 1.5 MB | 347.2 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 117 ms | 122 ms | +4% |  |
| Peak memory | 430.1 MB | 435.0 MB | +1% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (43,214/s) |  |  |
| Stored metrics |  | 408,000 (223,510/s) |  |  |
| Stored traces |  | 205,529 (41,319/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: aa5de7efa3fbbb7c6be8d87a171e75735a69d62c
Type: cpu
Time: 2026-12-31 22:41:53 UTC
Duration: 297s, Total samples = 201.26s (67.76%)
Showing nodes accounting for 63.57s, 31.59% of 201.26s total
Dropped 3201 nodes (cum <= 1.01s)
Showing top 25 nodes out of 504
      flat  flat%   sum%        cum   cum%
    11.25s  5.59%  5.59%     11.25s  5.59%  internal/runtime/syscall/linux.Syscall6
     6.65s  3.30%  8.89%      6.65s  3.30%  runtime.memmove
     5.29s  2.63% 11.52%      8.19s  4.07%  runtime.tryDeferToSpanScan
     4.27s  2.12% 13.64%      8.76s  4.35%  runtime.scanObject
     3.12s  1.55% 15.19%      6.90s  3.43%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.64s  1.31% 16.51%      3.29s  1.63%  runtime.step
     2.37s  1.18% 17.68%      3.14s  1.56%  internal/sync.(*Mutex).Unlock
     2.21s  1.10% 18.78%      2.21s  1.10%  runtime.memclrNoHeapPointers
     2.17s  1.08% 19.86%      2.22s  1.10%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.03s  1.01% 20.87%      2.03s  1.01%  runtime.futex
     2.03s  1.01% 21.88%      3.73s  1.85%  runtime.mallocgcSmallScanNoHeaderSC2
     1.90s  0.94% 22.82%      1.90s  0.94%  internal/runtime/maps.memHashAES
     1.85s  0.92% 23.74%      2.53s  1.26%  runtime.gcmarknewobject
     1.70s  0.84% 24.59%      2.70s  1.34%  internal/runtime/maps.(*Iter).Next
     1.62s   0.8% 25.39%      1.62s   0.8%  runtime.spanClass.sizeclass (inline)
     1.58s  0.79% 26.18%      6.04s  3.00%  runtime.pcvalue
     1.56s  0.78% 26.95%      7.07s  3.51%  text/tabwriter.(*Writer).Write
     1.29s  0.64% 27.59%      1.31s  0.65%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.23s  0.61% 28.20%      2.50s  1.24%  runtime.mallocgcTinySC2
     1.22s  0.61% 28.81%     21.28s 10.57%  runtime.mallocgc
     1.19s  0.59% 29.40%      1.19s  0.59%  runtime.procyieldAsm
     1.14s  0.57% 29.97%      2.59s  1.29%  internal/sync.(*Mutex).lockSlow
     1.13s  0.56% 30.53%      1.37s  0.68%  runtime.typePointers.next
     1.09s  0.54% 31.07%      1.14s  0.57%  github.com/klauspost/compress/flate.hashLen (inline)
     1.04s  0.52% 31.59%      2.05s  1.02%  regexp.(*Regexp).tryBacktrack
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: aa5de7efa3fbbb7c6be8d87a171e75735a69d62c
Type: alloc_space
Time: 2026-12-31 22:43:43 UTC
Showing nodes accounting for 28788.75MB, 64.32% of 44757.07MB total
Dropped 1931 nodes (cum <= 223.79MB)
Showing top 25 nodes out of 284
      flat  flat%   sum%        cum   cum%
 2441.21MB  5.45%  5.45%  3961.23MB  8.85%  encoding/json/jsontext.(*encoderState).reformatObject
 2292.56MB  5.12% 10.58%  2292.56MB  5.12%  bytes.Clone (inline)
 2275.65MB  5.08% 15.66%  3892.24MB  8.70%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    2146MB  4.79% 20.46%     2146MB  4.79%  reflect.growslice
 1751.77MB  3.91% 24.37%  1751.77MB  3.91%  reflect.unsafe_New
 1534.19MB  3.43% 27.80% 13497.52MB 30.16%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1503.09MB  3.36% 31.16%  1974.62MB  4.41%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1431.34MB  3.20% 34.35%  1628.34MB  3.64%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1379.10MB  3.08% 37.44%  1379.10MB  3.08%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1288.10MB  2.88% 40.31%  3962.74MB  8.85%  encoding/json/jsontext.(*encoderState).reformatValue
  995.76MB  2.22% 42.54%  2392.25MB  5.34%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  975.52MB  2.18% 44.72%   981.16MB  2.19%  regexp.(*Regexp).replaceAll
  937.22MB  2.09% 46.81%  1023.23MB  2.29%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  858.23MB  1.92% 48.73%   858.23MB  1.92%  github.com/json-iterator/go.(*Stream).Write
  850.05MB  1.90% 50.63%  2624.81MB  5.86%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  812.50MB  1.82% 52.44%   812.50MB  1.82%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  788.79MB  1.76% 54.21%   853.84MB  1.91%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  783.22MB  1.75% 55.96%   783.22MB  1.75%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  606.02MB  1.35% 57.31%   923.52MB  2.06%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  571.51MB  1.28% 58.59%   594.67MB  1.33%  runtime/pprof.printStackRecord
  529.12MB  1.18% 59.77%  1214.25MB  2.71%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  520.62MB  1.16% 60.93%   723.63MB  1.62%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
  513.79MB  1.15% 62.08%   513.79MB  1.15%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  506.07MB  1.13% 63.21%   506.07MB  1.13%  strings.(*Builder).WriteString (inline)
  497.34MB  1.11% 64.32%   497.34MB  1.11%  github.com/klauspost/compress/flate.newFastEnc
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 636 | 113.4 | 264.2 | 14% | 500,000 | 12.6 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 214 | 289.5 | 508.8 | 12% | 391,824 | 52.3 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 595 | 78.8 | 101 | 9% | 534,730 | 12.1 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 500 | 89.2 | 158 | 9% | 69,529 | 21.2 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1264 | 27.1 | 135 | 7% | 90,955 | 16.3 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 87 | 361.5 | 446 | 6% | 112,191 | 153.4 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 682 | 42.7 | 118.9 | 6% | 205,529 | 13.3 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1941 | 15 | 21 | 6% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 368 | 75.4 | 117.6 | 5% | 500,000 | 4.0 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7338 | 3.7 | 7 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 3111 | 8.2 | 12 | 5% | 446 | 96.2 KB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 862 | 28.3 | 90.9 | 5% | 205,529 | 12.4 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2445 | 8.7 | 12 | 4% | 7 | 105.2 KB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2801 | 7.5 | 14 | 4% | 6,800 | 59.4 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 475 | 43.2 | 56.3 | 4% | 222,878 | 12.5 MB |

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
| traces | 1060 | 1088 | 186 | 198 | 54.1 MB | 2765 | 250 |  |
| logs | 996 | 1008 | 119 | 103 | 37.6 MB | 2323 | 250 |  |
| logs-6h | 984 | 980 | 104 | 104 | 37.6 MB | 2379 | 250 |  |
| metrics | 684 | 900 | 51 | 53 | 30.2 MB | 1139 | 168 | 🔴 slower |
| metrics-6h | 700 | 892 | 70 | 58 | 28.2 MB | 1114 | 168 | 🔴 slower |
| alerts | 880 | 768 | 91 | 99 | 33.1 MB | 1441 | 184 | 🟢 faster |
| trace-details | 528 | 700 | 174 | 164 | 54.5 MB | 3471 | 207 |  |
| home | 672 | 688 | 73 | 81 | 24.1 MB | 2895 | 116 |  |
| dashboards | 556 | 684 | 97 | 91 | 27.8 MB | 1024 | 120 |  |
| exceptions | 652 | 652 | 112 | 112 | 26.0 MB | 1730 | 165 |  |
| settings | 544 | 544 | 48 | 49 | 18.2 MB | 906 | 98 |  |
| service-details | 424 | 432 | 205 | 167 | 34.7 MB | 1718 | 233 |  |
| service-map | 404 | 408 | 104 | 113 | 17.4 MB | 713 | 73 |  |
| services | 396 | 400 | 110 | 109 | 18.2 MB | 951 | 85 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53049002114/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: INTEL(R) XEON(R) PLATINUM 8573C
                         │    baseline    │               current               │
                         │     sec/op     │    sec/op     vs base               │
Compress/300_bytes-4       163833.0n ± 7%   461.2n ± 14%  -99.72% (p=0.002 n=6)
Compress/20000_bytes-4       237.58µ ± 4%   30.87µ ± 25%  -87.01% (p=0.002 n=6)
Compress/1000000_bytes-4      2.790m ± 1%   1.798m ±  1%  -35.56% (p=0.002 n=6)
geomean                       477.1µ        29.47µ        -93.82%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076780.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076786.5 ± 0%   497.5 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076949.0 ± 0%   618.0 ± 1%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        522.5       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              469.3µ ± 18%   473.2µ ±  1%        ~ (p=0.394 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             2.384µ ± 13%   2.381µ ±  2%        ~ (p=0.509 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           469.1µ ±  1%   520.8µ ± 12%  +11.03% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      96.20µ ±  0%   35.58µ ±  2%  -63.01% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    939.5µ ±  1%   327.2µ ±  1%  -65.17% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    9.134m ±  2%   3.181m ±  1%  -65.18% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    94.67m ±  2%   34.66m ±  2%  -63.39% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     8.731m ±  1%   2.481m ±  1%  -71.59% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           967.4µ ±  1%   998.2µ ±  1%   +3.19% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          14.66m ±  3%   14.83m ±  1%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         76.09m ±  1%   75.92m ±  1%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   105.7m ±  1%   107.1m ±  1%   +1.40% (p=0.041 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              117.5n ±  1%   120.4n ±  2%   +2.51% (p=0.004 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         109.5n ±  1%   113.7n ±  2%   +3.88% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          181.6n ±  1%   183.3n ±  6%        ~ (p=0.069 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                901.2n ±  1%   903.6n ±  1%        ~ (p=0.818 n=6)
GetUniqueSeriesKey/1_label-4                                            102.5n ± 10%   107.2n ±  1%        ~ (p=0.065 n=6)
GetUniqueSeriesKey/5_labels-4                                           338.4n ±  2%   342.6n ±  2%        ~ (p=0.143 n=6)
GetUniqueSeriesKey/10_labels-4                                          861.9n ±  1%   895.0n ±  4%   +3.85% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                          2.153µ ±  1%   2.294µ ±  1%   +6.50% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          5.874µ ±  1%   6.067µ ±  2%   +3.29% (p=0.002 n=6)
BucketCache_ConcurrentOperations-4                                      304.3µ ±  3%   198.1µ ±  3%  -34.88% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        3.253µ ±  1%   3.265µ ±  6%        ~ (p=0.558 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       74.94µ ±  1%   77.98µ ±  1%   +4.06% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      361.6µ ±  0%   365.2µ ±  1%   +0.98% (p=0.002 n=6)
geomean                                                                 62.75µ         50.74µ        -19.14%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.310 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.937 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.69% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.8Ki ± 0%   287.7Ki ± 0%  -24.44% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.722Mi ± 1%   2.854Mi ± 0%  -23.32% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    40.48Mi ± 5%   33.68Mi ± 6%  -16.80% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.568Mi ± 1%   2.631Mi ± 1%  -26.24% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.667 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ± 0%   69.89Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.7Ki ± 0%   210.3Ki ± 0%  -14.07% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.36Ki        37.93Ki        -6.02%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    676.0 ± 0%  -98.88% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.738 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.080 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%   +0.01% (p=0.015 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.364k ± 0%   1.380k ± 0%  -58.98% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          3.624µ ±  1%
QueryStringToKeysSelectors/complex-4         9.819µ ±  1%
AddLogsCursorCondition-4                     1.203µ ± 18%
StepIntervalForMetric/recommended_1h-4       58.76n ±  1%
StepIntervalForMetric/recommended_24h-4      61.02n ±  1%
StepIntervalForMetric/min_allowed_1h_30s-4   91.53n ±  1%
geomean                                      491.2n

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
PostgresFormatter/JSONExtractString-4     459.4n ± 3%
PostgresFormatter/JSONExtractMapValue-4   215.0n ± 1%
PostgresFormatter/EscapeLikePattern-4     1.706µ ± 3%
geomean                                   552.4n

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
                                      │  baseline   │              current              │
                                      │   sec/op    │   sec/op     vs base              │
SQLiteFormatter/JSONExtractString-4     167.4n ± 1%   161.6n ± 1%  -3.52% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.005µ ± 3%   2.002µ ± 3%       ~ (p=0.937 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.820µ ± 3%   1.827µ ± 2%       ~ (p=0.818 n=6)
geomean                                 848.5n        839.1n       -1.10%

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
EvolutionCache_Get/hit-4               2.350µ ± 1%
EvolutionCache_Get/full_miss-4         7.687µ ± 5%
EvolutionCache_Get/expired_refetch-4   4.723µ ± 1%
EvolutionCache_Get/concurrent_hit-4    2.837µ ± 2%
geomean                                3.944µ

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
CachedData_JSONMarshal_10kbuckets-4                      30.63m ± 20%   30.58m ±  3%        ~ (p=0.240 n=6)
CachedData_Clone_10kbuckets-4                            2.183m ±  3%   2.032m ±  3%   -6.88% (p=0.002 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.209 ±  2%    6.332 ±  1%   +1.98% (p=0.026 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  121.9m ±  3%   124.2m ±  6%        ~ (p=0.093 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.507 ±  3%    1.518 ±  2%        ~ (p=0.180 n=6)
FormulaEvaluator_10k_Series_Complex-4                     6.597 ±  2%    6.703 ±  2%        ~ (p=0.310 n=6)
FormulaEvaluator_Memory_Reuse-4                          62.23m ±  2%   62.89m ± 18%        ~ (p=0.310 n=6)
FormulaEvaluator_LookupBuilding-4                        272.6m ±  3%   274.3m ±  6%        ~ (p=0.937 n=6)
FormulaEvaluator_EvaluationOnly-4                         8.421 ±  1%    8.438 ±  1%        ~ (p=0.589 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     728.7µ ±  5%   264.4µ ±  1%  -63.72% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   34.08m ±  4%   11.65m ±  1%  -65.81% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            747.7µ ±  1%   742.9µ ±  1%        ~ (p=0.180 n=6)
geomean                                                  102.4m         86.09m        -15.96%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  0%   38.28Mi ± 0%        ~ (p=0.699 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.074 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.132 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.119 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.065 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     269.1Ki ±  1%   198.6Ki ± 0%  -26.19% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.49Mi ± 11%   10.24Mi ± 5%  -17.97% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.1Ki ±  0%   417.2Ki ± 0%   -0.20% (p=0.004 n=6)
geomean                                                  37.12Mi         35.60Mi        -4.11%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.374 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.851 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.472 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.959 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.667 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.052 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.104 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%   +0.00% (p=0.039 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.256k ± 0%   1.174k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.332k ± 0%   -2.94% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   200.59m ± 1%   59.58m ± 2%  -70.30% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.00Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


