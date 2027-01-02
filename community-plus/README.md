<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`114bcbe61`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53250616505).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 52.0 ms | 44.7 ms | -14% |
| Server memory per request, typical | 2.8 MB | 982.5 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 688 ms | 718 ms | +4% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 90.2 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 91.5 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.5 MB → 4.5 MB per request (-19%)
- 🟢 faster: `fields: log field names` 32.9 → 12.9 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 199.3 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 117.2 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 49.2 → 14.7 ms (-70%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 588.6 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 127.0 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 126.6 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 84.5 → 65.0 ms (-23%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 1.9 MB per request (-36%)
- 🟢 faster: `logs: count every 5 seconds` 156 → 139 ms (-10%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 932.3 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.4 MB → 336.4 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 41.7 → 30.7 ms (-26%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 375.0 KB per request (-75%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 356.0 KB per request (-75%)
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
| dashboards: panel with 4 queries | 488 | 480 | -1% | 568 | 610 | 5.5 MB | 4.5 MB | 0 |  |
| traces: flame graph, 5000 spans | 371 | 389 | +5% | 458 | 469 | 41.0 MB | 40.0 MB | 0 |  |
| traces: open 5000-span trace | 529 | 376 | -29% | 572 | 455 | 126.1 MB | 111.5 MB | 0 | 🟢 faster |
| metrics: request rate by route | 249 | 251 | +1% | 299 | 311 | 1.8 MB | 873.6 KB | 0 |  |
| logs: newest 1000 | 183 | 178 | -3% | 235 | 221 | 16.9 MB | 16.2 MB | 0 |  |
| logs: text search | 198 | 184 | -7% | 234 | 220 | 3.0 MB | 2.0 MB | 0 |  |
| logs: count every 5 seconds | 156 | 139 | -10% | 194 | 184 | 9.1 MB | 7.9 MB | 0 | 🟢 faster |
| logs: count over time by service | 124 | 112 | -10% | 173 | 164 | 2.0 MB | 932.3 KB | 0 |  |
| logs: newest 100 | 135 | 135 | -0% | 162 | 164 | 2.7 MB | 1.8 MB | 0 |  |
| traces: attribute filter | 170 | 136 | -20% | 210 | 164 | 6.4 MB | 5.4 MB | 0 | 🟢 faster |
| traces: failed spans | 140 | 117 | -17% | 166 | 142 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 128 | 110 | -14% | 147 | 142 | 5.0 MB | 4.0 MB | 0 |  |
| logs: top 100 users | 102 | 94.1 | -7% | 139 | 136 | 1.4 MB | 356.0 KB | 0 |  |
| services: list | 111 | 91.7 | -17% | 130 | 118 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 92.5 | 82.6 | -11% | 110 | 101 | 12.0 MB | 11.0 MB | 0 | 🟢 faster |
| traces: open small trace | 68.6 | 68.2 | -1% | 89.8 | 92.5 | 1.3 MB | 308.1 KB | 0 |  |
| services: top operations | 82.7 | 65.4 | -21% | 97.7 | 85.2 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 84.5 | 65.0 | -23% | 105 | 84.5 | 3.0 MB | 1.9 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 61.9 | 53.2 | -14% | 82.3 | 69.0 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 51.8 | 41.8 | -19% | 66.1 | 54.3 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 41.7 | 30.7 | -26% | 53.3 | 39.3 | 1.4 MB | 375.0 KB | 0 | 🟢 faster |
| services: dependency graph | 17.3 | 16.3 | -6% | 24.1 | 22.8 | 1.2 MB | 143.6 KB | 0 |  |
| metrics: request rate, cached | 16.2 | 14.8 | -8% | 22.5 | 20.8 | 1.4 MB | 332.2 KB | 0 |  |
| fields: trace field names | 49.2 | 14.7 | -70% | 62.0 | 20.6 | 1.7 MB | 588.6 KB | 0 | 🟢 faster |
| fields: log field names | 32.9 | 12.9 | -61% | 45.1 | 18.9 | 1.3 MB | 199.3 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 12.5 | 11.9 | -5% | 17.8 | 17.1 | 1.2 MB | 127.0 KB | 0 |  |
| fields: values of service.name | 12.3 | 11.8 | -4% | 18.5 | 16.9 | 1.2 MB | 126.6 KB | 0 |  |
| fields: metric field names | 11.0 | 10.2 | -8% | 17.0 | 15.2 | 1.1 MB | 117.2 KB | 0 |  |
| metrics: list names | 7.2 | 6.6 | -8% | 12.4 | 11.6 | 1.1 MB | 103.4 KB | 0 |  |
| dashboards: list | 4.1 | 4.8 | +15% | 10.3 | 11.2 | 1.1 MB | 91.5 KB | 0 |  |
| saved views: list | 3.1 | 4.3 | +41% | 9.4 | 10.9 | 1.1 MB | 82.6 KB | 0 |  |
| alerts: list rules | 3.6 | 4.1 | +13% | 9.8 | 10.9 | 1.1 MB | 90.2 KB | 0 |  |
| logs: count over time, cached | 3.8 | 2.7 | -28% | 9.6 | 10.8 | 1.4 MB | 336.4 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 117 ms | 116 ms | -1% |  |
| Peak memory | 443.1 MB | 455.9 MB | +3% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (48,439/s) |  |  |
| Stored metrics |  | 408,000 (233,155/s) |  |  |
| Stored traces |  | 205,529 (45,560/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: b470c06ecfbd678ea1505fd0fd7fd7de6fd56628
Type: cpu
Time: 2027-01-02 04:59:02 UTC
Duration: 297.10s, Total samples = 241.45s (81.27%)
Showing nodes accounting for 79.03s, 32.73% of 241.45s total
Dropped 3365 nodes (cum <= 1.21s)
Showing top 25 nodes out of 533
      flat  flat%   sum%        cum   cum%
     9.70s  4.02%  4.02%      9.70s  4.02%  internal/runtime/syscall/linux.Syscall6
     6.72s  2.78%  6.80%     10.35s  4.29%  internal/sync.(*Mutex).Unlock (inline)
     5.93s  2.46%  9.26%      7.98s  3.31%  runtime.tryDeferToSpanScan
     5.35s  2.22% 11.47%     12.59s  5.21%  internal/sync.(*Mutex).lockSlow
     5.02s  2.08% 13.55%      5.02s  2.08%  runtime.memmove
     4.93s  2.04% 15.59%      4.93s  2.04%  runtime.procyieldAsm
     4.31s  1.79% 17.38%     16.90s  7.00%  internal/sync.(*Mutex).Lock (inline)
     3.79s  1.57% 18.95%      8.22s  3.40%  runtime.scanObject
     2.95s  1.22% 20.17%     71.90s 29.78%  modernc.org/sqlite/lib._yy_reduce
     2.81s  1.16% 21.33%      3.62s  1.50%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.62s  1.09% 22.42%      5.46s  2.26%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.24s  0.93% 23.35%      2.24s  0.93%  runtime.futex
     2.18s   0.9% 24.25%      2.19s  0.91%  modernc.org/libc.Xmemcpy
     2.13s  0.88% 25.13%      2.13s  0.88%  runtime.memclrNoHeapPointers
     2.10s  0.87% 26.00%      3.43s  1.42%  modernc.org/sqlite/lib._sqlite3GetToken
     1.87s  0.77% 26.78%      2.44s  1.01%  modernc.org/libc.(*TLS).Alloc
     1.81s  0.75% 27.53%      1.85s  0.77%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.78s  0.74% 28.26%      2.87s  1.19%  modernc.org/sqlite/lib._findElementWithHash
     1.78s  0.74% 29.00%      6.89s  2.85%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.67s  0.69% 29.69%      1.67s  0.69%  internal/runtime/maps.memHashAES
     1.58s  0.65% 30.35%     72.44s 30.00%  modernc.org/sqlite/lib._sqlite3Parser
     1.47s  0.61% 30.95%      1.47s  0.61%  runtime.nanotime (inline)
     1.46s   0.6% 31.56%      2.16s  0.89%  modernc.org/sqlite/lib._yy_find_shift_action
     1.42s  0.59% 32.15%      2.25s  0.93%  internal/runtime/maps.(*Iter).Next
     1.41s  0.58% 32.73%      2.76s  1.14%  runtime.mallocgcSmallScanNoHeaderSC2
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: b470c06ecfbd678ea1505fd0fd7fd7de6fd56628
Type: alloc_space
Time: 2027-01-02 05:00:50 UTC
Showing nodes accounting for 28924.25MB, 63.04% of 45883.31MB total
Dropped 1947 nodes (cum <= 229.42MB)
Showing top 25 nodes out of 286
      flat  flat%   sum%        cum   cum%
 2468.20MB  5.38%  5.38%  4241.27MB  9.24%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2340.52MB  5.10% 10.48%  2340.52MB  5.10%  reflect.growslice
 2097.77MB  4.57% 15.05%  2097.77MB  4.57%  bytes.Clone (inline)
 1993.56MB  4.34% 19.40%  3513.13MB  7.66%  encoding/json/jsontext.(*encoderState).reformatObject
 1752.31MB  3.82% 23.22%  1752.31MB  3.82%  reflect.unsafe_New
 1608.10MB  3.50% 26.72%  2101.63MB  4.58%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1547.86MB  3.37% 30.09%  1766.37MB  3.85%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1536.38MB  3.35% 33.44% 13529.36MB 29.49%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1495.21MB  3.26% 36.70%  1495.21MB  3.26%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1261.40MB  2.75% 39.45%  3513.13MB  7.66%  encoding/json/jsontext.(*encoderState).reformatValue
 1036.22MB  2.26% 41.71%  1036.22MB  2.26%  github.com/json-iterator/go.(*Stream).WriteString
 1019.24MB  2.22% 43.93%  1102.74MB  2.40%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  960.01MB  2.09% 46.02%   963.61MB  2.10%  regexp.(*Regexp).replaceAll
  848.23MB  1.85% 47.87%   848.23MB  1.85%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath
  846.14MB  1.84% 49.72%  1969.01MB  4.29%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  834.93MB  1.82% 51.54%   922.52MB  2.01%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  683.93MB  1.49% 53.03%   683.93MB  1.49%  github.com/json-iterator/go.(*Stream).Write
  678.32MB  1.48% 54.50%  2178.03MB  4.75%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  635.52MB  1.39% 55.89%  1014.03MB  2.21%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  620.34MB  1.35% 57.24%   620.34MB  1.35%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  591.01MB  1.29% 58.53%   615.18MB  1.34%  runtime/pprof.printStackRecord
  576.63MB  1.26% 59.79%  1327.27MB  2.89%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  522.28MB  1.14% 60.92%   522.28MB  1.14%  github.com/json-iterator/go.(*Stream).writeByte (inline)
  496.62MB  1.08% 62.01%   496.62MB  1.08%  github.com/klauspost/compress/flate.newFastEnc
  473.51MB  1.03% 63.04%  1093.85MB  2.38%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 657 | 112.3 | 259.8 | 14% | 500,000 | 4.2 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 235 | 263 | 453.2 | 12% | 391,824 | 53.8 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 481 | 108.7 | 142 | 10% | 607,159 | 29.1 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 617 | 69.4 | 121 | 8% | 59,658 | 22.0 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1346 | 26.6 | 146.8 | 7% | 90,831 | 24.5 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 99 | 302.4 | 359.7 | 6% | 78,307 | 153.3 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 753 | 38.8 | 108 | 5% | 205,529 | 12.8 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 2120 | 13.7 | 18 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 362 | 79.2 | 124 | 5% | 500,000 | 4.1 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 306 | 86.9 | 121.5 | 5% | 283,836 | 17.9 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 3350 | 7.6 | 11 | 5% | 446 | 96.6 KB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7345 | 3.4 | 7 | 5% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 266 | 91.3 | 113 | 5% | 197,269 | 10.6 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 937 | 25.5 | 70 | 4% | 205,529 | 12.5 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 306 | 76.4 | 100.5 | 4% | 202,281 | 13.2 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.0 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +2% |
| All CSS | 249.1 KB | 254.4 KB | +2% |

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
| traces | 1152 | 1148 | 202 | 201 | 38.1 MB | 2482 | 250 |  |
| logs | 1108 | 1044 | 112 | 113 | 42.5 MB | 2303 | 250 |  |
| logs-6h | 1008 | 1036 | 112 | 112 | 42.5 MB | 2383 | 250 |  |
| metrics | 732 | 940 | 70 | 70 | 28.2 MB | 1154 | 168 | 🔴 slower |
| metrics-6h | 696 | 904 | 81 | 85 | 27.9 MB | 1148 | 168 | 🔴 slower |
| alerts | 896 | 856 | 99 | 127 | 32.4 MB | 1475 | 184 |  |
| dashboards | 684 | 732 | 98 | 101 | 28.3 MB | 1037 | 120 |  |
| trace-details | 728 | 728 | 182 | 186 | 54.9 MB | 3488 | 209 |  |
| home | 688 | 696 | 67 | 76 | 24.0 MB | 2929 | 115 |  |
| exceptions | 668 | 684 | 137 | 151 | 25.6 MB | 1720 | 165 |  |
| settings | 552 | 568 | 53 | 55 | 18.4 MB | 919 | 98 |  |
| service-details | 440 | 432 | 159 | 181 | 31.5 MB | 1721 | 233 |  |
| service-map | 404 | 420 | 113 | 119 | 17.6 MB | 722 | 73 |  |
| services | 400 | 408 | 114 | 142 | 18.4 MB | 960 | 85 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53250616505/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: Intel(R) Xeon(R) 6975P-C
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       129253.5n ± 19%   311.0n ±  1%  -99.76% (p=0.002 n=6)
Compress/20000_bytes-4       178.89µ ± 29%   21.52µ ± 32%  -87.97% (p=0.002 n=6)
Compress/1000000_bytes-4      2.021m ±  1%   1.310m ±  2%  -35.18% (p=0.002 n=6)
geomean                       360.2µ         20.62µ        -94.28%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076777.0 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076780.5 ± 0%   497.0 ± 13%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076900.0 ± 0%   585.5 ±  1%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        513.0        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              327.2µ ±  1%   337.7µ ±  0%   +3.22% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.594µ ±  1%   1.616µ ±  0%   +1.41% (p=0.015 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           330.0µ ±  0%   340.0µ ±  1%   +3.02% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      68.30µ ±  5%   25.54µ ± 14%  -62.61% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    671.2µ ± 11%   241.4µ ±  0%  -64.03% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.596m ±  2%   2.361m ±  1%  -64.20% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    69.33m ±  3%   26.63m ±  3%  -61.59% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.245m ±  0%   1.764m ±  1%  -71.76% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           684.8µ ±  0%   704.8µ ±  1%   +2.92% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          10.43m ±  1%   10.63m ±  1%   +1.93% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         53.47m ±  1%   54.80m ±  5%   +2.50% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   76.62m ±  3%   77.35m ±  1%        ~ (p=0.180 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              90.61n ±  1%   86.47n ±  1%   -4.56% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         83.61n ±  1%   80.36n ±  1%   -3.89% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          138.2n ±  0%   132.1n ±  0%   -4.45% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                712.0n ±  1%   660.5n ±  1%   -7.24% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            71.38n ±  1%   73.25n ±  0%   +2.63% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           236.5n ±  0%   232.0n ±  1%   -1.88% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          670.4n ±  1%   640.6n ±  0%   -4.43% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.692µ ±  0%   1.688µ ±  1%        ~ (p=0.509 n=6)
GetUniqueSeriesKey/50_labels-4                                          4.546µ ±  1%   4.444µ ±  0%   -2.25% (p=0.002 n=6)
BucketCache_ConcurrentOperations-4                                      183.2µ ±  3%   123.6µ ±  6%  -32.54% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.313µ ±  1%   2.090µ ±  2%   -9.66% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       50.59µ ±  3%   51.56µ ±  2%        ~ (p=0.132 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      284.9µ ±  2%   287.4µ ±  2%        ~ (p=0.589 n=6)
geomean                                                                 45.36µ         35.92µ        -20.82%

                                                                      │   baseline    │                current                │
                                                                      │     B/op      │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ±  0%   127.4Ki ± 0%        ~ (p=0.310 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ±  0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ±  0%   128.5Ki ± 0%        ~ (p=0.699 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ±  0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ±  0%   287.4Ki ± 0%  -24.51% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.732Mi ±  0%   2.841Mi ± 1%  -23.87% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    42.08Mi ± 10%   33.12Mi ± 3%  -21.29% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.580Mi ±  1%   2.613Mi ± 1%  -27.01% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ±  0%   213.1Ki ± 0%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ±  0%   4.870Mi ± 0%        ~ (p=0.660 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ±  0%   37.97Mi ± 0%        ~ (p=0.132 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.86Mi ±  0%   69.92Mi ± 0%        ~ (p=0.310 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ±  0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ±  0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ±  0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ±  0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ±  0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ±  0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ±  0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ±  0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ±  0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      246.0Ki ±  1%   210.2Ki ± 0%  -14.54% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ±  0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ±  0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ±  0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.44Ki         37.89Ki        -6.32%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.618k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.794 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.2k ± 0%   144.3k ± 0%        ~ (p=0.169 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.380k ± 0%  -59.00% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          2.634µ ± 1%
QueryStringToKeysSelectors/complex-4         7.068µ ± 0%
AddLogsCursorCondition-4                     719.8n ± 0%
StepIntervalForMetric/recommended_1h-4       41.59n ± 3%
StepIntervalForMetric/recommended_24h-4      45.31n ± 0%
StepIntervalForMetric/min_allowed_1h_30s-4   68.44n ± 0%
geomean                                      346.4n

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
PostgresFormatter/JSONExtractString-4     357.0n ±  0%
PostgresFormatter/JSONExtractMapValue-4   171.5n ±  9%
PostgresFormatter/EscapeLikePattern-4     1.236µ ± 39%
geomean                                   423.0n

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
SQLiteFormatter/JSONExtractString-4     131.8n ± 1%   126.5n ± 1%  -4.10% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.598µ ± 1%   1.599µ ± 3%       ~ (p=0.619 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.442µ ± 2%   1.473µ ± 4%       ~ (p=0.180 n=6)
geomean                                 672.2n        667.8n       -0.65%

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
EvolutionCache_Get/hit-4               1.775µ ± 2%
EvolutionCache_Get/full_miss-4         4.509µ ± 6%
EvolutionCache_Get/expired_refetch-4   3.549µ ± 5%
EvolutionCache_Get/concurrent_hit-4    1.926µ ± 1%
geomean                                2.719µ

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
                                                       │   baseline    │              current               │
                                                       │    sec/op     │   sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                       24.45m ±  2%   25.22m ± 7%        ~ (p=0.310 n=6)
CachedData_Clone_10kbuckets-4                             1.552m ±  1%   1.511m ± 9%        ~ (p=0.240 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.568 ±  1%    5.517 ± 2%        ~ (p=0.065 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   86.27m ±  4%   86.63m ± 2%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.234 ±  2%    1.241 ± 3%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.713 ±  1%    5.692 ± 1%        ~ (p=0.589 n=6)
FormulaEvaluator_Memory_Reuse-4                           44.66m ±  2%   44.89m ± 2%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                         215.5m ± 10%   216.0m ± 2%        ~ (p=0.699 n=6)
FormulaEvaluator_EvaluationOnly-4                          7.715 ±  1%    7.696 ± 1%        ~ (p=0.310 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      532.5µ ±  2%   192.8µ ± 1%  -63.80% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   25.705m ±  7%   9.217m ± 2%  -64.14% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             539.5µ ±  2%   532.9µ ± 1%   -1.23% (p=0.002 n=6)
geomean                                                   80.17m         67.59m       -15.69%

                                                       │    baseline    │               current                │
                                                       │      B/op      │     B/op       vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ± 12%   38.28Mi ± 12%        ~ (p=0.589 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ±  0%        ~ (p=0.210 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ±  0%        ~ (p=0.240 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ±  0%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ±  0%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ±  0%        ~ (p=0.310 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ±  0%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ±  0%        ~ (p=0.916 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ±  0%        ~ (p=1.000 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.3Ki ±  0%   198.1Ki ±  0%  -26.17% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.422Mi ± 17%   9.904Mi ±  7%  -26.21% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             417.5Ki ±  0%   417.1Ki ±  1%        ~ (p=0.394 n=6)
geomean                                                   37.33Mi         35.49Mi         -4.94%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.619 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.210 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.335 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.788 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   436.9k ± 0%        ~ (p=0.879 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.429 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=1.000 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.262k ± 0%   1.171k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   146.59m ± 0%   44.93m ± 1%  -69.35% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.46Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


