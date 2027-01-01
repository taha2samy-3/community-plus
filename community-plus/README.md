<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`747cf7a24`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53217727959).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 50.3 ms | 43.1 ms | -14% |
| Server memory per request, typical | 2.8 MB | 985.0 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 1012 ms | 1043 ms | +3% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 90.5 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 91.5 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.3 MB per request (-21%)
- 🟢 faster: `fields: log field names` 32.3 → 13.2 ms (-59%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 196.7 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 117.2 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 49.2 → 14.7 ms (-70%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 587.6 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 127.0 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 126.9 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 86.8 → 68.9 ms (-21%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 956.0 KB per request (-53%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 345.7 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 41.9 → 30.3 ms (-28%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 374.9 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-35%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 355.1 KB per request (-75%)
- 🟢 faster: `metrics: average CPU by pod` 90.9 → 80.2 ms (-12%)
- and 27 more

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
| dashboards: panel with 4 queries | 474 | 464 | -2% | 555 | 554 | 5.4 MB | 4.3 MB | 0 |  |
| traces: flame graph, 5000 spans | 403 | 401 | -0% | 479 | 472 | 40.5 MB | 40.5 MB | 0 |  |
| traces: open 5000-span trace | 549 | 406 | -26% | 612 | 467 | 124.0 MB | 111.5 MB | 0 | 🟢 faster |
| metrics: request rate by route | 246 | 242 | -2% | 311 | 296 | 1.8 MB | 877.6 KB | 0 |  |
| logs: text search | 180 | 163 | -10% | 224 | 195 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 157 | 156 | -1% | 196 | 195 | 16.7 MB | 16.3 MB | 0 |  |
| logs: count every 5 seconds | 154 | 145 | -6% | 190 | 187 | 9.1 MB | 7.9 MB | 0 |  |
| logs: count over time by service | 126 | 113 | -10% | 171 | 163 | 2.0 MB | 956.0 KB | 0 |  |
| logs: newest 100 | 109 | 111 | +2% | 141 | 139 | 2.7 MB | 1.8 MB | 0 |  |
| traces: attribute filter | 145 | 115 | -21% | 175 | 138 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: top 100 users | 98.4 | 91.8 | -7% | 139 | 136 | 1.4 MB | 355.1 KB | 0 |  |
| services: list | 112 | 91.2 | -18% | 136 | 115 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| traces: failed spans | 114 | 93.5 | -18% | 140 | 111 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 99.1 | 81.4 | -18% | 123 | 109 | 5.0 MB | 3.9 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 90.9 | 80.2 | -12% | 111 | 97.9 | 12.0 MB | 10.9 MB | 0 | 🟢 faster |
| services: top operations | 83.6 | 65.6 | -22% | 101 | 83.6 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 86.8 | 68.9 | -21% | 102 | 83.3 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 61.9 | 52.4 | -15% | 83.3 | 69.0 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 53.8 | 53.0 | -2% | 68.2 | 66.5 | 1.3 MB | 298.6 KB | 0 |  |
| traces: count over time by service | 49.2 | 41.3 | -16% | 61.6 | 53.8 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 41.9 | 30.3 | -28% | 52.3 | 40.0 | 1.4 MB | 374.9 KB | 0 | 🟢 faster |
| services: dependency graph | 17.2 | 16.4 | -5% | 23.8 | 23.3 | 1.2 MB | 148.3 KB | 0 |  |
| fields: trace field names | 49.2 | 14.7 | -70% | 62.6 | 21.0 | 1.7 MB | 587.6 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 16.2 | 14.8 | -8% | 22.7 | 21.0 | 1.4 MB | 344.3 KB | 0 |  |
| fields: log field names | 32.3 | 13.2 | -59% | 40.6 | 19.0 | 1.3 MB | 196.7 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 12.7 | 11.9 | -7% | 18.4 | 17.1 | 1.2 MB | 127.0 KB | 0 |  |
| fields: values of service.name | 12.6 | 11.7 | -7% | 18.4 | 17.0 | 1.2 MB | 126.9 KB | 0 |  |
| fields: metric field names | 10.9 | 10.1 | -8% | 17.1 | 15.4 | 1.1 MB | 117.2 KB | 0 |  |
| metrics: list names | 7.4 | 6.6 | -11% | 12.7 | 12.5 | 1.1 MB | 103.6 KB | 0 |  |
| dashboards: list | 4.2 | 4.7 | +11% | 10.2 | 11.2 | 1.1 MB | 91.5 KB | 0 |  |
| alerts: list rules | 3.7 | 4.4 | +21% | 10.1 | 11.2 | 1.1 MB | 90.5 KB | 0 |  |
| saved views: list | 3.5 | 4.4 | +26% | 9.7 | 11.0 | 1.1 MB | 82.9 KB | 0 |  |
| logs: count over time, cached | 3.7 | 2.8 | -25% | 9.5 | 10.6 | 1.5 MB | 345.7 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 118 ms | 116 ms | -2% |  |
| Peak memory | 445.5 MB | 465.1 MB | +4% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (45,448/s) |  |  |
| Stored metrics |  | 408,000 (211,863/s) |  |  |
| Stored traces |  | 205,529 (45,692/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: e4fb44d7b431a14e07d43ccbded7b8bca39f27c3
Type: cpu
Time: 2027-01-01 23:47:26 UTC
Duration: 297.07s, Total samples = 242.98s (81.79%)
Showing nodes accounting for 77s, 31.69% of 242.98s total
Dropped 3406 nodes (cum <= 1.21s)
Showing top 25 nodes out of 529
      flat  flat%   sum%        cum   cum%
     9.58s  3.94%  3.94%      9.58s  3.94%  internal/runtime/syscall/linux.Syscall6
     6.47s  2.66%  6.61%     10.08s  4.15%  internal/sync.(*Mutex).Unlock (inline)
     5.57s  2.29%  8.90%      5.57s  2.29%  runtime.memmove
     5.45s  2.24% 11.14%      8.17s  3.36%  runtime.tryDeferToSpanScan
     5.12s  2.11% 13.25%     12.21s  5.03%  internal/sync.(*Mutex).lockSlow
     4.59s  1.89% 15.14%      4.59s  1.89%  runtime.procyieldAsm
     3.93s  1.62% 16.75%     16.14s  6.64%  internal/sync.(*Mutex).Lock (inline)
     3.66s  1.51% 18.26%      8.62s  3.55%  runtime.scanObject
     3.07s  1.26% 19.52%     71.84s 29.57%  modernc.org/sqlite/lib._yy_reduce
     2.99s  1.23% 20.75%      3.73s  1.54%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.52s  1.04% 21.79%      5.56s  2.29%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.25s  0.93% 22.72%      2.25s  0.93%  runtime.futex
     2.14s  0.88% 23.60%      2.15s  0.88%  modernc.org/libc.Xmemcpy
     1.94s   0.8% 24.40%      3.06s  1.26%  modernc.org/sqlite/lib._sqlite3GetToken
     1.94s   0.8% 25.20%      1.94s   0.8%  runtime.memclrNoHeapPointers
     1.75s  0.72% 25.92%      1.82s  0.75%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.70s   0.7% 26.62%      7.13s  2.93%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.64s  0.67% 27.29%      1.64s  0.67%  internal/runtime/maps.memHashAES
     1.61s  0.66% 27.95%      2.08s  0.86%  modernc.org/libc.(*TLS).Alloc
     1.56s  0.64% 28.59%      2.09s  0.86%  modernc.org/sqlite/lib._yy_find_shift_action
     1.54s  0.63% 29.23%      2.64s  1.09%  modernc.org/sqlite/lib._findElementWithHash
     1.53s  0.63% 29.86%      2.77s  1.14%  runtime.lock2
     1.51s  0.62% 30.48%      3.02s  1.24%  runtime.mallocgcSmallScanNoHeaderSC2
     1.49s  0.61% 31.09%      1.49s  0.61%  runtime.nanotime (inline)
     1.45s   0.6% 31.69%     72.31s 29.76%  modernc.org/sqlite/lib._sqlite3Parser
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: e4fb44d7b431a14e07d43ccbded7b8bca39f27c3
Type: alloc_space
Time: 2027-01-01 23:49:13 UTC
Showing nodes accounting for 30076.76MB, 62.80% of 47890.26MB total
Dropped 1941 nodes (cum <= 239.45MB)
Showing top 25 nodes out of 283
      flat  flat%   sum%        cum   cum%
 2487.19MB  5.19%  5.19%  4318.77MB  9.02%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2348.80MB  4.90% 10.10%  2348.80MB  4.90%  reflect.growslice
 2205.85MB  4.61% 14.70%  2205.85MB  4.61%  bytes.Clone (inline)
 2195.93MB  4.59% 19.29%  3933.02MB  8.21%  encoding/json/jsontext.(*encoderState).reformatObject
 1772.31MB  3.70% 22.99%  1772.31MB  3.70%  reflect.unsafe_New
 1635.70MB  3.42% 26.41% 14363.97MB 29.99%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1609.60MB  3.36% 29.77%  2129.13MB  4.45%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1552.37MB  3.24% 33.01%  1770.87MB  3.70%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1510.51MB  3.15% 36.16%  1510.51MB  3.15%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1471.61MB  3.07% 39.24%  3933.02MB  8.21%  encoding/json/jsontext.(*encoderState).reformatValue
 1041.24MB  2.17% 41.41%  1128.75MB  2.36%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
 1030.49MB  2.15% 43.56%  1030.49MB  2.15%  github.com/json-iterator/go.(*Stream).WriteString
 1009.52MB  2.11% 45.67%  1012.61MB  2.11%  regexp.(*Regexp).replaceAll
  929.21MB  1.94% 47.61%  2210.65MB  4.62%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  895.75MB  1.87% 49.48%   895.75MB  1.87%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  821.22MB  1.71% 51.19%   900.80MB  1.88%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  819.02MB  1.71% 52.90%  2568.24MB  5.36%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  701.79MB  1.47% 54.37%   701.79MB  1.47%  github.com/json-iterator/go.(*Stream).Write
  670.03MB  1.40% 55.77%   670.03MB  1.40%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  661.52MB  1.38% 57.15%  1031.03MB  2.15%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  598.01MB  1.25% 58.40%   622.14MB  1.30%  runtime/pprof.printStackRecord
  558.13MB  1.17% 59.56%  1306.77MB  2.73%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  528.86MB  1.10% 60.67%   528.86MB  1.10%  github.com/json-iterator/go.(*Stream).writeByte (inline)
  518.09MB  1.08% 61.75%   518.09MB  1.08%  github.com/klauspost/compress/flate.newFastEnc
  504.01MB  1.05% 62.80%  1174.04MB  2.45%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 652 | 115.2 | 253.8 | 14% | 500,000 | 8.1 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 243 | 252.7 | 437.5 | 12% | 391,824 | 52.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 565 | 90.4 | 118.8 | 10% | 569,871 | 12.8 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 768 | 57.2 | 149 | 8% | 44,015 | 20.6 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1381 | 25.1 | 130 | 7% | 92,325 | 16.7 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 99 | 317.9 | 390.1 | 6% | 111,790 | 156.4 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 768 | 37.9 | 112.3 | 6% | 205,529 | 13.3 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 2116 | 13.7 | 19 | 6% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 351 | 80.8 | 124.5 | 5% | 500,000 | 4.1 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7724 | 3.4 | 7 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 3380 | 7.4 | 10 | 5% | 446 | 93.2 KB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 941 | 25.6 | 73 | 5% | 205,529 | 12.4 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 428 | 55.9 | 72.6 | 5% | 246,869 | 12.7 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 316 | 69.2 | 82 | 4% | 164,644 | 12.7 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2625 | 8.1 | 11 | 4% | 7 | 105.3 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.0 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
| All CSS | 249.1 KB | 254.1 KB | +2% |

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
| traces | 1680 | 1684 | 402 | 418 | 46.2 MB | 2691 | 250 |  |
| logs | 1636 | 1540 | 301 | 286 | 48.8 MB | 2230 | 250 |  |
| logs-6h | 1632 | 1524 | 348 | 299 | 47.1 MB | 2296 | 250 |  |
| metrics | 1024 | 1368 | 183 | 181 | 29.4 MB | 1154 | 168 | 🔴 slower |
| metrics-6h | 1080 | 1300 | 209 | 211 | 29.3 MB | 1149 | 168 | 🔴 slower |
| alerts | 1348 | 1264 | 370 | 355 | 22.1 MB | 1183 | 184 |  |
| trace-details | 1036 | 1064 | 393 | 389 | 49.9 MB | 2939 | 209 |  |
| home | 972 | 1044 | 183 | 222 | 24.1 MB | 2942 | 117 |  |
| exceptions | 1000 | 1036 | 374 | 318 | 26.4 MB | 1709 | 165 |  |
| dashboards | 876 | 1004 | 265 | 233 | 28.2 MB | 1048 | 120 | 🔴 slower |
| settings | 832 | 848 | 133 | 158 | 16.4 MB | 896 | 98 |  |
| service-details | 640 | 632 | 482 | 373 | 33.4 MB | 1624 | 233 | 🟢 faster |
| services | 624 | 584 | 274 | 257 | 18.2 MB | 960 | 85 |  |
| service-map | 600 | 564 | 252 | 231 | 17.5 MB | 722 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53217727959/after.traces.png) |

</details>


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: Intel(R) Xeon(R) 6975P-C
                         │    baseline    │               current               │
                         │     sec/op     │    sec/op     vs base               │
Compress/300_bytes-4       123728.5n ± 8%   311.4n ±  9%  -99.75% (p=0.002 n=6)
Compress/20000_bytes-4       166.50µ ± 6%   21.21µ ±  0%  -87.26% (p=0.002 n=6)
Compress/1000000_bytes-4      2.037m ± 1%   1.450m ± 19%  -28.82% (p=0.002 n=6)
geomean                       347.5µ        21.24µ        -93.89%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076777.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076780.5 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076901.0 ± 0%   595.0 ± 4%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        515.8       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │              current               │
                                                                      │    sec/op    │   sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              327.6µ ±  1%   342.8µ ± 7%   +4.63% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.589µ ±  1%   1.601µ ± 0%   +0.79% (p=0.009 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           334.3µ ± 12%   340.2µ ± 0%        ~ (p=0.394 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      68.36µ ±  0%   25.62µ ± 1%  -62.53% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    673.6µ ±  2%   241.5µ ± 1%  -64.14% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.637m ±  1%   2.365m ± 0%  -64.36% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    69.38m ±  2%   26.89m ± 3%  -61.24% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.175m ±  1%   1.770m ± 1%  -71.33% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           683.0µ ±  0%   704.1µ ± 3%   +3.09% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          10.42m ±  1%   10.66m ± 1%   +2.28% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         54.29m ±  2%   54.86m ± 1%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   77.29m ±  2%   77.46m ± 2%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              86.76n ±  1%   86.34n ± 1%        ~ (p=0.065 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         81.02n ±  1%   80.25n ± 1%   -0.96% (p=0.009 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          133.9n ±  1%   132.0n ± 1%   -1.46% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                684.1n ±  2%   662.1n ± 0%   -3.22% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            69.76n ±  0%   73.42n ± 0%   +5.24% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           232.4n ±  1%   232.5n ± 1%        ~ (p=0.736 n=6)
GetUniqueSeriesKey/10_labels-4                                          641.3n ±  1%   638.6n ± 1%        ~ (p=0.093 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.648µ ±  0%   1.691µ ± 0%   +2.61% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          4.434µ ±  0%   4.428µ ± 1%        ~ (p=0.848 n=6)
BucketCache_ConcurrentOperations-4                                      183.7µ ±  4%   123.9µ ± 4%  -32.55% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.353µ ±  2%   2.095µ ± 2%  -10.99% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       58.15µ ±  4%   55.33µ ± 2%   -4.85% (p=0.015 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      313.0µ ±  1%   302.7µ ± 2%   -3.31% (p=0.004 n=6)
geomean                                                                 45.36µ         36.14µ       -20.34%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.723 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.589 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.69% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ± 0%   287.6Ki ± 0%  -24.46% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.717Mi ± 1%   2.848Mi ± 0%  -23.38% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    42.08Mi ± 6%   32.89Mi ± 6%  -21.84% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.580Mi ± 1%   2.616Mi ± 1%  -26.93% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.937 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.85Mi ± 0%   69.86Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.9Ki ± 0%   210.2Ki ± 0%  -14.51% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.43Ki        37.88Ki        -6.31%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.747 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.2k ± 0%   144.3k ± 0%        ~ (p=0.214 n=6)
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
QueryStringToKeysSelectors/simple-4          2.835µ ± 9%
QueryStringToKeysSelectors/complex-4         7.163µ ± 1%
AddLogsCursorCondition-4                     717.8n ± 0%
StepIntervalForMetric/recommended_1h-4       40.57n ± 0%
StepIntervalForMetric/recommended_24h-4      45.34n ± 0%
StepIntervalForMetric/min_allowed_1h_30s-4   68.41n ± 0%
geomean                                      349.9n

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
PostgresFormatter/JSONExtractString-4     357.3n ± 1%
PostgresFormatter/JSONExtractMapValue-4   162.9n ± 0%
PostgresFormatter/EscapeLikePattern-4     1.237µ ± 3%
geomean                                   416.0n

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
SQLiteFormatter/JSONExtractString-4     132.4n ±  1%   126.1n ± 0%  -4.72% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.615µ ±  2%   1.620µ ± 3%       ~ (p=0.563 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.482µ ± 32%   1.473µ ± 2%       ~ (p=0.818 n=6)
geomean                                 681.8n         670.1n       -1.72%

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
EvolutionCache_Get/hit-4               1.777µ ± 21%
EvolutionCache_Get/full_miss-4         4.553µ ±  2%
EvolutionCache_Get/expired_refetch-4   3.559µ ±  5%
EvolutionCache_Get/concurrent_hit-4    1.949µ ±  1%
geomean                                2.737µ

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
CachedData_JSONMarshal_10kbuckets-4                       24.48m ±  3%   24.58m ±  6%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                             1.538m ± 11%   1.555m ± 13%        ~ (p=0.394 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.549 ±  2%    5.540 ±  2%        ~ (p=0.699 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   86.98m ±  3%   89.59m ±  3%        ~ (p=0.093 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.227 ±  3%    1.238 ±  2%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.673 ±  3%    5.700 ±  2%        ~ (p=0.589 n=6)
FormulaEvaluator_Memory_Reuse-4                           45.34m ±  2%   45.02m ±  2%        ~ (p=0.937 n=6)
FormulaEvaluator_LookupBuilding-4                         213.6m ±  2%   214.2m ±  3%        ~ (p=0.818 n=6)
FormulaEvaluator_EvaluationOnly-4                          7.887 ±  3%    7.750 ±  1%        ~ (p=0.132 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      543.5µ ±  1%   196.8µ ±  1%  -63.79% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   24.944m ±  3%   9.212m ±  2%  -63.07% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             546.5µ ±  1%   547.7µ ±  1%        ~ (p=0.240 n=6)
geomean                                                   80.27m         68.09m        -15.17%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  6%   38.28Mi ± 6%        ~ (p=0.937 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.197 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.240 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.34Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.422 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     267.9Ki ±  0%   198.4Ki ± 0%  -25.95% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.20Mi ± 12%   10.11Mi ± 3%  -17.13% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            417.3Ki ±  1%   416.3Ki ± 0%        ~ (p=0.180 n=6)
geomean                                                  37.03Mi         35.55Mi        -4.01%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.896 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.734 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.647 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.061 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.623 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   436.9k ± 0%   -0.00% (p=0.050 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.643 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.346 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.254k ± 0%   1.173k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   147.20m ± 0%   44.81m ± 1%  -69.56% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.36% (p=0.002 n=6)
```

</details>


