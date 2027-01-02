<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`6367f5fc3`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53220803085).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 63.5 ms | 51.3 ms | -19% |
| Server memory per request, typical | 2.8 MB | 995.9 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 789 ms | 831 ms | +5% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.8 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.9 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.5 MB → 4.4 MB per request (-21%)
- 🟢 faster: `fields: log field names` 39.1 → 15.1 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 201.5 KB per request (-85%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 117.9 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 65.3 → 18.4 ms (-72%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 588.5 KB per request (-66%)
- 🟢 faster: `fields: trace values of service.name` 17.4 → 15.4 ms (-12%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 130.6 KB per request (-89%)
- 🟢 faster: `fields: values of service.name` 15.5 → 13.4 ms (-13%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 127.0 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 110 → 88.5 ms (-20%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 959.3 KB per request (-53%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 345.5 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.8 MB → 1.8 MB per request (-35%)
- 🟢 faster: `logs: rare text search` 50.9 → 36.8 ms (-28%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 377.3 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.0 MB per request (-32%)
- and 28 more

### ⚠️ Worth a look

- `services: dependency graph` returned different data for the same request, in the same version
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
| dashboards: panel with 4 queries | 669 | 619 | -7% | 763 | 743 | 5.5 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 574 | 567 | -1% | 663 | 672 | 40.6 MB | 40.0 MB | 0 |  |
| traces: open 5000-span trace | 801 | 582 | -27% | 854 | 632 | 124.1 MB | 111.7 MB | 0 | 🟢 faster |
| metrics: request rate by route | 322 | 304 | -6% | 403 | 360 | 1.9 MB | 909.7 KB | 0 |  |
| logs: text search | 219 | 209 | -5% | 268 | 252 | 3.0 MB | 2.0 MB | 0 |  |
| logs: count every 5 seconds | 197 | 179 | -9% | 247 | 241 | 9.1 MB | 8.0 MB | 0 |  |
| logs: newest 1000 | 190 | 188 | -1% | 241 | 236 | 16.5 MB | 16.4 MB | 0 |  |
| logs: count over time by service | 150 | 138 | -8% | 210 | 197 | 2.0 MB | 959.3 KB | 0 |  |
| traces: attribute filter | 190 | 153 | -19% | 240 | 187 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| services: list | 165 | 145 | -12% | 208 | 180 | 2.4 MB | 1.4 MB | 0 | 🟢 faster |
| logs: newest 100 | 132 | 131 | -1% | 167 | 168 | 2.8 MB | 1.8 MB | 0 |  |
| logs: top 100 users | 126 | 115 | -9% | 172 | 163 | 1.4 MB | 380.3 KB | 0 |  |
| metrics: average CPU by pod | 125 | 110 | -12% | 152 | 142 | 12.1 MB | 10.9 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 126 | 106 | -17% | 167 | 141 | 5.0 MB | 3.9 MB | 0 | 🟢 faster |
| traces: failed spans | 146 | 111 | -24% | 168 | 139 | 5.9 MB | 4.9 MB | 0 | 🟢 faster |
| logs: attribute filter | 110 | 88.5 | -20% | 131 | 121 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| services: top operations | 108 | 87.6 | -19% | 137 | 118 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 94.7 | 84.8 | -10% | 126 | 111 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 71.8 | 72.8 | +1% | 93.7 | 96.7 | 1.4 MB | 315.6 KB | 0 |  |
| traces: count over time by service | 73.2 | 62.3 | -15% | 90.8 | 82.1 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 50.9 | 36.8 | -28% | 66.2 | 49.1 | 1.4 MB | 377.3 KB | 0 | 🟢 faster |
| services: dependency graph | 24.6 | 23.8 | -3% | 40.5 | 32.6 | 1.2 MB | 150.3 KB | 0 |  |
| fields: trace field names | 65.3 | 18.4 | -72% | 85.8 | 27.6 | 1.7 MB | 588.5 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 21.3 | 18.5 | -13% | 30.9 | 27.3 | 1.4 MB | 348.6 KB | 0 | 🟢 faster |
| fields: log field names | 39.1 | 15.1 | -61% | 56.9 | 23.5 | 1.3 MB | 201.5 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 17.4 | 15.4 | -12% | 24.6 | 22.3 | 1.2 MB | 130.6 KB | 0 | 🟢 faster |
| fields: values of service.name | 15.5 | 13.4 | -13% | 23.3 | 20.3 | 1.2 MB | 127.0 KB | 0 | 🟢 faster |
| fields: metric field names | 13.5 | 11.7 | -14% | 20.5 | 18.4 | 1.1 MB | 117.9 KB | 0 |  |
| metrics: list names | 10.1 | 8.8 | -13% | 16.8 | 14.7 | 1.1 MB | 105.7 KB | 0 |  |
| dashboards: list | 3.6 | 2.8 | -21% | 10.0 | 9.2 | 1.1 MB | 89.9 KB | 0 |  |
| alerts: list rules | 3.2 | 2.2 | -30% | 9.6 | 9.1 | 1.1 MB | 88.8 KB | 0 |  |
| logs: count over time, cached | 4.6 | 2.9 | -37% | 11.1 | 9.0 | 1.5 MB | 345.5 KB | 0 |  |
| saved views: list | 2.8 | 2.0 | -26% | 8.8 | 8.7 | 1.1 MB | 81.1 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 241 ms | 241 ms | +0% |  |
| Peak memory | 436.1 MB | 436.8 MB | +0% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (32,647/s) |  |  |
| Stored metrics |  | 408,000 (163,780/s) |  |  |
| Stored traces |  | 226,058 (17,340/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 369efa8d309a688bb5ca0e61dfbf2437f3ba8eb5
Type: cpu
Time: 2027-01-02 00:14:54 UTC
Duration: 297.12s, Total samples = 247.65s (83.35%)
Showing nodes accounting for 76.36s, 30.83% of 247.65s total
Dropped 3382 nodes (cum <= 1.24s)
Showing top 25 nodes out of 549
      flat  flat%   sum%        cum   cum%
    14.28s  5.77%  5.77%     14.28s  5.77%  internal/runtime/syscall/linux.Syscall6
     7.42s  3.00%  8.76%      7.42s  3.00%  runtime.procyieldAsm
     5.46s  2.20% 10.97%      8.09s  3.27%  runtime.tryDeferToSpanScan
     4.87s  1.97% 12.93%      4.87s  1.97%  runtime.memmove
     3.55s  1.43% 14.37%     70.81s 28.59%  modernc.org/sqlite/lib._yy_reduce
     2.89s  1.17% 15.53%      2.89s  1.17%  runtime.futex
     2.72s  1.10% 16.63%      5.76s  2.33%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.66s  1.07% 17.71%      4.15s  1.68%  modernc.org/sqlite/lib._sqlite3GetToken
     2.50s  1.01% 18.72%      2.50s  1.01%  modernc.org/libc.Xmemcpy
     2.31s  0.93% 19.65%      2.57s  1.04%  modernc.org/libc.(*TLS).Alloc
     2.23s   0.9% 20.55%      3.39s  1.37%  modernc.org/memory.(*Allocator).UintptrMalloc
     2.22s   0.9% 21.45%      8.71s  3.52%  modernc.org/sqlite/lib._sqlite3VdbeExec
     2.14s  0.86% 22.31%      2.14s  0.86%  runtime.memclrNoHeapPointers
     2.06s  0.83% 23.14%      7.79s  3.15%  runtime.scanObject
     1.96s  0.79% 23.93%      2.33s  0.94%  runtime.typePointers.next
     1.91s  0.77% 24.70%     71.41s 28.84%  modernc.org/sqlite/lib._sqlite3Parser
     1.87s  0.76% 25.46%      1.94s  0.78%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.83s  0.74% 26.20%      2.50s  1.01%  modernc.org/sqlite/lib._yy_find_shift_action
     1.82s  0.73% 26.93%     18.79s  7.59%  runtime.mallocgc
     1.80s  0.73% 27.66%      9.83s  3.97%  internal/sync.(*Mutex).lockSlow
     1.67s  0.67% 28.33%      2.04s  0.82%  runtime.step
     1.63s  0.66% 28.99%      1.63s  0.66%  internal/runtime/maps.memHashAES
     1.54s  0.62% 29.61%      1.54s  0.62%  modernc.org/libc.(*TLS).Free
     1.53s  0.62% 30.23%      2.93s  1.18%  runtime.mallocgcSmallScanNoHeaderSC2
     1.49s   0.6% 30.83%      1.49s   0.6%  modernc.org/sqlite/lib._keywordCode
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 369efa8d309a688bb5ca0e61dfbf2437f3ba8eb5
Type: alloc_space
Time: 2027-01-02 00:16:45 UTC
Showing nodes accounting for 23.12GB, 61.22% of 37.77GB total
Dropped 1959 nodes (cum <= 0.19GB)
Showing top 25 nodes out of 302
      flat  flat%   sum%        cum   cum%
    1.87GB  4.96%  4.96%     3.25GB  8.60%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    1.87GB  4.94%  9.90%     1.87GB  4.94%  bytes.Clone (inline)
    1.76GB  4.65% 14.55%     3.08GB  8.15%  encoding/json/jsontext.(*encoderState).reformatObject
    1.72GB  4.56% 19.11%     1.72GB  4.56%  reflect.growslice
    1.52GB  4.03% 23.14%     1.52GB  4.03%  reflect.unsafe_New
    1.28GB  3.40% 26.54%    11.15GB 29.53%  github.com/json-iterator/go.(*frozenConfig).Marshal
    1.20GB  3.17% 29.71%     1.57GB  4.15%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    1.14GB  3.02% 32.73%     3.08GB  8.15%  encoding/json/jsontext.(*encoderState).reformatValue
    1.14GB  3.01% 35.74%     1.31GB  3.47%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
    1.11GB  2.95% 38.68%     1.11GB  2.95%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    0.79GB  2.10% 40.78%     1.85GB  4.90%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.77GB  2.05% 42.83%     0.78GB  2.06%  regexp.(*Regexp).replaceAll
    0.72GB  1.89% 44.73%     0.78GB  2.07%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
    0.71GB  1.88% 46.60%     0.71GB  1.88%  github.com/json-iterator/go.(*Stream).WriteString
    0.66GB  1.76% 48.36%     0.71GB  1.89%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.65GB  1.73% 50.09%     2.01GB  5.32%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.61GB  1.61% 51.70%     0.61GB  1.61%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.51GB  1.36% 53.06%     0.51GB  1.36%  github.com/json-iterator/go.(*Stream).Write
    0.51GB  1.34% 54.40%     0.52GB  1.38%  runtime/pprof.printStackRecord
    0.50GB  1.33% 55.73%     0.50GB  1.33%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.47GB  1.26% 56.99%     0.73GB  1.93%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.42GB  1.10% 58.09%     0.98GB  2.60%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
    0.40GB  1.07% 59.16%     0.56GB  1.48%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
    0.40GB  1.06% 60.22%     0.40GB  1.06%  github.com/klauspost/compress/flate.newFastEnc
    0.38GB     1% 61.22%     0.88GB  2.33%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 537 | 142 | 363.2 | 14% | 500,000 | 4.0 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 193 | 332.3 | 607.8 | 12% | 398,464 | 48.0 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 480 | 102.8 | 136 | 9% | 557,344 | 12.8 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 562 | 83.5 | 234 | 9% | 58,332 | 22.5 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 493 | 72.7 | 215.6 | 7% | 346,058 | 8.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1129 | 31 | 167 | 6% | 85,833 | 12.2 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 71 | 457.2 | 551.5 | 6% | 174,228 | 153.4 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 637 | 45.8 | 150 | 5% | 346,058 | 8.6 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1470 | 19.7 | 26.5 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 308 | 93.2 | 137.6 | 5% | 500,000 | 1.9 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 5793 | 4.8 | 9 | 5% | 1 | 8.8 KB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2900 | 8.8 | 13 | 5% | 446 | 96.6 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 337 | 71.1 | 95.4 | 4% | 386,816 | 16.3 MB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 3821 | 5.9 | 9 | 4% | 6,800 | 46.4 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 240 | 92.7 | 114.1 | 4% | 213,989 | 12.6 MB |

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
| traces | 1408 | 1352 | 286 | 297 | 48.7 MB | 2734 | 250 |  |
| logs | 1244 | 1268 | 148 | 160 | 48.5 MB | 2271 | 250 |  |
| logs-6h | 1212 | 1248 | 157 | 188 | 49.2 MB | 2248 | 250 |  |
| metrics | 804 | 1076 | 97 | 84 | 29.5 MB | 1154 | 168 | 🔴 slower |
| metrics-6h | 808 | 1052 | 90 | 118 | 28.6 MB | 1148 | 168 | 🔴 slower |
| alerts | 1028 | 952 | 167 | 216 | 33.0 MB | 1474 | 184 |  |
| home | 788 | 868 | 101 | 124 | 24.2 MB | 2927 | 116 |  |
| trace-details | 856 | 840 | 235 | 253 | 49.9 MB | 2939 | 209 |  |
| dashboards | 704 | 836 | 130 | 132 | 29.7 MB | 1037 | 120 |  |
| exceptions | 776 | 788 | 189 | 233 | 24.7 MB | 1735 | 165 |  |
| settings | 648 | 636 | 78 | 77 | 18.5 MB | 919 | 98 |  |
| service-details | 500 | 504 | 264 | 230 | 36.9 MB | 1724 | 233 |  |
| services | 460 | 468 | 153 | 165 | 18.7 MB | 960 | 85 |  |
| service-map | 468 | 452 | 168 | 154 | 17.6 MB | 722 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53220803085/after.traces.png) |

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
Compress/300_bytes-4       105548.0n ± 15%   280.6n ±  6%  -99.73% (p=0.002 n=6)
Compress/20000_bytes-4       143.76µ ± 34%   18.82µ ±  2%  -86.91% (p=0.002 n=6)
Compress/1000000_bytes-4      1.691m ±  6%   1.223m ± 20%  -27.68% (p=0.002 n=6)
geomean                       294.9µ         18.62µ        -93.69%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076775.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076778.5 ± 0%   497.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076880.0 ± 0%   573.5 ± 3%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        509.5       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              242.7µ ±  3%   234.7µ ±  1%   -3.29% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.518µ ±  4%   1.522µ ±  2%        ~ (p=0.965 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           244.1µ ±  1%   236.1µ ±  0%   -3.27% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      64.90µ ±  2%   21.39µ ±  2%  -67.04% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    645.2µ ± 32%   214.8µ ± 16%  -66.71% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.388m ±  4%   1.907m ±  1%  -70.14% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    68.47m ± 16%   21.69m ± 12%  -68.32% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.099m ±  1%   1.457m ± 10%  -76.10% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           536.9µ ±  4%   511.0µ ±  3%   -4.83% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          8.730m ±  5%   8.183m ±  1%   -6.27% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         48.31m ±  2%   45.19m ±  1%   -6.46% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   67.81m ± 20%   66.08m ±  2%   -2.55% (p=0.009 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              67.05n ±  3%   66.64n ±  2%        ~ (p=0.937 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         65.15n ±  2%   64.41n ±  1%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          103.2n ± 16%   100.6n ±  1%   -2.52% (p=0.006 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                526.1n ±  9%   519.0n ±  4%        ~ (p=0.180 n=6)
GetUniqueSeriesKey/1_label-4                                            59.23n ± 10%   59.52n ±  3%        ~ (p=0.623 n=6)
GetUniqueSeriesKey/5_labels-4                                           206.7n ± 11%   207.3n ±  4%        ~ (p=0.589 n=6)
GetUniqueSeriesKey/10_labels-4                                          548.4n ±  7%   557.2n ±  2%        ~ (p=0.589 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.340µ ±  6%   1.327µ ± 14%        ~ (p=0.485 n=6)
GetUniqueSeriesKey/50_labels-4                                          3.716µ ±  3%   3.684µ ± 11%        ~ (p=0.589 n=6)
BucketCache_ConcurrentOperations-4                                      182.0µ ±  5%   111.0µ ±  6%  -39.02% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.742µ ±  7%   2.492µ ±  3%   -9.12% (p=0.004 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       47.08µ ±  8%   44.38µ ± 17%        ~ (p=0.065 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      185.2µ ± 10%   178.3µ ±  2%   -3.74% (p=0.015 n=6)
geomean                                                                 38.82µ         29.33µ        -24.45%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.342 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.623 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.06Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ± 0%   287.6Ki ± 0%  -24.45% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.724Mi ± 2%   2.843Mi ± 0%  -23.67% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.28Mi ± 8%   33.30Mi ± 3%  -19.32% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.597Mi ± 1%   2.615Mi ± 0%  -27.30% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.132 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.240 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ± 0%   69.90Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      246.0Ki ± 0%   210.1Ki ± 0%  -14.58% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.42Ki        37.90Ki        -6.23%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.618k ± 0%   5.420k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60595.0 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.535 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.238 n=6)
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
geomean                                                                   335.6         187.5       -44.13%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          2.287µ ±  0%
QueryStringToKeysSelectors/complex-4         6.234µ ±  1%
AddLogsCursorCondition-4                     555.2n ± 16%
StepIntervalForMetric/recommended_1h-4       35.72n ± 12%
StepIntervalForMetric/recommended_24h-4      43.88n ± 12%
StepIntervalForMetric/min_allowed_1h_30s-4   63.58n ±  1%
geomean                                      303.9n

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
PostgresFormatter/JSONExtractString-4     258.4n ±  1%
PostgresFormatter/JSONExtractMapValue-4   122.4n ± 26%
PostgresFormatter/EscapeLikePattern-4     1.055µ ± 54%
geomean                                   321.9n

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
SQLiteFormatter/JSONExtractString-4     93.29n ±  3%   92.48n ± 2%       ~ (p=0.180 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.236µ ±  8%   1.186µ ± 9%       ~ (p=0.589 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.133µ ± 68%   1.131µ ± 5%       ~ (p=0.818 n=6)
geomean                                 507.3n         498.7n       -1.71%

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
EvolutionCache_Get/hit-4               1.484µ ± 1%
EvolutionCache_Get/full_miss-4         3.847µ ± 7%
EvolutionCache_Get/expired_refetch-4   2.995µ ± 2%
EvolutionCache_Get/concurrent_hit-4    1.711µ ± 2%
geomean                                2.326µ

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
CachedData_JSONMarshal_10kbuckets-4                       16.91m ±  3%   16.86m ±  5%        ~ (p=0.699 n=6)
CachedData_Clone_10kbuckets-4                             1.362m ±  9%   1.336m ± 15%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   4.006 ±  2%    3.912 ±  2%   -2.34% (p=0.015 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   84.43m ±  3%   86.22m ±  4%        ~ (p=0.485 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.079 ±  5%    1.079 ±  4%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_Complex-4                      4.116 ±  4%    4.246 ±  5%        ~ (p=0.093 n=6)
FormulaEvaluator_Memory_Reuse-4                           43.03m ±  8%   45.46m ±  5%   +5.65% (p=0.041 n=6)
FormulaEvaluator_LookupBuilding-4                         205.9m ±  3%   207.4m ±  6%        ~ (p=0.310 n=6)
FormulaEvaluator_EvaluationOnly-4                          4.949 ±  1%    5.414 ±  7%   +9.41% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      486.3µ ± 11%   170.5µ ±  8%  -64.93% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   22.932m ±  4%   7.396m ±  1%  -67.75% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             450.8µ ±  3%   468.0µ ±  4%   +3.81% (p=0.002 n=6)
geomean                                                   66.61m         56.46m        -15.24%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  4%   38.28Mi ± 4%        ~ (p=0.485 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.781 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.537 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.455 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      267.9Ki ±  0%   198.2Ki ± 0%  -26.01% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   11.940Mi ± 16%   9.914Mi ± 4%  -16.97% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             418.1Ki ±  0%   417.5Ki ± 1%        ~ (p=0.699 n=6)
geomean                                                   36.97Mi         35.50Mi        -3.99%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.725 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.472 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.989 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.848 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   436.9k ± 0%        ~ (p=0.948 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.535 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.753 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.252k ± 0%   1.168k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.332k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.4k       -51.32%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   124.63m ± 8%   37.53m ± 1%  -69.89% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


