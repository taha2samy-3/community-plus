<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`e09165530`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53244508312).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 56.0 ms | 46.1 ms | -18% |
| Server memory per request, typical | 2.8 MB | 994.5 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 664 ms | 680 ms | +2% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.6 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.6 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.5 MB per request (-18%)
- 🟢 faster: `fields: log field names` 37.3 → 17.1 ms (-54%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 208.0 KB per request (-84%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 121.7 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 58.8 → 19.4 ms (-67%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 591.2 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 130.7 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 130.5 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 85.0 → 71.2 ms (-16%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 faster: `logs: count every 5 seconds` 164 → 136 ms (-17%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 926.9 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.4 MB → 334.9 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-35%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 378.9 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 375.3 KB per request (-74%)
- 🟢 less memory: `metrics: list names` 1.1 MB → 104.6 KB per request (-91%)
- and 25 more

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
| dashboards: panel with 4 queries | 559 | 482 | -14% | 643 | 598 | 5.4 MB | 4.5 MB | 0 |  |
| traces: flame graph, 5000 spans | 443 | 468 | +6% | 543 | 555 | 40.6 MB | 39.9 MB | 0 |  |
| traces: open 5000-span trace | 587 | 411 | -30% | 658 | 494 | 124.0 MB | 113.0 MB | 0 | 🟢 faster |
| metrics: request rate by route | 276 | 271 | -2% | 332 | 325 | 1.9 MB | 916.3 KB | 0 |  |
| logs: text search | 191 | 175 | -9% | 225 | 262 | 3.0 MB | 2.0 MB | 0 |  |
| logs: newest 1000 | 174 | 183 | +5% | 220 | 241 | 17.0 MB | 16.1 MB | 0 |  |
| traces: attribute filter | 166 | 145 | -13% | 209 | 206 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: count every 5 seconds | 164 | 136 | -17% | 203 | 177 | 9.0 MB | 7.9 MB | 0 | 🟢 faster |
| logs: newest 100 | 125 | 126 | +1% | 162 | 174 | 2.7 MB | 1.8 MB | 0 |  |
| traces: failed spans | 149 | 125 | -16% | 201 | 157 | 5.9 MB | 5.0 MB | 0 | 🟢 faster |
| logs: count over time by service | 117 | 111 | -4% | 150 | 154 | 2.0 MB | 926.9 KB | 0 |  |
| traces: newest 100 spans | 139 | 111 | -20% | 178 | 149 | 5.0 MB | 4.0 MB | 0 | 🟢 faster |
| services: list | 119 | 103 | -13% | 147 | 132 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| logs: top 100 users | 101 | 94.2 | -6% | 144 | 131 | 1.4 MB | 375.3 KB | 0 |  |
| metrics: average CPU by pod | 104 | 94.2 | -10% | 134 | 121 | 12.0 MB | 10.9 MB | 0 |  |
| traces: open small trace | 75.1 | 73.9 | -2% | 100 | 99.3 | 1.4 MB | 318.8 KB | 0 |  |
| services: top operations | 88.5 | 69.0 | -22% | 113 | 92.1 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 85.0 | 71.2 | -16% | 112 | 91.4 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 69.3 | 59.9 | -14% | 96.2 | 78.8 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: count over time by service | 61.6 | 46.7 | -24% | 78.9 | 66.2 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 46.8 | 34.6 | -26% | 62.5 | 46.7 | 1.4 MB | 378.9 KB | 0 |  |
| services: dependency graph | 20.9 | 20.4 | -2% | 30.2 | 28.5 | 1.2 MB | 148.4 KB | 0 |  |
| fields: trace field names | 58.8 | 19.4 | -67% | 77.3 | 27.9 | 1.7 MB | 591.2 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 20.5 | 17.9 | -13% | 30.5 | 26.3 | 1.4 MB | 344.3 KB | 0 |  |
| fields: log field names | 37.3 | 17.1 | -54% | 52.2 | 23.6 | 1.3 MB | 208.0 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 14.9 | 16.0 | +7% | 21.5 | 23.2 | 1.2 MB | 130.7 KB | 0 |  |
| fields: values of service.name | 15.1 | 15.9 | +5% | 22.6 | 23.0 | 1.2 MB | 130.5 KB | 0 |  |
| fields: metric field names | 13.6 | 13.8 | +2% | 20.5 | 20.7 | 1.1 MB | 121.7 KB | 0 |  |
| metrics: list names | 10.8 | 7.7 | -28% | 16.7 | 15.1 | 1.1 MB | 104.6 KB | 0 |  |
| logs: count over time, cached | 4.0 | 2.3 | -42% | 10.2 | 8.2 | 1.4 MB | 334.9 KB | 0 |  |
| dashboards: list | 3.3 | 2.6 | -22% | 8.7 | 8.1 | 1.1 MB | 89.6 KB | 0 |  |
| alerts: list rules | 2.9 | 2.2 | -26% | 8.3 | 8.0 | 1.1 MB | 88.6 KB | 0 |  |
| saved views: list | 2.6 | 1.9 | -29% | 7.9 | 7.4 | 1.1 MB | 80.8 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 265 ms | 122 ms | -54% |  |
| Peak memory | 432.4 MB | 447.4 MB | +3% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (47,217/s) |  |  |
| Stored metrics |  | 408,000 (208,786/s) |  |  |
| Stored traces |  | 205,529 (39,032/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 9fec44830a2850242bc2bccb1aee0e3923dc95b6
Type: cpu
Time: 2027-01-02 03:58:25 UTC
Duration: 297.13s, Total samples = 262.37s (88.30%)
Showing nodes accounting for 85.59s, 32.62% of 262.37s total
Dropped 3477 nodes (cum <= 1.31s)
Showing top 25 nodes out of 541
      flat  flat%   sum%        cum   cum%
    15.01s  5.72%  5.72%     15.01s  5.72%  internal/runtime/syscall/linux.Syscall6
     9.72s  3.70%  9.43%      9.72s  3.70%  runtime.procyieldAsm
     5.63s  2.15% 11.57%      7.35s  2.80%  internal/sync.(*Mutex).Unlock (inline)
     4.85s  1.85% 13.42%      7.81s  2.98%  runtime.tryDeferToSpanScan
     4.54s  1.73% 15.15%      4.54s  1.73%  runtime.memmove
     3.97s  1.51% 16.66%     78.31s 29.85%  modernc.org/sqlite/lib._yy_reduce
     3.06s  1.17% 17.83%      3.06s  1.17%  runtime.futex
     2.89s  1.10% 18.93%      6.31s  2.41%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.88s  1.10% 20.03%      7.71s  2.94%  runtime.scanObject
     2.86s  1.09% 21.12%      2.86s  1.09%  modernc.org/libc.Xmemcpy
     2.69s  1.03% 22.14%      4.18s  1.59%  modernc.org/sqlite/lib._sqlite3GetToken
     2.59s  0.99% 23.13%      3.24s  1.23%  modernc.org/libc.(*TLS).Alloc
     2.46s  0.94% 24.07%     13.08s  4.99%  internal/sync.(*Mutex).lockSlow
     2.42s  0.92% 24.99%     15.50s  5.91%  internal/sync.(*Mutex).Lock (inline)
     2.20s  0.84% 25.83%      2.23s  0.85%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.11s   0.8% 26.63%      2.53s  0.96%  modernc.org/sqlite/lib._yy_find_shift_action
     2.08s  0.79% 27.43%     78.82s 30.04%  modernc.org/sqlite/lib._sqlite3Parser
     1.97s  0.75% 28.18%      1.97s  0.75%  internal/runtime/maps.memHashAES
     1.80s  0.69% 28.86%      8.31s  3.17%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.72s  0.66% 29.52%     19.73s  7.52%  runtime.mallocgc
     1.71s  0.65% 30.17%      1.97s  0.75%  runtime.step
     1.66s  0.63% 30.80%      1.66s  0.63%  runtime.memclrNoHeapPointers
     1.65s  0.63% 31.43%      2.87s  1.09%  runtime.mallocgcSmallScanNoHeaderSC2
     1.63s  0.62% 32.05%      3.42s  1.30%  modernc.org/memory.(*Allocator).UintptrMalloc
     1.49s  0.57% 32.62%      1.49s  0.57%  modernc.org/sqlite/lib._keywordCode
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 9fec44830a2850242bc2bccb1aee0e3923dc95b6
Type: alloc_space
Time: 2027-01-02 04:00:13 UTC
Showing nodes accounting for 27465.50MB, 61.95% of 44335.79MB total
Dropped 1918 nodes (cum <= 221.68MB)
Showing top 25 nodes out of 289
      flat  flat%   sum%        cum   cum%
 2349.59MB  5.30%  5.30%  4052.69MB  9.14%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2165.85MB  4.89% 10.18%  2165.85MB  4.89%  bytes.Clone (inline)
 2145.84MB  4.84% 15.02%  2145.84MB  4.84%  reflect.growslice
 1911.83MB  4.31% 19.34%  3405.88MB  7.68%  encoding/json/jsontext.(*encoderState).reformatObject
 1793.81MB  4.05% 23.38%  1793.81MB  4.05%  reflect.unsafe_New
 1549.94MB  3.50% 26.88% 13099.65MB 29.55%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1417.84MB  3.20% 30.08%  1603.34MB  3.62%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1364.88MB  3.08% 33.16%  1364.88MB  3.08%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1361.08MB  3.07% 36.23%  1782.61MB  4.02%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
 1259.63MB  2.84% 39.07%  3406.39MB  7.68%  encoding/json/jsontext.(*encoderState).reformatValue
  930.36MB  2.10% 41.16%   930.36MB  2.10%  github.com/json-iterator/go.(*Stream).WriteString
  925.01MB  2.09% 43.25%   928.10MB  2.09%  regexp.(*Regexp).replaceAll
  919.22MB  2.07% 45.32%  1006.22MB  2.27%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  860.30MB  1.94% 47.26%   929.87MB  2.10%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  802.61MB  1.81% 49.07%  1920.99MB  4.33%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  757.21MB  1.71% 50.78%   757.21MB  1.71%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  666.32MB  1.50% 52.29%  2149.98MB  4.85%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  631.39MB  1.42% 53.71%   631.39MB  1.42%  github.com/json-iterator/go.(*Stream).Write
  588.52MB  1.33% 55.04%   935.02MB  2.11%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  572.77MB  1.29% 56.33%   572.77MB  1.29%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  551.01MB  1.24% 57.57%   567.59MB  1.28%  runtime/pprof.printStackRecord
  507.12MB  1.14% 58.72%  1179.24MB  2.66%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  490.01MB  1.11% 59.82%   490.01MB  1.11%  github.com/json-iterator/go.(*Stream).writeByte (inline)
  475.87MB  1.07% 60.89%   475.87MB  1.07%  github.com/klauspost/compress/flate.newFastEnc
  467.51MB  1.05% 61.95%  1040.28MB  2.35%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 678 | 97.2 | 229.2 | 13% | 500,000 | 4.2 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 223 | 270.7 | 473.2 | 12% | 391,824 | 50.9 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 491 | 97.8 | 132 | 10% | 606,777 | 28.8 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 564 | 72.1 | 128 | 8% | 60,467 | 19.8 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1154 | 28 | 137.7 | 6% | 102,893 | 20.9 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 88 | 356.4 | 441.9 | 6% | 79,214 | 153.5 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 696 | 41 | 122.5 | 6% | 205,529 | 12.8 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 6462 | 4.3 | 9 | 6% | 1 | 8.8 KB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1716 | 15.2 | 22 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 382 | 67.1 | 100.9 | 5% | 500,000 | 4.1 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 316 | 80.9 | 110 | 5% | 284,743 | 16.5 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 817 | 28.7 | 85.6 | 5% | 205,529 | 12.7 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2632 | 8.7 | 14 | 5% | 446 | 93.2 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 252 | 86.9 | 114 | 4% | 197,952 | 14.7 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 293 | 73.5 | 94.4 | 4% | 210,485 | 17.1 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.0 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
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
| traces | 1152 | 1116 | 153 | 142 | 38.1 MB | 2482 | 250 |  |
| logs-6h | 1016 | 1056 | 82 | 76 | 38.2 MB | 2051 | 250 |  |
| logs | 1036 | 1020 | 72 | 85 | 32.7 MB | 1876 | 250 |  |
| metrics-6h | 704 | 924 | 66 | 64 | 28.0 MB | 1148 | 168 | 🔴 slower |
| metrics | 692 | 880 | 67 | 47 | 28.0 MB | 1129 | 168 | 🔴 slower |
| alerts | 896 | 812 | 69 | 87 | 33.5 MB | 1459 | 184 |  |
| trace-details | 688 | 716 | 149 | 145 | 49.9 MB | 2939 | 209 |  |
| home | 680 | 700 | 57 | 69 | 24.1 MB | 2943 | 115 |  |
| dashboards | 620 | 696 | 84 | 92 | 28.3 MB | 1037 | 120 |  |
| exceptions | 660 | 656 | 121 | 95 | 24.9 MB | 1693 | 165 |  |
| settings | 528 | 540 | 35 | 40 | 19.9 MB | 901 | 98 |  |
| service-details | 420 | 420 | 160 | 133 | 35.9 MB | 1653 | 233 |  |
| services | 388 | 400 | 86 | 102 | 18.5 MB | 960 | 85 |  |
| service-map | 372 | 276 | 87 | 97 | 17.5 MB | 722 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53244508312/after.traces.png) |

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
Compress/300_bytes-4       162929.0n ±  2%   650.4n ± 26%  -99.60% (p=0.002 n=6)
Compress/20000_bytes-4       309.68µ ± 30%   37.75µ ±  1%  -87.81% (p=0.002 n=6)
Compress/1000000_bytes-4      2.976m ±  2%   2.006m ±  1%  -32.60% (p=0.002 n=6)
geomean                       531.5µ         36.65µ        -93.10%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076779.0 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076789.5 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076968.5 ± 0%   632.0 ± 2%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        526.6       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current                │
                                                                      │    sec/op     │    sec/op      vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               512.2µ ±  6%    510.4µ ± 14%        ~ (p=1.000 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.401µ ±  1%    2.879µ ± 16%  +19.91% (p=0.009 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            513.8µ ±  8%    476.9µ ±  2%   -7.18% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      124.25µ ± 10%    37.58µ ±  1%  -69.75% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1127.4µ ±  1%    346.6µ ±  1%  -69.26% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.223m ±  1%    3.384m ±  1%  -69.85% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    117.39m ±  2%    37.75m ±  2%  -67.84% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.611m ±  2%    2.666m ±  2%  -74.88% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.071m ±  0%    1.018m ±  1%   -5.00% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.43m ±  2%    15.58m ±  1%   -5.13% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          87.51m ±  2%    83.73m ±  4%   -4.33% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.2m ± 10%    122.9m ±  2%   -3.38% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               105.6n ±  1%    108.2n ±  1%   +2.51% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          115.5n ±  1%    117.1n ±  1%   +1.43% (p=0.013 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           165.3n ±  1%    175.5n ±  1%   +6.20% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 906.8n ±  2%    938.1n ±  1%   +3.46% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                             103.0n ±  0%    107.9n ±  1%   +4.81% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                            365.1n ±  1%    358.7n ±  1%   -1.78% (p=0.004 n=6)
GetUniqueSeriesKey/10_labels-4                                           981.7n ±  1%   1004.0n ±  1%   +2.27% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.403µ ±  1%    2.425µ ±  2%        ~ (p=0.093 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.700µ ±  1%    6.752µ ±  1%        ~ (p=0.132 n=6)
BucketCache_ConcurrentOperations-4                                       352.5µ ±  1%    209.3µ ±  3%  -40.62% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.051µ ±  2%    3.124µ ± 10%        ~ (p=0.589 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        72.26µ ±  2%    72.38µ ±  3%        ~ (p=0.589 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       298.9µ ±  2%    296.5µ ±  2%        ~ (p=0.394 n=6)
geomean                                                                  67.83µ          52.36µ        -22.81%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.139 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.818 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.06Ki ± 0%  -30.72% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    381.2Ki ± 0%   287.5Ki ± 0%  -24.59% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.712Mi ± 1%   2.835Mi ± 1%  -23.63% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    39.15Mi ± 7%   32.23Mi ± 5%  -17.66% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.533Mi ± 2%   2.612Mi ± 1%  -26.08% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.290 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.132 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.132 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.88Mi ± 0%   69.90Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.5Ki ± 0%   210.2Ki ± 0%  -14.01% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.29Ki        37.84Ki        -6.07%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60592.5 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.212 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%   -0.01% (p=0.013 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.970 n=6)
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
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current   │
                                           │   sec/op    │
QueryStringToKeysSelectors/simple-4          3.299µ ± 1%
QueryStringToKeysSelectors/complex-4         8.688µ ± 1%
AddLogsCursorCondition-4                     1.037µ ± 1%
StepIntervalForMetric/recommended_1h-4       57.94n ± 0%
StepIntervalForMetric/recommended_24h-4      68.78n ± 4%
StepIntervalForMetric/min_allowed_1h_30s-4   109.3n ± 0%
geomean                                      484.6n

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
PostgresFormatter/JSONExtractString-4     504.0n ±  2%
PostgresFormatter/JSONExtractMapValue-4   236.2n ±  1%
PostgresFormatter/EscapeLikePattern-4     1.738µ ± 13%
geomean                                   591.5n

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
SQLiteFormatter/JSONExtractString-4     175.5n ± 16%   162.9n ± 40%       ~ (p=0.366 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.169µ ± 49%   2.087µ ±  3%  -3.74% (p=0.026 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.974µ ±  5%   1.880µ ± 10%       ~ (p=0.132 n=6)
geomean                                 909.2n         861.5n        -5.25%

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
EvolutionCache_Get/hit-4               2.487µ ±  2%
EvolutionCache_Get/full_miss-4         8.563µ ± 11%
EvolutionCache_Get/expired_refetch-4   5.168µ ±  9%
EvolutionCache_Get/concurrent_hit-4    3.006µ ±  1%
geomean                                4.265µ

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
CachedData_JSONMarshal_10kbuckets-4                      33.76m ± 11%   33.16m ± 16%        ~ (p=0.589 n=6)
CachedData_Clone_10kbuckets-4                            2.000m ± 15%   1.899m ± 14%        ~ (p=0.065 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.607 ±  1%    6.638 ±  2%        ~ (p=0.394 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  151.4m ±  4%   151.9m ±  3%        ~ (p=0.699 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.861 ±  2%    1.862 ±  4%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.044 ±  3%    7.040 ±  3%        ~ (p=0.937 n=6)
FormulaEvaluator_Memory_Reuse-4                          77.13m ±  2%   77.95m ±  2%        ~ (p=0.240 n=6)
FormulaEvaluator_LookupBuilding-4                        341.1m ± 17%   342.6m ± 17%        ~ (p=0.310 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.487 ±  1%    9.414 ±  1%        ~ (p=0.310 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     912.5µ ±  4%   273.2µ ±  2%  -70.07% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   44.02m ±  1%   12.55m ±  3%  -71.49% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            820.5µ ±  1%   813.0µ ±  1%        ~ (p=0.093 n=6)
geomean                                                  118.0m         95.61m        -18.97%

                                                       │   baseline    │               current                │
                                                       │     B/op      │     B/op       vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ± 0%   38.28Mi ± 17%        ~ (p=0.729 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ± 0%   5.877Mi ±  0%        ~ (p=1.000 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ± 0%   674.3Mi ±  0%        ~ (p=0.699 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ± 0%   67.35Mi ±  0%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ± 0%   336.8Mi ±  0%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ± 0%   834.5Mi ±  0%        ~ (p=0.485 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.62Mi ± 0%   19.62Mi ±  0%        ~ (p=0.937 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ± 0%   190.5Mi ±  0%        ~ (p=0.740 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ± 0%   476.8Mi ±  0%   +0.00% (p=0.011 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.6Ki ± 0%   198.2Ki ±  1%  -26.22% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.060Mi ± 6%   9.984Mi ±  7%  -23.56% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             419.6Ki ± 1%   417.8Ki ±  1%        ~ (p=0.180 n=6)
geomean                                                   37.27Mi        35.52Mi         -4.69%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.924 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.368 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.251 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.126 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.130 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.853 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.792 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.113 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.262k ± 0%   1.171k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.93% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   228.35m ± 1%   61.49m ± 1%  -73.07% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


