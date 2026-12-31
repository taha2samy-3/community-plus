<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`1d5a2568d`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53045944566).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 58.4 ms | 47.5 ms | -19% |
| Server memory per request, typical | 2.8 MB | 968.9 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 858.5 KB | 859.5 KB | +0% |
| Page load, typical page | 986 ms | 1001 ms | +2% |

### ❌ Problems

- `logs: attribute filter` returns **different data** than the baseline
- `logs: newest 100` returns **different data** than the baseline
- `logs: newest 1000` returns **different data** than the baseline
- `logs: text search` returns **different data** than the baseline

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 87.5 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 88.4 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.2 MB per request (-22%)
- 🟢 faster: `fields: log field names` 38.2 → 14.8 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 197.4 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 115.2 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 59.0 → 17.2 ms (-71%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 583.9 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 134.5 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 123.4 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 93.5 → 73.5 ms (-21%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 faster: `logs: count every 5 seconds` 193 → 171 ms (-11%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 947.3 KB per request (-53%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 344.2 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-38%)
- 🟢 faster: `logs: rare text search` 46.0 → 36.0 ms (-22%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 369.3 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-35%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 347.4 KB per request (-75%)
- and 29 more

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
| dashboards: panel with 4 queries | 629 | 591 | -6% | 768 | 691 | 5.4 MB | 4.2 MB | 0 |  |
| traces: flame graph, 5000 spans | 542 | 524 | -3% | 606 | 621 | 40.6 MB | 40.6 MB | 0 |  |
| traces: open 5000-span trace | 764 | 567 | -26% | 852 | 609 | 120.4 MB | 105.9 MB | 0 | 🟢 faster |
| metrics: request rate by route | 301 | 288 | -4% | 365 | 360 | 1.8 MB | 837.8 KB | 0 |  |
| logs: text search | 201 | 191 | -5% | 253 | 247 | 2.9 MB | 1.9 MB | 0 |  |
| logs: count every 5 seconds | 193 | 171 | -11% | 251 | 229 | 9.0 MB | 7.9 MB | 0 | 🟢 faster |
| logs: newest 1000 | 180 | 173 | -4% | 218 | 219 | 16.9 MB | 16.4 MB | 0 |  |
| logs: count over time by service | 157 | 140 | -10% | 215 | 216 | 2.0 MB | 947.3 KB | 0 |  |
| logs: top 100 users | 124 | 114 | -8% | 185 | 191 | 1.4 MB | 347.4 KB | 0 |  |
| services: list | 158 | 139 | -12% | 194 | 178 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| traces: attribute filter | 166 | 128 | -23% | 195 | 160 | 6.3 MB | 5.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 126 | 119 | -6% | 183 | 160 | 2.7 MB | 1.7 MB | 0 |  |
| traces: failed spans | 128 | 99.1 | -22% | 153 | 127 | 5.8 MB | 4.9 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 114 | 89.4 | -21% | 142 | 120 | 4.7 MB | 3.7 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 114 | 95.4 | -16% | 139 | 119 | 12.0 MB | 10.7 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 88.4 | 77.6 | -12% | 111 | 103 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| services: top operations | 101 | 82.0 | -19% | 129 | 102 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 93.5 | 73.5 | -21% | 113 | 93.7 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: count over time by service | 67.6 | 57.7 | -15% | 90.7 | 77.4 | 2.2 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 59.2 | 55.0 | -7% | 76.8 | 74.5 | 1.3 MB | 288.6 KB | 0 |  |
| logs: rare text search | 46.0 | 36.0 | -22% | 61.4 | 47.5 | 1.4 MB | 369.3 KB | 0 | 🟢 faster |
| services: dependency graph | 22.5 | 21.6 | -4% | 31.4 | 30.4 | 1.2 MB | 141.8 KB | 0 |  |
| fields: trace field names | 59.0 | 17.2 | -71% | 88.7 | 26.0 | 1.7 MB | 583.9 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 19.1 | 17.3 | -9% | 28.7 | 24.4 | 1.4 MB | 348.7 KB | 0 |  |
| fields: log field names | 38.2 | 14.8 | -61% | 54.1 | 21.6 | 1.3 MB | 197.4 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 14.6 | 13.2 | -9% | 21.1 | 20.1 | 1.2 MB | 134.5 KB | 0 |  |
| fields: values of service.name | 14.3 | 13.1 | -8% | 21.9 | 19.2 | 1.1 MB | 123.4 KB | 0 |  |
| fields: metric field names | 12.8 | 11.3 | -12% | 20.4 | 18.3 | 1.1 MB | 115.2 KB | 0 |  |
| metrics: list names | 8.4 | 7.4 | -11% | 14.6 | 13.2 | 1.1 MB | 101.0 KB | 0 |  |
| logs: count over time, cached | 4.2 | 2.7 | -36% | 9.9 | 8.6 | 1.5 MB | 344.2 KB | 0 |  |
| dashboards: list | 3.3 | 2.8 | -16% | 9.3 | 8.2 | 1.1 MB | 88.4 KB | 0 |  |
| alerts: list rules | 2.9 | 2.3 | -21% | 8.6 | 7.8 | 1.1 MB | 87.5 KB | 0 |  |
| saved views: list | 2.6 | 2.1 | -20% | 8.2 | 7.7 | 1.1 MB | 79.8 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 129 ms | 348 ms | +170% |  |
| Peak memory | 427.5 MB | 426.4 MB | -0% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (23,481/s) |  |  |
| Stored metrics |  | 408,000 (146,968/s) |  |  |
| Stored traces |  | 205,529 (30,221/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: cc0b546f5f6feb3d6ace5b0059bd26c7cb04bbfc
Type: cpu
Time: 2026-12-31 22:13:18 UTC
Duration: 297s, Total samples = 194.68s (65.55%)
Showing nodes accounting for 62.11s, 31.90% of 194.68s total
Dropped 3156 nodes (cum <= 0.97s)
Showing top 25 nodes out of 509
      flat  flat%   sum%        cum   cum%
    13.93s  7.16%  7.16%     13.93s  7.16%  internal/runtime/syscall/linux.Syscall6
     5.42s  2.78%  9.94%      8.19s  4.21%  runtime.tryDeferToSpanScan
     5.05s  2.59% 12.53%      5.05s  2.59%  runtime.memmove
     3.06s  1.57% 14.11%      6.28s  3.23%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.60s  1.34% 15.44%      3.23s  1.66%  runtime.step
     2.40s  1.23% 16.67%      6.72s  3.45%  runtime.pcvalue
     2.25s  1.16% 17.83%      7.68s  3.94%  runtime.scanObject
     2.16s  1.11% 18.94%      2.16s  1.11%  runtime.futex
     2.15s  1.10% 20.04%      8.79s  4.52%  text/tabwriter.(*Writer).Write
     2.09s  1.07% 21.12%      2.14s  1.10%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.06s  1.06% 22.17%      2.06s  1.06%  runtime.memclrNoHeapPointers
     1.87s  0.96% 23.14%      1.87s  0.96%  runtime.procyieldAsm
     1.81s  0.93% 24.07%      2.15s  1.10%  runtime.typePointers.next
     1.68s  0.86% 24.93%     18.13s  9.31%  runtime.mallocgc
     1.64s  0.84% 25.77%      1.64s  0.84%  internal/runtime/maps.memHashAES
     1.41s  0.72% 26.49%      2.67s  1.37%  runtime.mallocgcSmallScanNoHeaderSC2
     1.32s  0.68% 27.17%      1.33s  0.68%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.32s  0.68% 27.85%      2.51s  1.29%  regexp.(*Regexp).tryBacktrack
     1.20s  0.62% 28.47%      1.83s  0.94%  internal/runtime/maps.(*Iter).Next
     1.20s  0.62% 29.08%     25.98s 13.34%  modernc.org/sqlite/lib._yy_reduce
     1.17s   0.6% 29.68%      1.17s   0.6%  runtime.spanClass.sizeclass (inline)
     1.11s  0.57% 30.25%      1.11s  0.57%  github.com/klauspost/compress/flate.hashLen (inline)
     1.10s  0.57% 30.82%      1.20s  0.62%  runtime.heapArenaOf (inline)
     1.08s  0.55% 31.37%      2.16s  1.11%  runtime.mallocgcTinySC2
     1.03s  0.53% 31.90%      1.03s  0.53%  modernc.org/libc.Xmemcpy
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: cc0b546f5f6feb3d6ace5b0059bd26c7cb04bbfc
Type: alloc_space
Time: 2026-12-31 22:15:09 UTC
Showing nodes accounting for 25334.26MB, 62.27% of 40685.19MB total
Dropped 1852 nodes (cum <= 203.43MB)
Showing top 25 nodes out of 293
      flat  flat%   sum%        cum   cum%
 2198.38MB  5.40%  5.40%  3371.38MB  8.29%  encoding/json/jsontext.(*encoderState).reformatObject
 2117.10MB  5.20% 10.61%  3581.17MB  8.80%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2097.30MB  5.15% 15.76%  2097.30MB  5.15%  bytes.Clone (inline)
 1825.18MB  4.49% 20.25%  1825.18MB  4.49%  reflect.growslice
 1674.77MB  4.12% 24.36%  1674.77MB  4.12%  reflect.unsafe_New
 1376.05MB  3.38% 27.75% 11777.25MB 28.95%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1271.58MB  3.13% 30.87%  1679.10MB  4.13%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1249.34MB  3.07% 33.94%  1249.34MB  3.07%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1209.79MB  2.97% 36.92%  1397.29MB  3.43%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
  935.23MB  2.30% 39.22%  3371.88MB  8.29%  encoding/json/jsontext.(*encoderState).reformatValue
  868.51MB  2.13% 41.35%   872.09MB  2.14%  regexp.(*Regexp).replaceAll
  854.14MB  2.10% 43.45%  2009.04MB  4.94%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  774.96MB  1.90% 45.35%   774.96MB  1.90%  github.com/json-iterator/go.(*Stream).Write
  761.68MB  1.87% 47.23%   837.68MB  2.06%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  757.31MB  1.86% 49.09%   818.86MB  2.01%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  742.94MB  1.83% 50.91%  2336.13MB  5.74%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  698.76MB  1.72% 52.63%   698.76MB  1.72%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  684.69MB  1.68% 54.31%   684.69MB  1.68%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  552.51MB  1.36% 55.67%   573.18MB  1.41%  runtime/pprof.printStackRecord
  471.06MB  1.16% 56.83%   471.06MB  1.16%  strings.(*Builder).WriteString (inline)
  458.51MB  1.13% 57.96%   725.02MB  1.78%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  450.19MB  1.11% 59.06%   450.19MB  1.11%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  441.10MB  1.08% 60.15%  1041.21MB  2.56%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  440.09MB  1.08% 61.23%   440.09MB  1.08%  github.com/klauspost/compress/flate.newFastEnc
  423.10MB  1.04% 62.27%   594.10MB  1.46%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 527 | 140.8 | 328.1 | 14% | 580,000 | 12.4 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 202 | 314.4 | 567.8 | 12% | 391,824 | 50.9 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 515 | 93.3 | 127 | 9% | 624,657 | 12.3 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 716 | 66.2 | 255.2 | 9% | 49,152 | 31.0 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 529 | 68.6 | 210.6 | 7% | 386,058 | 8.2 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1156 | 29.4 | 161 | 6% | 96,691 | 16.4 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 75 | 425.1 | 511.2 | 6% | 192,682 | 156.2 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 679 | 42.5 | 129.1 | 5% | 386,058 | 8.7 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 305 | 94.3 | 155.4 | 5% | 580,000 | 4.1 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1614 | 17.5 | 25 | 5% | 1,045 | 4.0 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 6229 | 4.4 | 9 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2991 | 8.5 | 12 | 5% | 446 | 96.6 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 397 | 58.4 | 76.2 | 4% | 418,416 | 12.5 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 283 | 76.8 | 96.9 | 4% | 164,756 | 12.4 MB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 262 | 81.1 | 109 | 4% | 386,250 | 4.1 MB |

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
| traces | 1600 | 1652 | 384 | 457 | 46.4 MB | 2689 | 250 |  |
| logs-6h | 1448 | 1516 | 269 | 291 | 46.2 MB | 2292 | 250 |  |
| logs | 1440 | 1504 | 285 | 281 | 46.1 MB | 2276 | 250 |  |
| metrics-6h | 988 | 1360 | 184 | 178 | 20.7 MB | 1094 | 168 | 🔴 slower |
| metrics | 1020 | 1336 | 166 | 172 | 29.1 MB | 1134 | 168 | 🔴 slower |
| alerts | 1252 | 1120 | 280 | 319 | 29.3 MB | 1435 | 184 | 🟢 faster |
| trace-details | 1048 | 1036 | 341 | 380 | 49.7 MB | 2928 | 207 |  |
| home | 1084 | 996 | 199 | 187 | 23.7 MB | 2914 | 117 |  |
| dashboards | 928 | 968 | 260 | 242 | 17.8 MB | 930 | 120 |  |
| exceptions | 936 | 952 | 304 | 262 | 27.2 MB | 1695 | 165 |  |
| settings | 764 | 752 | 115 | 113 | 18.1 MB | 899 | 98 |  |
| service-details | 676 | 608 | 443 | 386 | 30.4 MB | 1676 | 233 |  |
| services | 644 | 552 | 277 | 227 | 18.3 MB | 951 | 85 |  |
| service-map | 592 | 552 | 215 | 217 | 17.4 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53045944566/browser-logs.png)


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 7763 64-Core Processor                
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       188958.5n ± 11%   561.8n ± 23%  -99.70% (p=0.002 n=6)
Compress/20000_bytes-4       251.34µ ±  2%   38.14µ ± 28%  -84.82% (p=0.002 n=6)
Compress/1000000_bytes-4      2.961m ±  2%   2.012m ±  1%  -32.07% (p=0.002 n=6)
geomean                       520.0µ         35.07µ        -93.26%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076781.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076786.0 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076964.0 ± 0%   631.5 ± 2%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        526.5       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               553.0µ ±  8%   473.0µ ± 10%  -14.46% (p=0.009 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.547µ ±  3%   2.893µ ± 18%        ~ (p=0.394 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            519.7µ ±  2%   479.1µ ±  1%   -7.81% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      118.80µ ±  1%   37.79µ ±  1%  -68.19% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1159.0µ ±  1%   347.6µ ±  1%  -70.01% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.498m ±  1%   3.384m ±  1%  -70.57% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    120.01m ±  2%   37.47m ±  2%  -68.78% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.719m ±  1%   2.539m ±  1%  -76.32% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.074m ±  1%   1.004m ±  1%   -6.58% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.57m ±  4%   16.24m ± 16%        ~ (p=0.937 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          87.92m ±  1%   83.95m ±  1%   -4.51% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.8m ±  1%   122.9m ±  1%   -3.85% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               106.8n ±  1%   107.2n ±  1%        ~ (p=0.485 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          116.1n ±  3%   115.2n ±  1%   -0.86% (p=0.022 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           166.8n ±  1%   166.8n ±  1%        ~ (p=1.000 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 906.8n ±  2%   918.8n ±  2%        ~ (p=0.180 n=6)
GetUniqueSeriesKey/1_label-4                                             103.1n ±  0%   108.1n ±  1%   +4.85% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                            363.3n ±  2%   357.9n ±  1%   -1.49% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                           1.006µ ± 18%   1.007µ ±  1%        ~ (p=1.000 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.400µ ±  1%   2.435µ ±  2%   +1.46% (p=0.028 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.715µ ±  0%   6.754µ ±  2%        ~ (p=0.180 n=6)
BucketCache_ConcurrentOperations-4                                       348.2µ ±  4%   209.5µ ±  4%  -39.84% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.120µ ±  2%   3.055µ ±  3%   -2.08% (p=0.039 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        71.62µ ±  3%   71.29µ ±  3%        ~ (p=0.485 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       296.6µ ±  2%   297.5µ ±  3%        ~ (p=0.699 n=6)
geomean                                                                  68.51µ         51.92µ        -24.21%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.974 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.816 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.8Ki ± 0%   287.6Ki ± 0%  -24.49% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.711Mi ± 1%   2.844Mi ± 1%  -23.35% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.81Mi ± 6%   33.18Mi ± 5%  -20.65% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.581Mi ± 1%   2.597Mi ± 2%  -27.49% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.093 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.093 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.94Mi ± 0%   69.86Mi ± 0%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.1Ki ± 1%   210.1Ki ± 0%  -14.27% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.42Ki        37.88Ki        -6.28%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.074 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%   -0.01% (p=0.013 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.143 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.366k ± 0%   1.380k ± 0%  -59.01% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.13%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          3.327µ ±  1%
QueryStringToKeysSelectors/complex-4         8.707µ ±  1%
AddLogsCursorCondition-4                     1.040µ ±  0%
StepIntervalForMetric/recommended_1h-4       58.02n ±  2%
StepIntervalForMetric/recommended_24h-4      71.87n ± 60%
StepIntervalForMetric/min_allowed_1h_30s-4   109.7n ±  3%
geomean                                      489.6n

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
PostgresFormatter/JSONExtractString-4     481.4n ±  2%
PostgresFormatter/JSONExtractMapValue-4   223.2n ±  1%
PostgresFormatter/EscapeLikePattern-4     1.866µ ± 34%
geomean                                   585.3n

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
                                      │   baseline   │              current              │
                                      │    sec/op    │   sec/op     vs base              │
SQLiteFormatter/JSONExtractString-4     173.4n ±  1%   163.8n ± 1%  -5.59% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.113µ ± 46%   2.106µ ± 4%       ~ (p=1.000 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.976µ ± 21%   1.928µ ± 4%       ~ (p=0.699 n=6)
geomean                                 898.0n         872.7n       -2.81%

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
EvolutionCache_Get/hit-4               3.243µ ± 23%
EvolutionCache_Get/full_miss-4         8.833µ ±  3%
EvolutionCache_Get/expired_refetch-4   5.239µ ±  1%
EvolutionCache_Get/concurrent_hit-4    3.015µ ±  3%
geomean                                4.612µ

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
CachedData_JSONMarshal_10kbuckets-4                      34.41m ±  6%   33.97m ± 10%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                            1.930m ± 18%   1.986m ±  4%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.600 ±  6%    6.632 ±  5%        ~ (p=0.937 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  151.2m ±  4%   152.0m ±  3%        ~ (p=0.394 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.847 ±  1%    1.863 ±  3%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.100 ±  4%    7.112 ±  2%        ~ (p=1.000 n=6)
FormulaEvaluator_Memory_Reuse-4                          77.62m ±  2%   78.34m ±  1%        ~ (p=0.065 n=6)
FormulaEvaluator_LookupBuilding-4                        340.9m ± 18%   342.8m ± 21%        ~ (p=0.937 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.458 ±  2%    9.531 ±  2%        ~ (p=0.240 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     934.9µ ±  1%   287.8µ ±  2%  -69.22% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   45.30m ±  3%   13.17m ±  2%  -70.94% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            850.1µ ±  0%   834.0µ ±  2%   -1.89% (p=0.041 n=6)
geomean                                                  118.7m         97.40m        -17.96%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  0%   36.69Mi ± 5%   -4.14% (p=0.004 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.764 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.36Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.058 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.62Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.918 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.463 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      269.2Ki ±  0%   198.0Ki ± 0%  -26.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.060Mi ± 13%   9.977Mi ± 7%  -23.61% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             419.3Ki ±  0%   419.9Ki ± 0%        ~ (p=1.000 n=6)
geomean                                                   37.27Mi         35.41Mi        -5.01%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%   -0.01% (p=0.002 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.701 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.662 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.145 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.684 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.861 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.483 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.262k ± 0%   1.169k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.332k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline    │               current               │
                             │    sec/op     │    sec/op     vs base               │
WaterfallFromStorableSpans-4   228.80m ± 17%   61.92m ± 18%  -72.94% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


