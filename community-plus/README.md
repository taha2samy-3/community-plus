<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`aadaa0076`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53076416569).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 49.9 ms | 42.0 ms | -16% |
| Server memory per request, typical | 2.8 MB | 984.2 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 859.6 KB | +0% |
| Page load, typical page | 868 ms | 904 ms | +4% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 90.3 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 91.5 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.5 MB per request (-17%)
- 🟢 faster: `fields: log field names` 31.3 → 12.7 ms (-59%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 197.2 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 117.4 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 48.2 → 14.7 ms (-70%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 587.6 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 126.9 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 126.7 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 81.3 → 63.4 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 faster: `logs: count over time by service` 125 → 108 ms (-14%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 915.6 KB per request (-55%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 348.1 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-37%)
- 🟢 faster: `logs: rare text search` 40.6 → 29.7 ms (-27%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 374.6 KB per request (-75%)
- 🟢 less memory: `logs: text search` 3.0 MB → 1.9 MB per request (-35%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 368.2 KB per request (-74%)
- and 29 more

### ⚠️ Worth a look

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
| dashboards: panel with 4 queries | 476 | 465 | -2% | 580 | 549 | 5.4 MB | 4.5 MB | 0 |  |
| traces: flame graph, 5000 spans | 436 | 428 | -2% | 513 | 487 | 40.9 MB | 40.1 MB | 0 |  |
| traces: open 5000-span trace | 546 | 414 | -24% | 596 | 460 | 126.1 MB | 110.6 MB | 0 | 🟢 faster |
| metrics: request rate by route | 245 | 243 | -1% | 322 | 305 | 1.8 MB | 864.7 KB | 0 |  |
| logs: text search | 175 | 163 | -7% | 210 | 206 | 3.0 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 151 | 149 | -1% | 185 | 179 | 16.8 MB | 16.3 MB | 0 |  |
| logs: count every 5 seconds | 149 | 135 | -9% | 186 | 177 | 9.0 MB | 7.9 MB | 0 |  |
| logs: count over time by service | 125 | 108 | -14% | 189 | 162 | 2.0 MB | 915.6 KB | 0 | 🟢 faster |
| logs: newest 100 | 105 | 103 | -2% | 141 | 136 | 2.7 MB | 1.7 MB | 0 |  |
| traces: attribute filter | 142 | 107 | -25% | 182 | 129 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: top 100 users | 96.5 | 90.7 | -6% | 132 | 127 | 1.4 MB | 368.2 KB | 0 |  |
| services: list | 108 | 93.0 | -14% | 136 | 115 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| traces: failed spans | 111 | 86.5 | -22% | 137 | 109 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 90.4 | 79.9 | -12% | 118 | 100 | 11.8 MB | 11.0 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 103 | 75.8 | -27% | 128 | 100.0 | 5.0 MB | 4.0 MB | 0 | 🟢 faster |
| services: top operations | 81.6 | 64.3 | -21% | 96.5 | 82.1 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 81.3 | 63.4 | -22% | 104 | 80.1 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: open small trace | 54.5 | 53.9 | -1% | 68.1 | 73.9 | 1.3 MB | 302.1 KB | 0 |  |
| traces: p99 over time by service | 60.5 | 50.9 | -16% | 72.1 | 69.5 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 49.0 | 40.5 | -17% | 61.9 | 54.4 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 40.6 | 29.7 | -27% | 51.8 | 37.3 | 1.4 MB | 374.6 KB | 0 | 🟢 faster |
| services: dependency graph | 17.1 | 15.8 | -8% | 23.9 | 22.2 | 1.2 MB | 145.1 KB | 0 |  |
| fields: trace field names | 48.2 | 14.7 | -70% | 62.1 | 21.2 | 1.7 MB | 587.6 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 16.1 | 14.7 | -9% | 22.6 | 20.7 | 1.4 MB | 341.8 KB | 0 |  |
| fields: log field names | 31.3 | 12.7 | -59% | 40.9 | 18.5 | 1.3 MB | 197.2 KB | 0 | 🟢 faster |
| fields: values of service.name | 12.6 | 11.6 | -8% | 18.3 | 16.9 | 1.2 MB | 126.7 KB | 0 |  |
| fields: trace values of service.name | 12.6 | 11.6 | -8% | 18.9 | 16.6 | 1.2 MB | 126.9 KB | 0 |  |
| fields: metric field names | 10.6 | 10.0 | -5% | 16.1 | 15.8 | 1.1 MB | 117.4 KB | 0 |  |
| metrics: list names | 7.3 | 6.4 | -11% | 12.5 | 12.2 | 1.1 MB | 103.7 KB | 0 |  |
| dashboards: list | 4.2 | 4.7 | +11% | 10.3 | 10.4 | 1.1 MB | 91.5 KB | 0 |  |
| saved views: list | 3.5 | 4.0 | +13% | 9.5 | 10.4 | 1.1 MB | 82.5 KB | 0 |  |
| alerts: list rules | 3.8 | 4.1 | +9% | 9.9 | 10.3 | 1.1 MB | 90.3 KB | 0 |  |
| logs: count over time, cached | 4.0 | 2.8 | -29% | 10.0 | 10.2 | 1.5 MB | 348.1 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 115 ms | 117 ms | +2% |  |
| Peak memory | 442.7 MB | 471.5 MB | +7% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (45,293/s) |  |  |
| Stored metrics |  | 408,000 (236,901/s) |  |  |
| Stored traces |  | 205,529 (41,641/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 13460ff66272822daafd32f494f573628c815304
Type: cpu
Time: 2027-01-01 02:46:47 UTC
Duration: 297.08s, Total samples = 242.19s (81.52%)
Showing nodes accounting for 76.15s, 31.44% of 242.19s total
Dropped 3423 nodes (cum <= 1.21s)
Showing top 25 nodes out of 538
      flat  flat%   sum%        cum   cum%
    10.55s  4.36%  4.36%     10.55s  4.36%  internal/runtime/syscall/linux.Syscall6
     6.04s  2.49%  6.85%      9.46s  3.91%  internal/sync.(*Mutex).Unlock (inline)
     5.63s  2.32%  9.17%      5.63s  2.32%  runtime.memmove
     5.41s  2.23% 11.41%      7.75s  3.20%  runtime.tryDeferToSpanScan
     4.59s  1.90% 13.30%     10.17s  4.20%  internal/sync.(*Mutex).lockSlow
     3.86s  1.59% 14.90%      3.86s  1.59%  runtime.procyieldAsm
     3.62s  1.49% 16.39%     13.79s  5.69%  internal/sync.(*Mutex).Lock (inline)
     3.12s  1.29% 17.68%      7.64s  3.15%  runtime.scanObject
     2.93s  1.21% 18.89%      2.93s  1.21%  runtime.futex
     2.80s  1.16% 20.05%      5.55s  2.29%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.79s  1.15% 21.20%     66.22s 27.34%  modernc.org/sqlite/lib._yy_reduce
     2.67s  1.10% 22.30%      3.51s  1.45%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.19s   0.9% 23.20%      2.19s   0.9%  runtime.memclrNoHeapPointers
     2.10s  0.87% 24.07%      2.10s  0.87%  modernc.org/libc.Xmemcpy
     1.82s  0.75% 24.82%      1.82s  0.75%  internal/runtime/maps.memHashAES
     1.79s  0.74% 25.56%      3.15s  1.30%  runtime.mallocgcSmallScanNoHeaderSC2
     1.78s  0.73% 26.30%      2.28s  0.94%  modernc.org/libc.(*TLS).Alloc
     1.77s  0.73% 27.03%      1.86s  0.77%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.73s  0.71% 27.74%      6.93s  2.86%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.68s  0.69% 28.44%      2.35s  0.97%  runtime.gcmarknewobject
     1.57s  0.65% 29.08%      2.66s  1.10%  modernc.org/sqlite/lib._sqlite3GetToken
     1.47s  0.61% 29.69%      2.43s  1.00%  modernc.org/sqlite/lib._findElementWithHash
     1.44s  0.59% 30.29%      1.47s  0.61%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.41s  0.58% 30.87%      1.62s  0.67%  runtime.step
     1.39s  0.57% 31.44%      1.39s  0.57%  modernc.org/libc.Int32FromUint16 (inline)
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 13460ff66272822daafd32f494f573628c815304
Type: alloc_space
Time: 2027-01-01 02:48:35 UTC
Showing nodes accounting for 30204.11MB, 62.90% of 48022.63MB total
Dropped 1934 nodes (cum <= 240.11MB)
Showing top 25 nodes out of 286
      flat  flat%   sum%        cum   cum%
 2582.67MB  5.38%  5.38%  4450.77MB  9.27%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2297.21MB  4.78% 10.16%  2297.21MB  4.78%  bytes.Clone (inline)
 2233.58MB  4.65% 14.81%  4074.44MB  8.48%  encoding/json/jsontext.(*encoderState).reformatObject
 2215.32MB  4.61% 19.43%  2215.32MB  4.61%  reflect.growslice
 1830.30MB  3.81% 23.24%  1830.30MB  3.81%  reflect.unsafe_New
 1651.60MB  3.44% 26.68%  2199.63MB  4.58%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1622.82MB  3.38% 30.06% 14485.93MB 30.16%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1565.82MB  3.26% 33.32%  1565.82MB  3.26%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1537.95MB  3.20% 36.52%  4075.45MB  8.49%  encoding/json/jsontext.(*encoderState).reformatValue
 1500.36MB  3.12% 39.64%  1717.36MB  3.58%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1060.52MB  2.21% 41.85%  1065.13MB  2.22%  regexp.(*Regexp).replaceAll
  996.76MB  2.08% 43.93%  2340.21MB  4.87%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  971.73MB  2.02% 45.95%  1059.73MB  2.21%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  915.81MB  1.91% 47.86%   915.81MB  1.91%  github.com/json-iterator/go.(*Stream).WriteString
  899.63MB  1.87% 49.73%  2702.86MB  5.63%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  858.74MB  1.79% 51.52%   858.74MB  1.79%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  836.89MB  1.74% 53.26%   895.94MB  1.87%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  674.38MB  1.40% 54.67%   674.38MB  1.40%  github.com/json-iterator/go.(*Stream).Write
  643.02MB  1.34% 56.01%   979.03MB  2.04%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  635.85MB  1.32% 57.33%   635.85MB  1.32%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  588.01MB  1.22% 58.55%   605.12MB  1.26%  runtime/pprof.printStackRecord
  585.64MB  1.22% 59.77%  1309.28MB  2.73%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  519.52MB  1.08% 60.85%   519.52MB  1.08%  github.com/klauspost/compress/flate.newFastEnc
  497.37MB  1.04% 61.89%   497.37MB  1.04%  github.com/json-iterator/go.(*Stream).writeByte (inline)
  482.61MB  1.00% 62.90%   701.12MB  1.46%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 673 | 111.5 | 267.8 | 14% | 500,000 | 4.3 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 245 | 253.7 | 427 | 12% | 391,824 | 53.3 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 592 | 85 | 111 | 10% | 569,794 | 12.3 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 725 | 59.8 | 146 | 8% | 44,349 | 21.0 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1385 | 25.2 | 130 | 7% | 92,977 | 8.6 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 90 | 329.1 | 385.5 | 6% | 111,624 | 154.2 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 779 | 37.6 | 109.1 | 6% | 205,529 | 13.3 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 2173 | 13.3 | 18 | 6% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 383 | 73.3 | 110.9 | 5% | 500,000 | 4.2 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7848 | 3.3 | 7 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 3359 | 7.5 | 11 | 5% | 446 | 93.2 KB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 930 | 26.4 | 81.5 | 5% | 205,529 | 12.4 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 463 | 49.6 | 62 | 4% | 239,487 | 12.7 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 339 | 63.8 | 75 | 4% | 164,775 | 12.2 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2698 | 7.8 | 11 | 4% | 7 | 104.6 KB |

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
| traces | 1456 | 1448 | 293 | 387 | 49.2 MB | 2701 | 250 |  |
| logs-6h | 1320 | 1420 | 217 | 326 | 47.6 MB | 2293 | 250 |  |
| logs | 1352 | 1328 | 216 | 238 | 46.5 MB | 2245 | 250 |  |
| metrics | 892 | 1172 | 134 | 128 | 30.1 MB | 1139 | 168 | 🔴 slower |
| metrics-6h | 880 | 1140 | 136 | 145 | 28.9 MB | 1138 | 168 | 🔴 slower |
| alerts | 1096 | 1012 | 229 | 296 | 32.4 MB | 1447 | 184 |  |
| trace-details | 896 | 940 | 285 | 310 | 49.8 MB | 2929 | 208 |  |
| dashboards | 772 | 900 | 167 | 204 | 27.9 MB | 1025 | 120 | 🔴 slower |
| exceptions | 852 | 880 | 249 | 255 | 24.8 MB | 1726 | 165 |  |
| home | 932 | 856 | 153 | 132 | 24.1 MB | 2907 | 115 |  |
| settings | 712 | 724 | 98 | 103 | 18.2 MB | 910 | 98 |  |
| service-details | 552 | 552 | 304 | 340 | 35.7 MB | 1674 | 233 |  |
| services | 520 | 508 | 201 | 199 | 18.0 MB | 951 | 85 |  |
| service-map | 552 | 508 | 193 | 191 | 17.4 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53076416569/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 7763 64-Core Processor                
                         │    baseline     │              current               │
                         │     sec/op      │   sec/op     vs base               │
Compress/300_bytes-4       165113.5n ± 12%   487.0n ± 2%  -99.71% (p=0.002 n=6)
Compress/20000_bytes-4       245.55µ ±  3%   37.82µ ± 0%  -84.60% (p=0.002 n=6)
Compress/1000000_bytes-4      3.445m ± 41%   2.015m ± 2%  -41.52% (p=0.002 n=6)
geomean                       518.8µ         33.35µ       -93.57%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076780.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076786.0 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076966.0 ± 0%   631.0 ± 1%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        526.3       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               512.4µ ± 24%   471.5µ ±  0%   -7.98% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.424µ ±  1%   2.449µ ±  2%        ~ (p=0.065 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            515.5µ ±  1%   478.6µ ±  1%   -7.17% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      117.16µ ±  1%   45.10µ ± 17%  -61.51% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1219.7µ ± 11%   347.2µ ±  1%  -71.53% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.308m ±  2%   3.384m ±  1%  -70.08% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    117.70m ±  3%   37.61m ±  3%  -68.05% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.817m ±  1%   2.569m ±  2%  -76.25% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.093m ±  2%   1.024m ± 12%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.79m ±  4%   15.68m ±  9%   -6.60% (p=0.041 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          88.65m ±  2%   83.49m ±  3%   -5.82% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.1m ±  1%   123.0m ±  1%   -3.23% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               107.6n ±  2%   107.7n ±  1%        ~ (p=0.729 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          115.5n ±  1%   116.7n ±  1%   +1.04% (p=0.013 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           166.4n ±  2%   169.0n ±  1%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 925.6n ±  4%   932.4n ±  1%        ~ (p=0.240 n=6)
GetUniqueSeriesKey/1_label-4                                             103.2n ±  1%   107.9n ±  1%   +4.50% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                            366.1n ±  1%   357.6n ±  1%   -2.32% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                           989.6n ±  2%   990.5n ±  1%        ~ (p=1.000 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.539µ ± 17%   2.414µ ±  2%        ~ (p=0.180 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.679µ ±  1%   6.724µ ±  1%        ~ (p=0.065 n=6)
BucketCache_ConcurrentOperations-4                                       350.0µ ±  3%   209.8µ ±  3%  -40.05% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.117µ ±  1%   3.076µ ±  3%        ~ (p=0.069 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        73.90µ ±  3%   73.51µ ±  0%        ~ (p=0.310 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       301.6µ ±  4%   301.9µ ±  1%        ~ (p=1.000 n=6)
geomean                                                                  68.58µ         52.07µ        -24.08%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.723 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.732 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.6Ki ± 0%  -24.50% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.712Mi ± 1%   2.854Mi ± 0%  -23.11% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    40.48Mi ± 3%   31.79Mi ± 7%  -21.47% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.590Mi ± 1%   2.618Mi ± 1%  -27.07% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.405 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%   -0.01% (p=0.026 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.093 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.90Mi ± 0%   69.91Mi ± 0%        ~ (p=0.818 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.6Ki ± 0%   210.4Ki ± 0%  -13.97% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.37Ki        37.84Ki        -6.27%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.618k ± 0%   5.420k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.15k ± 0%   53.17k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    674.5 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.152 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.069 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.372 n=6)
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
QueryStringToKeysSelectors/simple-4          3.347µ ±  1%
QueryStringToKeysSelectors/complex-4         8.708µ ±  1%
AddLogsCursorCondition-4                     1.281µ ± 18%
StepIntervalForMetric/recommended_1h-4       57.97n ±  1%
StepIntervalForMetric/recommended_24h-4      69.28n ±  8%
StepIntervalForMetric/min_allowed_1h_30s-4   109.1n ±  0%
geomean                                      503.8n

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
PostgresFormatter/JSONExtractString-4     501.0n ±  1%
PostgresFormatter/JSONExtractMapValue-4   280.4n ±  8%
PostgresFormatter/EscapeLikePattern-4     2.151µ ± 18%
geomean                                   671.1n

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
SQLiteFormatter/JSONExtractString-4     174.4n ±  1%   162.0n ± 1%  -7.08% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.124µ ± 40%   2.117µ ± 4%       ~ (p=0.394 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.913µ ±  1%   1.908µ ± 2%       ~ (p=0.699 n=6)
geomean                                 891.5n         868.2n       -2.61%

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
EvolutionCache_Get/hit-4               2.489µ ±  1%
EvolutionCache_Get/full_miss-4         8.779µ ± 12%
EvolutionCache_Get/expired_refetch-4   5.201µ ±  1%
EvolutionCache_Get/concurrent_hit-4    2.999µ ±  1%
geomean                                4.297µ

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
CachedData_JSONMarshal_10kbuckets-4                      34.02m ± 10%   33.63m ±  7%        ~ (p=0.394 n=6)
CachedData_Clone_10kbuckets-4                            1.970m ±  3%   1.891m ±  3%   -3.98% (p=0.026 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.635 ±  1%    6.668 ±  3%        ~ (p=0.485 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  151.5m ±  4%   149.6m ±  3%        ~ (p=0.699 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.858 ±  3%    1.879 ±  3%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.101 ±  3%    7.187 ±  3%        ~ (p=0.132 n=6)
FormulaEvaluator_Memory_Reuse-4                          78.02m ±  3%   77.75m ±  4%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                        347.4m ± 16%   349.9m ± 19%        ~ (p=0.394 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.512 ±  3%    9.501 ±  2%        ~ (p=0.818 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     922.8µ ±  8%   275.2µ ±  1%  -70.18% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   44.87m ±  5%   12.78m ±  3%  -71.51% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            831.5µ ±  1%   811.3µ ±  2%   -2.44% (p=0.009 n=6)
geomean                                                  118.8m         96.25m        -18.97%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ± 17%   38.28Mi ± 0%        ~ (p=0.699 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.965 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.36Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.132 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.62Mi ±  0%   19.61Mi ± 0%   -0.01% (p=0.041 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.515 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.777 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     269.0Ki ±  1%   197.8Ki ± 0%  -26.49% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.51Mi ± 10%   10.08Mi ± 6%  -25.40% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            419.2Ki ±  0%   418.3Ki ± 0%        ~ (p=0.093 n=6)
geomean                                                  37.38Mi         35.55Mi        -4.90%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.05k ± 0%   30.06k ± 0%        ~ (p=0.470 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.288 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.781 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.290 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   436.9k ± 0%        ~ (p=0.123 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.918 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.907 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.263k ± 0%   1.170k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.333k ± 0%   -2.90% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline    │              current               │
                             │    sec/op     │   sec/op     vs base               │
WaterfallFromStorableSpans-4   227.93m ± 17%   61.90m ± 1%  -72.84% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


