<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`255561445`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53179903338).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 60.3 ms | 50.6 ms | -16% |
| Server memory per request, typical | 2.6 MB | 920.9 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 826 ms | 859 ms | +4% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.4 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.6 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.5 MB → 4.4 MB per request (-19%)
- 🟢 faster: `fields: log field names` 40.7 → 15.4 ms (-62%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 198.9 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 117.9 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 59.2 → 18.1 ms (-69%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 586.4 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 127.4 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 127.0 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 98.1 → 79.2 ms (-19%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 945.5 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 351.7 KB per request (-76%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-35%)
- 🟢 faster: `logs: rare text search` 47.2 → 36.0 ms (-24%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 377.7 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 388.4 KB per request (-73%)
- 🟢 faster: `metrics: average CPU by pod` 114 → 96.0 ms (-16%)
- and 26 more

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
| dashboards: panel with 4 queries | 666 | 607 | -9% | 787 | 770 | 5.5 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 527 | 523 | -1% | 652 | 583 | 41.3 MB | 40.4 MB | 0 |  |
| metrics: request rate by route | 299 | 298 | -0% | 382 | 351 | 1.8 MB | 871.5 KB | 0 |  |
| logs: newest 1000 | 224 | 224 | -0% | 286 | 290 | 16.6 MB | 16.7 MB | 0 |  |
| logs: text search | 233 | 224 | -4% | 286 | 285 | 3.0 MB | 2.0 MB | 0 |  |
| traces: newest 100 spans | 209 | 182 | -13% | 266 | 249 | 5.0 MB | 3.9 MB | 0 |  |
| logs: count every 5 seconds | 202 | 186 | -8% | 259 | 246 | 9.1 MB | 8.0 MB | 0 |  |
| logs: count over time by service | 161 | 158 | -2% | 231 | 236 | 2.0 MB | 945.5 KB | 0 |  |
| services: list | 182 | 160 | -12% | 229 | 231 | 2.4 MB | 1.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 171 | 170 | -1% | 242 | 217 | 2.7 MB | 1.8 MB | 0 |  |
| traces: attribute filter | 202 | 168 | -17% | 243 | 205 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: top 100 users | 136 | 129 | -5% | 194 | 190 | 1.4 MB | 388.4 KB | 0 |  |
| traces: failed spans | 167 | 144 | -14% | 206 | 183 | 5.9 MB | 4.9 MB | 0 |  |
| traces: open 5000-span trace | 107 | 108 | +1% | 134 | 136 | 10.0 MB | 9.4 MB | 0 |  |
| traces: p99 over time by service | 106 | 93.7 | -12% | 132 | 125 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 114 | 96.0 | -16% | 143 | 122 | 12.0 MB | 10.9 MB | 0 | 🟢 faster |
| services: top operations | 105 | 86.6 | -17% | 129 | 114 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 79.0 | 80.3 | +2% | 105 | 105 | 1.4 MB | 311.2 KB | 0 |  |
| logs: attribute filter | 98.1 | 79.2 | -19% | 122 | 98.9 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: count over time by service | 77.5 | 67.4 | -13% | 98.9 | 90.9 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 47.2 | 36.0 | -24% | 65.2 | 47.2 | 1.4 MB | 377.7 KB | 0 | 🟢 faster |
| services: dependency graph | 23.7 | 23.2 | -2% | 33.9 | 32.8 | 1.2 MB | 148.1 KB | 0 |  |
| metrics: request rate, cached | 20.3 | 19.3 | -5% | 29.9 | 28.5 | 1.4 MB | 352.0 KB | 0 |  |
| fields: trace field names | 59.2 | 18.1 | -69% | 74.5 | 27.4 | 1.7 MB | 586.4 KB | 0 | 🟢 faster |
| fields: log field names | 40.7 | 15.4 | -62% | 59.0 | 22.5 | 1.3 MB | 198.9 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 14.1 | 13.7 | -3% | 21.9 | 21.0 | 1.2 MB | 127.4 KB | 0 |  |
| fields: values of service.name | 14.3 | 13.7 | -5% | 22.7 | 20.2 | 1.2 MB | 127.0 KB | 0 |  |
| fields: metric field names | 13.2 | 11.6 | -12% | 20.5 | 18.2 | 1.1 MB | 117.9 KB | 0 |  |
| metrics: list names | 8.6 | 7.5 | -13% | 14.8 | 13.9 | 1.1 MB | 103.1 KB | 0 |  |
| logs: count over time, cached | 4.2 | 2.8 | -33% | 9.7 | 9.0 | 1.5 MB | 351.7 KB | 0 |  |
| dashboards: list | 3.2 | 2.6 | -18% | 8.9 | 8.9 | 1.1 MB | 89.6 KB | 0 |  |
| saved views: list | 2.6 | 2.0 | -24% | 8.2 | 8.4 | 1.1 MB | 80.9 KB | 0 |  |
| alerts: list rules | 2.9 | 2.1 | -30% | 8.6 | 8.4 | 1.1 MB | 88.4 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 239 ms | 123 ms | -49% |  |
| Peak memory | 234.2 MB | 261.2 MB | +12% | 🔴 slower |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 520,000 (23,923/s) |  |  |
| Stored metrics |  | 408,000 (135,380/s) |  |  |
| Stored traces |  | 205,529 (32,119/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: d237e378f3c04aa171cd28d0eb0712d668f85186
Type: cpu
Time: 2027-01-01 18:29:18 UTC
Duration: 297.08s, Total samples = 230.79s (77.69%)
Showing nodes accounting for 75.17s, 32.57% of 230.79s total
Dropped 3346 nodes (cum <= 1.15s)
Showing top 25 nodes out of 518
      flat  flat%   sum%        cum   cum%
    14.64s  6.34%  6.34%     14.64s  6.34%  internal/runtime/syscall/linux.Syscall6
     8.10s  3.51%  9.85%      8.10s  3.51%  runtime.procyieldAsm
     3.78s  1.64% 11.49%     75.36s 32.65%  modernc.org/sqlite/lib._yy_reduce
     3.72s  1.61% 13.10%      3.72s  1.61%  runtime.memmove
     3.66s  1.59% 14.69%      5.68s  2.46%  runtime.tryDeferToSpanScan
     2.99s  1.30% 15.98%      4.54s  1.97%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.85s  1.23% 17.22%      4.36s  1.89%  modernc.org/sqlite/lib._sqlite3GetToken
     2.79s  1.21% 18.43%      2.79s  1.21%  modernc.org/libc.Xmemcpy
     2.75s  1.19% 19.62%      2.75s  1.19%  runtime.futex
     2.67s  1.16% 20.78%      3.12s  1.35%  modernc.org/libc.(*TLS).Alloc
     2.32s  1.01% 21.78%      9.56s  4.14%  modernc.org/sqlite/lib._sqlite3VdbeExec
     2.32s  1.01% 22.79%      2.98s  1.29%  modernc.org/sqlite/lib._yy_find_shift_action
     2.18s  0.94% 23.73%      4.74s  2.05%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.15s  0.93% 24.66%     11.14s  4.83%  internal/sync.(*Mutex).lockSlow
     2.10s  0.91% 25.57%      7.09s  3.07%  runtime.scanObject
     2.07s   0.9% 26.47%     76.12s 32.98%  modernc.org/sqlite/lib._sqlite3Parser
     1.74s  0.75% 27.22%      2.03s  0.88%  runtime.step
     1.68s  0.73% 27.95%         2s  0.87%  runtime.typePointers.next
     1.67s  0.72% 28.68%      1.67s  0.72%  runtime.memclrNoHeapPointers
     1.59s  0.69% 29.36%     15.73s  6.82%  runtime.mallocgc
     1.51s  0.65% 30.02%     12.66s  5.49%  internal/sync.(*Mutex).Lock (inline)
     1.51s  0.65% 30.67%      1.51s  0.65%  modernc.org/sqlite/lib._keywordCode
     1.48s  0.64% 31.31%      2.46s  1.07%  runtime.mallocgcSmallScanNoHeaderSC2
     1.47s  0.64% 31.95%     76.68s 33.23%  modernc.org/sqlite/lib._sqlite3RunParser
     1.43s  0.62% 32.57%      1.43s  0.62%  modernc.org/libc.(*TLS).Free
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: d237e378f3c04aa171cd28d0eb0712d668f85186
Type: alloc_space
Time: 2027-01-01 18:31:07 UTC
Showing nodes accounting for 20.13GB, 63.46% of 31.72GB total
Dropped 1907 nodes (cum <= 0.16GB)
Showing top 25 nodes out of 297
      flat  flat%   sum%        cum   cum%
    1.96GB  6.19%  6.19%     3.39GB 10.67%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    1.70GB  5.37% 11.56%     2.77GB  8.73%  encoding/json/jsontext.(*encoderState).reformatObject
    1.70GB  5.36% 16.92%     1.70GB  5.36%  bytes.Clone (inline)
    1.59GB  5.02% 21.95%     1.59GB  5.02%  reflect.growslice
    1.52GB  4.80% 26.75%     1.52GB  4.80%  github.com/SigNoz/signoz/pkg/types/spantypes.NewWaterfallSpanFromMinimal
    1.38GB  4.35% 31.10%     1.38GB  4.35%  reflect.unsafe_New
    1.10GB  3.46% 34.56%     1.47GB  4.63%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    0.98GB  3.11% 37.67%     0.98GB  3.11%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    0.95GB  2.99% 40.66%     7.90GB 24.91%  github.com/json-iterator/go.(*frozenConfig).Marshal
    0.88GB  2.79% 43.44%     2.77GB  8.73%  encoding/json/jsontext.(*encoderState).reformatValue
    0.77GB  2.44% 45.88%     0.78GB  2.45%  regexp.(*Regexp).replaceAll
    0.73GB  2.30% 48.18%     0.78GB  2.46%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.63GB  2.00% 50.18%     1.52GB  4.80%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.51GB  1.61% 51.79%     1.66GB  5.23%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.48GB  1.53% 53.31%     0.50GB  1.59%  runtime/pprof.printStackRecord
    0.42GB  1.31% 54.62%     0.42GB  1.31%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.39GB  1.22% 55.85%     0.39GB  1.22%  github.com/klauspost/compress/flate.newFastEnc
    0.33GB  1.05% 56.90%     0.33GB  1.05%  strings.(*Builder).WriteString (inline)
    0.33GB  1.04% 57.94%     0.47GB  1.47%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
    0.33GB  1.03% 58.96%     0.33GB  1.03%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.32GB  1.02% 59.98%     0.32GB  1.02%  github.com/klauspost/compress/flate.(*fastGen).addBlock
    0.29GB  0.92% 60.90%     0.29GB  0.92%  internal/bytealg.MakeNoZero
    0.28GB   0.9% 61.80%     0.31GB  0.99%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeIdent
    0.27GB  0.84% 62.64%     0.27GB  0.84%  reflect.mapassign_faststr0
    0.26GB  0.83% 63.46%     0.86GB  2.72%  github.com/SigNoz/signoz/pkg/querier.(*bucketCache).mergeTimeSeriesValues
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 497 | 157.2 | 375.4 | 14% | 640,000 | 5.8 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 198 | 325.7 | 622.3 | 12% | 391,824 | 53.6 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 380 | 139.9 | 184.1 | 10% | 754,183 | 28.4 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 450 | 87.9 | 272 | 7% | 505,529 | 12.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1144 | 31 | 178 | 6% | 104,653 | 24.4 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 593 | 53.7 | 182.8 | 6% | 505,529 | 12.5 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 75 | 421.9 | 498.9 | 6% | 174,017 | 153.8 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 440 | 69.7 | 91 | 6% | 55,820 | 12.3 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 278 | 104.1 | 160.1 | 5% | 640,000 | 4.1 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1498 | 18.8 | 25 | 5% | 1,045 | 4.0 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 190 | 147.2 | 207.7 | 5% | 620,553 | 47.2 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 5245 | 5 | 11 | 5% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 219 | 113 | 137 | 5% | 209,965 | 16.4 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2804 | 8.7 | 12 | 4% | 446 | 96.6 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 234 | 98.2 | 136.7 | 4% | 230,622 | 19.4 MB |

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
| traces | 1212 | 1220 | 194 | 205 | 38.1 MB | 2473 | 250 |  |
| logs | 1136 | 1184 | 111 | 123 | 48.1 MB | 2318 | 250 |  |
| logs-6h | 1136 | 1152 | 102 | 102 | 45.4 MB | 2279 | 250 |  |
| metrics | 764 | 1008 | 70 | 65 | 20.7 MB | 1098 | 168 | 🔴 slower |
| metrics-6h | 784 | 992 | 90 | 76 | 27.9 MB | 1139 | 168 | 🔴 slower |
| alerts | 968 | 948 | 106 | 146 | 29.7 MB | 1446 | 184 |  |
| service-details | 1032 | 916 | 180 | 167 | 34.9 MB | 1644 | 233 | 🟢 faster |
| trace-details | 720 | 804 | 156 | 171 | 54.7 MB | 3461 | 209 |  |
| dashboards | 788 | 764 | 90 | 100 | 27.8 MB | 1024 | 120 |  |
| home | 708 | 752 | 61 | 91 | 24.1 MB | 2925 | 116 |  |
| exceptions | 732 | 748 | 163 | 146 | 25.8 MB | 1684 | 165 |  |
| services | 668 | 636 | 140 | 127 | 18.1 MB | 951 | 85 |  |
| service-map | 636 | 624 | 124 | 118 | 17.4 MB | 713 | 73 |  |
| settings | 592 | 600 | 55 | 48 | 19.3 MB | 892 | 98 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53179903338/after.traces.png) |

</details>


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
Compress/300_bytes-4       184535.0n ± 13%   611.7n ± 21%  -99.67% (p=0.002 n=6)
Compress/20000_bytes-4       246.15µ ± 40%   37.98µ ± 30%  -84.57% (p=0.002 n=6)
Compress/1000000_bytes-4      2.993m ± 35%   2.013m ±  0%  -32.74% (p=0.002 n=6)
geomean                       514.2µ         36.03µ        -92.99%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076781.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076786.5 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076964.5 ± 0%   631.5 ± 1%  -99.94% (p=0.002 n=6)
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
BucketCache_GetMissRanges/full_cache_hit-4                               506.7µ ±  1%   498.4µ ±  7%        ~ (p=1.000 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.418µ ±  3%   2.400µ ±  2%        ~ (p=0.818 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            508.8µ ±  2%   478.1µ ±  1%   -6.04% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      121.40µ ± 11%   37.50µ ±  1%  -69.11% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1104.4µ ±  2%   345.2µ ±  0%  -68.75% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.013m ±  1%   3.367m ±  1%  -69.43% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    116.48m ±  3%   37.83m ±  4%  -67.52% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.415m ±  9%   2.514m ±  2%  -75.86% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.071m ±  1%   1.001m ±  1%   -6.52% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.69m ±  2%   15.55m ±  1%   -6.88% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          87.34m ±  1%   83.36m ±  2%   -4.56% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.4m ±  1%   124.1m ±  2%   -2.59% (p=0.015 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               106.5n ±  1%   106.0n ±  1%        ~ (p=0.310 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          117.0n ±  2%   114.1n ±  1%   -2.48% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           165.2n ±  2%   164.7n ±  1%        ~ (p=0.509 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 917.5n ±  1%   904.7n ±  5%        ~ (p=0.065 n=6)
GetUniqueSeriesKey/1_label-4                                             104.2n ±  3%   111.0n ± 24%   +6.48% (p=0.004 n=6)
GetUniqueSeriesKey/5_labels-4                                            370.5n ±  2%   355.7n ±  9%        ~ (p=0.065 n=6)
GetUniqueSeriesKey/10_labels-4                                           972.8n ±  2%   967.3n ±  1%        ~ (p=0.132 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.401µ ±  1%   2.380µ ±  5%        ~ (p=0.167 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.658µ ±  2%   6.724µ ±  2%        ~ (p=0.738 n=6)
BucketCache_ConcurrentOperations-4                                       345.4µ ±  4%   209.8µ ±  3%  -39.27% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.123µ ±  2%   3.111µ ±  5%        ~ (p=0.699 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        74.90µ ±  4%   74.27µ ±  4%        ~ (p=0.310 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       306.2µ ±  1%   298.4µ ±  2%   -2.55% (p=0.009 n=6)
geomean                                                                  67.89µ         51.44µ        -24.22%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=1.000 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.667 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.06Ki ± 0%  -30.72% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    381.0Ki ± 0%   287.7Ki ± 0%  -24.50% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.715Mi ± 2%   2.847Mi ± 1%  -23.36% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.81Mi ± 6%   32.23Mi ± 3%  -22.92% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.571Mi ± 1%   2.618Mi ± 2%  -26.68% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.132 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%   -0.01% (p=0.024 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.88Mi ± 0%   69.91Mi ± 0%        ~ (p=0.310 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.6Ki ± 0%   210.1Ki ± 0%  -14.11% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.41Ki        37.85Ki        -6.34%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.17k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60593.5 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.591 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%   -0.00% (p=0.024 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.167 n=6)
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
QueryStringToKeysSelectors/simple-4          3.308µ ± 1%
QueryStringToKeysSelectors/complex-4         8.658µ ± 0%
AddLogsCursorCondition-4                     1.028µ ± 1%
StepIntervalForMetric/recommended_1h-4       57.98n ± 3%
StepIntervalForMetric/recommended_24h-4      69.77n ± 8%
StepIntervalForMetric/min_allowed_1h_30s-4   108.9n ± 1%
geomean                                      484.7n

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
PostgresFormatter/JSONExtractString-4     501.3n ± 1%
PostgresFormatter/JSONExtractMapValue-4   230.1n ± 1%
PostgresFormatter/EscapeLikePattern-4     1.768µ ± 4%
geomean                                   588.5n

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
SQLiteFormatter/JSONExtractString-4     174.0n ±  0%   162.8n ±  1%  -6.41% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.725µ ± 24%   2.327µ ± 10%       ~ (p=0.310 n=6)
SQLiteFormatter/EscapeLikePattern-4     2.038µ ± 40%   1.912µ ±  4%       ~ (p=0.180 n=6)
geomean                                 988.7n         898.1n        -9.17%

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
EvolutionCache_Get/hit-4               2.920µ ± 14%
EvolutionCache_Get/full_miss-4         8.663µ ±  5%
EvolutionCache_Get/expired_refetch-4   6.292µ ± 18%
EvolutionCache_Get/concurrent_hit-4    3.093µ ±  3%
geomean                                4.710µ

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
CachedData_JSONMarshal_10kbuckets-4                      34.44m ± 17%   35.34m ± 11%        ~ (p=0.180 n=6)
CachedData_Clone_10kbuckets-4                            2.011m ± 11%   1.976m ±  3%        ~ (p=0.394 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.639 ±  2%    6.707 ±  2%        ~ (p=0.065 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  154.4m ± 22%   162.0m ± 16%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.889 ±  3%    1.862 ±  4%        ~ (p=0.394 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.033 ±  4%    7.112 ±  1%        ~ (p=0.093 n=6)
FormulaEvaluator_Memory_Reuse-4                          79.70m ± 28%   79.90m ± 16%        ~ (p=0.818 n=6)
FormulaEvaluator_LookupBuilding-4                        351.5m ± 15%   347.6m ± 16%        ~ (p=0.818 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.497 ±  1%    9.567 ±  2%        ~ (p=0.240 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     899.4µ ±  3%   284.2µ ±  3%  -68.40% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   43.64m ±  3%   13.16m ±  3%  -69.84% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            826.7µ ±  1%   828.2µ ±  1%        ~ (p=1.000 n=6)
geomean                                                  119.1m         98.43m        -17.35%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  0%   38.28Mi ± 0%        ~ (p=0.669 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.892 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.36Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.9Mi ±  0%   336.8Mi ± 0%        ~ (p=0.420 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.310 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.62Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.100 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.786 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     269.1Ki ±  1%   198.5Ki ± 0%  -26.25% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.00Mi ± 17%   10.09Mi ± 6%  -22.36% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            418.4Ki ±  1%   418.2Ki ± 0%        ~ (p=0.818 n=6)
geomean                                                  37.25Mi         35.56Mi        -4.54%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%        ~ (p=0.372 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.970 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.844 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.881 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.307 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   437.0k ± 0%        ~ (p=0.160 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.199 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.721 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.5 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.258k ± 0%   1.171k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.332k ± 0%   -2.93% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   225.05m ± 1%   61.62m ± 1%  -72.62% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


