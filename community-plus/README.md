<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`0b9ad2ebe`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53095242529).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 52.7 ms | 42.2 ms | -20% |
| Server memory per request, typical | 2.8 MB | 993.7 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 859.7 KB | +0% |
| Page load, typical page | 661 ms | 694 ms | +5% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.5 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.5 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.4 MB per request (-18%)
- 🟢 faster: `fields: log field names` 38.2 → 16.4 ms (-57%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 203.9 KB per request (-84%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 121.1 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 57.3 → 18.6 ms (-68%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 597.8 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 129.2 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 128.7 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 92.5 → 73.8 ms (-20%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 faster: `logs: count over time by service` 121 → 106 ms (-12%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 915.8 KB per request (-55%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 350.0 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 48.5 → 34.1 ms (-30%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 378.7 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 1.9 MB per request (-37%)
- 🟢 faster: `logs: top 100 users` 100 → 88.9 ms (-11%)
- and 30 more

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
| dashboards: panel with 4 queries | 539 | 493 | -8% | 650 | 597 | 5.4 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 442 | 429 | -3% | 502 | 510 | 40.4 MB | 40.1 MB | 0 |  |
| traces: open 5000-span trace | 571 | 423 | -26% | 627 | 480 | 123.0 MB | 112.2 MB | 0 | 🟢 faster |
| metrics: request rate by route | 265 | 265 | +0% | 324 | 321 | 1.9 MB | 868.5 KB | 0 |  |
| logs: newest 1000 | 137 | 135 | -1% | 183 | 183 | 16.9 MB | 16.5 MB | 0 |  |
| logs: count every 5 seconds | 149 | 136 | -9% | 194 | 176 | 9.1 MB | 8.0 MB | 0 |  |
| logs: text search | 157 | 145 | -8% | 217 | 175 | 3.0 MB | 1.9 MB | 0 |  |
| logs: count over time by service | 121 | 106 | -12% | 161 | 153 | 2.0 MB | 915.8 KB | 0 | 🟢 faster |
| traces: attribute filter | 140 | 108 | -23% | 176 | 148 | 6.4 MB | 5.4 MB | 0 | 🟢 faster |
| logs: top 100 users | 100 | 88.9 | -11% | 132 | 129 | 1.4 MB | 363.4 KB | 0 | 🟢 faster |
| services: list | 121 | 99.3 | -18% | 147 | 129 | 2.4 MB | 1.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 94.7 | 91.9 | -3% | 129 | 122 | 2.7 MB | 1.8 MB | 0 |  |
| metrics: average CPU by pod | 103 | 87.0 | -15% | 125 | 112 | 12.1 MB | 11.1 MB | 0 | 🟢 faster |
| traces: failed spans | 108 | 80.5 | -25% | 143 | 110 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| logs: attribute filter | 92.5 | 73.8 | -20% | 124 | 97.4 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| services: top operations | 90.6 | 68.2 | -25% | 119 | 92.9 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 73.0 | 68.9 | -6% | 102 | 89.9 | 1.4 MB | 329.5 KB | 0 |  |
| traces: newest 100 spans | 90.8 | 65.5 | -28% | 117 | 89.2 | 5.0 MB | 3.9 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 70.1 | 57.8 | -18% | 92.6 | 82.4 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 58.6 | 45.8 | -22% | 82.3 | 62.4 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 48.5 | 34.1 | -30% | 62.6 | 46.4 | 1.4 MB | 378.7 KB | 0 | 🟢 faster |
| fields: trace field names | 57.3 | 18.6 | -68% | 75.2 | 28.5 | 1.7 MB | 597.8 KB | 0 | 🟢 faster |
| services: dependency graph | 20.8 | 20.2 | -3% | 29.5 | 27.6 | 1.2 MB | 149.4 KB | 0 |  |
| metrics: request rate, cached | 20.0 | 18.8 | -6% | 28.3 | 27.0 | 1.4 MB | 359.1 KB | 0 |  |
| fields: log field names | 38.2 | 16.4 | -57% | 51.2 | 23.0 | 1.3 MB | 203.9 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 16.2 | 13.4 | -17% | 24.1 | 20.4 | 1.2 MB | 129.2 KB | 0 |  |
| fields: metric field names | 13.5 | 13.3 | -1% | 20.5 | 20.2 | 1.1 MB | 121.1 KB | 0 |  |
| fields: values of service.name | 15.4 | 13.4 | -13% | 22.6 | 19.6 | 1.2 MB | 128.7 KB | 0 |  |
| metrics: list names | 9.4 | 9.9 | +5% | 15.5 | 15.9 | 1.1 MB | 106.9 KB | 0 |  |
| logs: count over time, cached | 3.9 | 2.5 | -37% | 9.6 | 8.4 | 1.5 MB | 350.0 KB | 0 |  |
| dashboards: list | 3.1 | 2.4 | -22% | 8.6 | 7.7 | 1.1 MB | 89.5 KB | 0 |  |
| alerts: list rules | 2.7 | 1.8 | -32% | 7.8 | 7.3 | 1.1 MB | 88.5 KB | 0 |  |
| saved views: list | 2.4 | 1.7 | -30% | 7.6 | 7.3 | 1.1 MB | 80.7 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 126 ms | 123 ms | -2% |  |
| Peak memory | 447.5 MB | 472.1 MB | +6% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (47,866/s) |  |  |
| Stored metrics |  | 408,000 (222,469/s) |  |  |
| Stored traces |  | 205,529 (42,771/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 354a8efe7f15e2b99541503228e0945e17a5d131
Type: cpu
Time: 2027-01-01 05:41:20 UTC
Duration: 297.10s, Total samples = 265.17s (89.25%)
Showing nodes accounting for 84.67s, 31.93% of 265.17s total
Dropped 3494 nodes (cum <= 1.33s)
Showing top 25 nodes out of 546
      flat  flat%   sum%        cum   cum%
    15.44s  5.82%  5.82%     15.44s  5.82%  internal/runtime/syscall/linux.Syscall6
     8.90s  3.36%  9.18%      8.90s  3.36%  runtime.procyieldAsm
     5.73s  2.16% 11.34%      7.46s  2.81%  internal/sync.(*Mutex).Unlock (inline)
     5.24s  1.98% 13.32%      5.24s  1.98%  runtime.memmove
     4.93s  1.86% 15.18%      7.97s  3.01%  runtime.tryDeferToSpanScan
     3.19s  1.20% 16.38%     75.81s 28.59%  modernc.org/sqlite/lib._yy_reduce
     3.02s  1.14% 17.52%     12.62s  4.76%  internal/sync.(*Mutex).lockSlow
     3.01s  1.14% 18.65%      6.31s  2.38%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.96s  1.12% 19.77%      7.97s  3.01%  runtime.scanObject
     2.80s  1.06% 20.82%      2.81s  1.06%  modernc.org/libc.Xmemcpy
     2.52s  0.95% 21.77%      3.16s  1.19%  modernc.org/libc.(*TLS).Alloc
     2.52s  0.95% 22.73%      3.91s  1.47%  modernc.org/sqlite/lib._sqlite3GetToken
     2.47s  0.93% 23.66%      2.47s  0.93%  runtime.futex
     2.22s  0.84% 24.49%      2.22s  0.84%  internal/runtime/maps.memHashAES
     2.22s  0.84% 25.33%     14.84s  5.60%  internal/sync.(*Mutex).Lock (inline)
     2.14s  0.81% 26.14%      2.58s  0.97%  modernc.org/sqlite/lib._yy_find_shift_action
     1.93s  0.73% 26.87%      9.04s  3.41%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.87s  0.71% 27.57%      1.92s  0.72%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.81s  0.68% 28.25%     76.49s 28.85%  modernc.org/sqlite/lib._sqlite3Parser
     1.80s  0.68% 28.93%      2.08s  0.78%  runtime.step
     1.63s  0.61% 29.55%      1.63s  0.61%  modernc.org/libc.(*TLS).Free
     1.63s  0.61% 30.16%     20.46s  7.72%  runtime.mallocgc
     1.61s  0.61% 30.77%      2.42s  0.91%  internal/runtime/maps.(*Iter).Next
     1.55s  0.58% 31.35%      2.03s  0.77%  runtime.typePointers.next
     1.53s  0.58% 31.93%      1.53s  0.58%  runtime.memclrNoHeapPointers
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 354a8efe7f15e2b99541503228e0945e17a5d131
Type: alloc_space
Time: 2027-01-01 05:43:08 UTC
Showing nodes accounting for 30469.71MB, 62.31% of 48900.91MB total
Dropped 1902 nodes (cum <= 244.50MB)
Showing top 25 nodes out of 289
      flat  flat%   sum%        cum   cum%
 2470.56MB  5.05%  5.05%  2470.56MB  5.05%  bytes.Clone (inline)
 2464.68MB  5.04% 10.09%  4239.78MB  8.67%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2337.54MB  4.78% 14.87%  4242.52MB  8.68%  encoding/json/jsontext.(*encoderState).reformatObject
 2198.92MB  4.50% 19.37%  2198.92MB  4.50%  reflect.growslice
 1956.31MB  4.00% 23.37%  1956.31MB  4.00%  reflect.unsafe_New
 1631.64MB  3.34% 26.71% 15058.86MB 30.79%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1605.34MB  3.28% 29.99%  4243.53MB  8.68%  encoding/json/jsontext.(*encoderState).reformatValue
 1508.36MB  3.08% 33.07%  1731.87MB  3.54%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1488.59MB  3.04% 36.12%  1958.62MB  4.01%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1477.01MB  3.02% 39.14%  1477.01MB  3.02%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1086.80MB  2.22% 41.36%  2546.80MB  5.21%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
 1018.52MB  2.08% 43.44%  1022.63MB  2.09%  regexp.(*Regexp).replaceAll
  950.41MB  1.94% 45.39%   950.41MB  1.94%  github.com/json-iterator/go.(*Stream).WriteString
  948.23MB  1.94% 47.33%  1040.73MB  2.13%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  890.62MB  1.82% 49.15%  2853.36MB  5.83%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  880.27MB  1.80% 50.95%   953.85MB  1.95%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  837.23MB  1.71% 52.66%   837.23MB  1.71%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  709.54MB  1.45% 54.11%   709.54MB  1.45%  github.com/json-iterator/go.(*Stream).Write
  643.37MB  1.32% 55.43%   643.37MB  1.32%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  611.01MB  1.25% 56.68%   632.12MB  1.29%  runtime/pprof.printStackRecord
  604.52MB  1.24% 57.91%   939.52MB  1.92%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  586.64MB  1.20% 59.11%  1333.78MB  2.73%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  540.99MB  1.11% 60.22%   540.99MB  1.11%  github.com/klauspost/compress/flate.newFastEnc
  519.62MB  1.06% 61.28%   754.63MB  1.54%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
  503.01MB  1.03% 62.31%  1146.38MB  2.34%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 683 | 97.7 | 233.9 | 14% | 500,000 | 4.7 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 230 | 265.3 | 467.6 | 12% | 391,824 | 51.4 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 673 | 64.2 | 88.4 | 9% | 529,783 | 13.1 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 610 | 69.9 | 144.5 | 9% | 68,211 | 20.3 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1256 | 24.7 | 109 | 6% | 102,076 | 12.2 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7286 | 4.1 | 8 | 6% | 1 | 8.8 KB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 89 | 338.4 | 417.2 | 6% | 118,304 | 153.5 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 696 | 41.2 | 129.8 | 6% | 205,529 | 13.3 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1823 | 14.4 | 21 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 393 | 66 | 100.2 | 5% | 500,000 | 4.1 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 840 | 28.6 | 89 | 5% | 205,529 | 12.4 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2796 | 8.2 | 13 | 5% | 446 | 96.6 KB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2594 | 7.9 | 15 | 4% | 6,800 | 59.4 KB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2206 | 8.5 | 12 | 4% | 7 | 109.3 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 333 | 56.2 | 75.4 | 4% | 142,387 | 12.7 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 859.7 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
| All CSS | 249.1 KB | 251.1 KB | +1% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| index.js | 138.5 KB | 139.6 KB |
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
| traces | 1116 | 1140 | 180 | 184 | 38.0 MB | 2472 | 250 |  |
| logs | 1032 | 1048 | 111 | 102 | 37.6 MB | 2293 | 250 |  |
| logs-6h | 1036 | 1016 | 100 | 99 | 32.3 MB | 1866 | 250 |  |
| metrics | 692 | 928 | 60 | 73 | 27.2 MB | 1120 | 168 | 🔴 slower |
| metrics-6h | 664 | 912 | 84 | 64 | 20.7 MB | 1100 | 168 | 🔴 slower |
| alerts | 828 | 780 | 76 | 101 | 32.5 MB | 1465 | 184 |  |
| dashboards | 580 | 708 | 100 | 104 | 27.9 MB | 1024 | 120 |  |
| trace-details | 712 | 700 | 162 | 162 | 49.8 MB | 2930 | 209 |  |
| home | 664 | 676 | 67 | 78 | 24.0 MB | 2878 | 116 |  |
| exceptions | 664 | 644 | 104 | 128 | 24.9 MB | 1730 | 165 |  |
| settings | 548 | 536 | 46 | 50 | 19.7 MB | 892 | 98 |  |
| service-details | 416 | 412 | 194 | 189 | 37.6 MB | 1686 | 233 |  |
| services | 404 | 404 | 121 | 136 | 18.3 MB | 951 | 85 |  |
| service-map | 396 | 388 | 98 | 101 | 17.4 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53095242529/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: INTEL(R) XEON(R) PLATINUM 8573C
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       184929.0n ± 14%   462.2n ±  2%  -99.75% (p=0.002 n=6)
Compress/20000_bytes-4       243.48µ ±  4%   29.49µ ±  0%  -87.89% (p=0.002 n=6)
Compress/1000000_bytes-4      2.840m ±  1%   1.773m ± 18%  -37.55% (p=0.002 n=6)
geomean                       503.8µ         28.91µ        -94.26%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076782.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076787.0 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076957.0 ± 0%   618.0 ± 1%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        522.3       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              470.1µ ±  1%   477.5µ ±  1%   +1.57% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             2.833µ ± 15%   2.468µ ±  2%        ~ (p=0.132 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           474.5µ ±  1%   483.0µ ±  1%   +1.78% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      97.59µ ±  2%   38.46µ ±  8%  -60.59% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    948.4µ ±  2%   377.5µ ± 10%  -60.19% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    9.349m ±  2%   3.321m ±  1%  -64.48% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    97.03m ±  1%   36.35m ±  2%  -62.54% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     8.836m ±  1%   2.453m ±  1%  -72.24% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           971.1µ ±  1%   984.9µ ±  1%   +1.43% (p=0.009 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          14.72m ± 11%   14.84m ±  3%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         76.33m ±  1%   76.59m ±  2%        ~ (p=0.699 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   106.4m ±  0%   107.5m ±  1%   +1.07% (p=0.004 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              122.0n ±  1%   121.7n ±  1%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         115.3n ±  2%   113.1n ±  1%   -1.91% (p=0.041 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          189.1n ±  3%   183.3n ±  0%   -3.07% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                946.9n ±  2%   929.2n ±  1%   -1.86% (p=0.009 n=6)
GetUniqueSeriesKey/1_label-4                                            102.9n ±  1%   106.6n ±  1%   +3.55% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           341.2n ±  3%   328.6n ±  1%   -3.69% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          894.0n ±  2%   888.2n ±  1%   -0.64% (p=0.041 n=6)
GetUniqueSeriesKey/20_labels-4                                          2.231µ ±  1%   2.304µ ±  1%   +3.27% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          6.086µ ±  2%   6.189µ ±  1%   +1.68% (p=0.015 n=6)
BucketCache_ConcurrentOperations-4                                      307.4µ ±  3%   201.1µ ±  4%  -34.57% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        3.388µ ±  1%   3.348µ ±  3%   -1.18% (p=0.022 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       80.34µ ±  1%   80.04µ ±  2%        ~ (p=1.000 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      382.9µ ±  2%   386.5µ ± 11%        ~ (p=0.132 n=6)
geomean                                                                 64.70µ         51.55µ        -20.33%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.818 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.851 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.5Ki ± 0%  -24.52% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.724Mi ± 1%   2.844Mi ± 1%  -23.64% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    42.48Mi ± 5%   33.23Mi ± 5%  -21.77% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.596Mi ± 2%   2.638Mi ± 2%  -26.66% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.90Mi ± 0%   69.88Mi ± 0%        ~ (p=0.851 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.0Ki ± 1%   210.2Ki ± 0%  -14.18% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.46Ki        37.91Ki        -6.30%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60596.0 ± 0%    676.0 ± 0%  -98.88% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.701 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.387 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.292 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.368k ± 0%   1.380k ± 0%  -59.03% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          3.696µ ± 4%
QueryStringToKeysSelectors/complex-4         9.994µ ± 2%
AddLogsCursorCondition-4                     984.6n ± 1%
StepIntervalForMetric/recommended_1h-4       57.21n ± 2%
StepIntervalForMetric/recommended_24h-4      60.56n ± 1%
StepIntervalForMetric/min_allowed_1h_30s-4   90.63n ± 0%
geomean                                      474.5n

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
PostgresFormatter/JSONExtractString-4     499.2n ± 1%
PostgresFormatter/JSONExtractMapValue-4   226.7n ± 4%
PostgresFormatter/EscapeLikePattern-4     1.847µ ± 7%
geomean                                   593.5n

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
SQLiteFormatter/JSONExtractString-4     172.6n ± 30%   165.5n ± 23%       ~ (p=0.162 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.064µ ±  2%   2.073µ ±  3%       ~ (p=0.818 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.898µ ±  2%   1.905µ ±  3%       ~ (p=0.589 n=6)
geomean                                 877.6n         867.7n        -1.13%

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
EvolutionCache_Get/hit-4               2.430µ ± 1%
EvolutionCache_Get/full_miss-4         7.563µ ± 8%
EvolutionCache_Get/expired_refetch-4   4.897µ ± 2%
EvolutionCache_Get/concurrent_hit-4    2.991µ ± 1%
geomean                                4.050µ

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
CachedData_JSONMarshal_10kbuckets-4                      30.71m ± 8%   30.50m ±  1%        ~ (p=0.485 n=6)
CachedData_Clone_10kbuckets-4                            2.381m ± 3%   2.440m ± 14%        ~ (p=0.093 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.346 ± 3%    6.458 ±  3%   +1.77% (p=0.041 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  125.4m ± 5%   125.0m ±  5%        ~ (p=0.589 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.547 ± 3%    1.529 ±  2%        ~ (p=0.093 n=6)
FormulaEvaluator_10k_Series_Complex-4                     6.692 ± 2%    6.865 ±  2%   +2.58% (p=0.004 n=6)
FormulaEvaluator_Memory_Reuse-4                          62.76m ± 2%   62.55m ±  1%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                        279.9m ± 3%   272.7m ±  4%        ~ (p=0.180 n=6)
FormulaEvaluator_EvaluationOnly-4                         8.958 ± 2%    8.906 ±  2%        ~ (p=0.485 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     737.7µ ± 4%   272.0µ ± 11%  -63.13% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   35.68m ± 4%   12.19m ±  4%  -65.83% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            750.2µ ± 1%   762.4µ ±  1%   +1.62% (p=0.002 n=6)
geomean                                                  105.4m        88.85m        -15.67%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  8%   38.28Mi ± 8%        ~ (p=0.619 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.470 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%   +0.00% (p=0.015 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.561 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.604 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.5Ki ±  1%   198.5Ki ± 0%  -26.06% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.92Mi ± 12%   10.46Mi ± 4%  -19.10% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.1Ki ±  0%   416.9Ki ± 0%   -0.29% (p=0.041 n=6)
geomean                                                  37.22Mi         35.65Mi        -4.21%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.825 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.968 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.613 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.305 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.167 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.106 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.781 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.851 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.261k ± 0%   1.175k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.29%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   204.91m ± 1%   60.96m ± 1%  -70.25% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.45Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.36% (p=0.002 n=6)
```

</details>


