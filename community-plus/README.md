<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`dab2180f5`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53346635124).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 55.2 ms | 46.0 ms | -17% |
| Server memory per request, typical | 2.8 MB | 995.3 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.1 KB | +0% |
| Page load, typical page | 489 ms | 503 ms | +3% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.5 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.6 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.5 MB → 4.4 MB per request (-20%)
- 🟢 faster: `fields: log field names` 35.6 → 15.7 ms (-56%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 204.1 KB per request (-84%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 120.3 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 58.4 → 18.1 ms (-69%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 594.1 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 130.2 KB per request (-89%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 128.8 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 84.9 → 69.4 ms (-18%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-35%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 936.5 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 355.7 KB per request (-76%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-36%)
- 🟢 faster: `logs: rare text search` 46.3 → 35.8 ms (-23%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 379.1 KB per request (-74%)
- 🟢 less memory: `logs: text search` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 363.6 KB per request (-74%)
- 🟢 faster: `metrics: average CPU by pod` 104 → 90.8 ms (-12%)
- and 28 more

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
| dashboards: panel with 4 queries | 551 | 514 | -7% | 650 | 617 | 5.5 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 464 | 476 | +2% | 531 | 531 | 40.2 MB | 40.3 MB | 0 |  |
| traces: open 5000-span trace | 620 | 439 | -29% | 673 | 492 | 126.1 MB | 113.0 MB | 0 | 🟢 faster |
| metrics: request rate by route | 273 | 281 | +3% | 360 | 326 | 1.9 MB | 912.2 KB | 0 |  |
| logs: newest 1000 | 188 | 190 | +1% | 243 | 234 | 16.8 MB | 16.4 MB | 0 |  |
| logs: text search | 185 | 172 | -7% | 225 | 205 | 3.0 MB | 2.0 MB | 0 |  |
| traces: attribute filter | 168 | 136 | -19% | 214 | 187 | 6.4 MB | 5.4 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 158 | 136 | -14% | 236 | 185 | 5.0 MB | 4.0 MB | 0 |  |
| logs: count every 5 seconds | 154 | 139 | -9% | 193 | 182 | 9.1 MB | 7.9 MB | 0 |  |
| logs: newest 100 | 134 | 134 | +0% | 171 | 179 | 2.7 MB | 1.8 MB | 0 |  |
| traces: failed spans | 137 | 113 | -18% | 184 | 152 | 5.9 MB | 4.9 MB | 0 | 🟢 faster |
| logs: count over time by service | 118 | 111 | -6% | 163 | 147 | 2.0 MB | 936.5 KB | 0 |  |
| logs: top 100 users | 104 | 93.4 | -10% | 142 | 137 | 1.4 MB | 363.6 KB | 0 |  |
| services: list | 122 | 107 | -12% | 160 | 134 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 104 | 90.8 | -12% | 129 | 115 | 11.9 MB | 10.9 MB | 0 | 🟢 faster |
| services: top operations | 91.5 | 69.9 | -24% | 117 | 94.9 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 76.9 | 75.4 | -2% | 107 | 94.5 | 1.4 MB | 313.2 KB | 0 |  |
| logs: attribute filter | 84.9 | 69.4 | -18% | 121 | 89.0 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 72.5 | 59.9 | -17% | 92.0 | 79.8 | 2.3 MB | 1.3 MB | 0 | 🟢 faster |
| traces: count over time by service | 57.5 | 49.0 | -15% | 74.2 | 65.7 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 46.3 | 35.8 | -23% | 59.3 | 49.6 | 1.4 MB | 379.1 KB | 0 | 🟢 faster |
| services: dependency graph | 20.3 | 20.8 | +2% | 29.5 | 28.6 | 1.2 MB | 148.0 KB | 0 |  |
| metrics: request rate, cached | 18.8 | 18.6 | -1% | 26.0 | 26.7 | 1.4 MB | 359.6 KB | 0 |  |
| fields: trace field names | 58.4 | 18.1 | -69% | 75.2 | 26.0 | 1.7 MB | 594.1 KB | 0 | 🟢 faster |
| fields: log field names | 35.6 | 15.7 | -56% | 49.9 | 23.3 | 1.3 MB | 204.1 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 15.4 | 15.4 | +0% | 22.4 | 22.1 | 1.2 MB | 130.2 KB | 0 |  |
| fields: values of service.name | 13.9 | 14.1 | +1% | 21.6 | 21.6 | 1.2 MB | 128.8 KB | 0 |  |
| fields: metric field names | 13.3 | 12.4 | -6% | 20.2 | 19.6 | 1.1 MB | 120.3 KB | 0 |  |
| metrics: list names | 8.6 | 7.7 | -11% | 14.9 | 14.8 | 1.1 MB | 104.4 KB | 0 |  |
| logs: count over time, cached | 3.8 | 2.5 | -34% | 9.0 | 8.9 | 1.5 MB | 355.7 KB | 0 |  |
| dashboards: list | 3.1 | 2.4 | -23% | 8.7 | 8.1 | 1.1 MB | 89.6 KB | 0 |  |
| alerts: list rules | 2.6 | 1.9 | -27% | 7.9 | 7.7 | 1.1 MB | 88.5 KB | 0 |  |
| saved views: list | 2.5 | 1.9 | -25% | 7.7 | 7.5 | 1.1 MB | 80.9 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 124 ms | 127 ms | +2% |  |
| Peak memory | 429.1 MB | 483.6 MB | +13% | 🔴 slower |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (41,211/s) |  |  |
| Stored metrics |  | 408,000 (170,821/s) |  |  |
| Stored traces |  | 205,529 (37,997/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 8b73443625682c37b14c1b5a44618974fdc229b6
Type: cpu
Time: 2027-01-02 19:35:42 UTC
Duration: 297.12s, Total samples = 258.45s (86.98%)
Showing nodes accounting for 85.57s, 33.11% of 258.45s total
Dropped 3443 nodes (cum <= 1.29s)
Showing top 25 nodes out of 549
      flat  flat%   sum%        cum   cum%
    14.49s  5.61%  5.61%     14.49s  5.61%  internal/runtime/syscall/linux.Syscall6
     9.55s  3.70%  9.30%      9.55s  3.70%  runtime.procyieldAsm
     5.26s  2.04% 11.34%      7.24s  2.80%  internal/sync.(*Mutex).Unlock (inline)
     5.12s  1.98% 13.32%      7.62s  2.95%  runtime.tryDeferToSpanScan
     4.57s  1.77% 15.09%      4.57s  1.77%  runtime.memmove
     3.64s  1.41% 16.49%     78.20s 30.26%  modernc.org/sqlite/lib._yy_reduce
     3.11s  1.20% 17.70%      8.14s  3.15%  runtime.scanObject
     3.02s  1.17% 18.87%      3.02s  1.17%  runtime.futex
     2.78s  1.08% 19.94%      2.78s  1.08%  modernc.org/libc.Xmemcpy
     2.72s  1.05% 20.99%      4.19s  1.62%  modernc.org/sqlite/lib._sqlite3GetToken
     2.71s  1.05% 22.04%     12.94s  5.01%  internal/sync.(*Mutex).lockSlow
     2.62s  1.01% 23.06%     15.57s  6.02%  internal/sync.(*Mutex).Lock (inline)
     2.49s  0.96% 24.02%      5.84s  2.26%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.42s  0.94% 24.96%      2.99s  1.16%  modernc.org/libc.(*TLS).Alloc
     2.36s  0.91% 25.87%      2.70s  1.04%  modernc.org/sqlite/lib._yy_find_shift_action
     2.34s  0.91% 26.78%     78.87s 30.52%  modernc.org/sqlite/lib._sqlite3Parser
     2.16s  0.84% 27.61%      2.21s  0.86%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.15s  0.83% 28.44%      2.15s  0.83%  internal/runtime/maps.memHashAES
     1.89s  0.73% 29.17%      8.46s  3.27%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.88s  0.73% 29.90%     19.53s  7.56%  runtime.mallocgc
     1.81s   0.7% 30.60%      3.62s  1.40%  modernc.org/memory.(*Allocator).UintptrMalloc
     1.80s   0.7% 31.30%      2.18s  0.84%  runtime.step
     1.59s  0.62% 31.91%      2.07s   0.8%  runtime.gcmarknewobject
     1.56s   0.6% 32.52%      1.56s   0.6%  modernc.org/libc.(*TLS).Free
     1.53s  0.59% 33.11%     79.35s 30.70%  modernc.org/sqlite/lib._sqlite3RunParser
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 8b73443625682c37b14c1b5a44618974fdc229b6
Type: alloc_space
Time: 2027-01-02 19:37:30 UTC
Showing nodes accounting for 26.17GB, 61.09% of 42.84GB total
Dropped 2031 nodes (cum <= 0.21GB)
Showing top 25 nodes out of 295
      flat  flat%   sum%        cum   cum%
    2.33GB  5.44%  5.44%     4.03GB  9.40%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    2.06GB  4.81% 10.25%     2.06GB  4.81%  bytes.Clone (inline)
       2GB  4.66% 14.92%        2GB  4.66%  reflect.growslice
    1.90GB  4.43% 19.34%     3.35GB  7.82%  encoding/json/jsontext.(*encoderState).reformatObject
    1.64GB  3.82% 23.17%     1.64GB  3.82%  reflect.unsafe_New
    1.45GB  3.39% 26.55%    12.47GB 29.11%  github.com/json-iterator/go.(*frozenConfig).Marshal
    1.35GB  3.14% 29.70%     1.54GB  3.59%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
    1.32GB  3.07% 32.77%     1.73GB  4.03%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    1.25GB  2.92% 35.69%     1.25GB  2.92%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    1.19GB  2.78% 38.46%     3.35GB  7.82%  encoding/json/jsontext.(*encoderState).reformatValue
    0.91GB  2.14% 40.60%     0.91GB  2.14%  github.com/json-iterator/go.(*Stream).WriteString
    0.88GB  2.05% 42.65%     0.88GB  2.06%  regexp.(*Regexp).replaceAll
    0.87GB  2.03% 44.68%     0.95GB  2.23%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
    0.78GB  1.81% 46.49%     0.84GB  1.95%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.75GB  1.76% 48.25%     1.80GB  4.20%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.72GB  1.69% 49.94%     0.72GB  1.69%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.67GB  1.56% 51.49%     2.01GB  4.68%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.59GB  1.39% 52.88%     0.59GB  1.39%  github.com/json-iterator/go.(*Stream).Write
    0.57GB  1.32% 54.21%     0.88GB  2.06%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.56GB  1.30% 55.51%     0.58GB  1.35%  runtime/pprof.printStackRecord
    0.55GB  1.29% 56.81%     0.55GB  1.29%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.51GB  1.18% 57.98%     1.12GB  2.61%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
    0.49GB  1.14% 59.12%     0.49GB  1.14%  github.com/json-iterator/go.(*Stream).writeByte (inline)
    0.43GB  1.00% 60.12%     0.43GB  1.00%  github.com/klauspost/compress/flate.newFastEnc
    0.41GB  0.96% 61.09%     0.97GB  2.26%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 669 | 99 | 243.4 | 13% | 500,000 | 4.1 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 221 | 278.4 | 480 | 12% | 391,824 | 56.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 462 | 106.5 | 141 | 10% | 643,201 | 32.9 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 564 | 76.1 | 155.7 | 8% | 65,562 | 24.5 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1236 | 25.9 | 123 | 6% | 105,847 | 20.4 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 86 | 361.9 | 425.8 | 6% | 114,863 | 153.5 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 666 | 43.6 | 130.8 | 6% | 225,529 | 17.3 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 6403 | 4.5 | 9 | 6% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 244 | 110.7 | 148.8 | 5% | 340,392 | 17.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 370 | 70.9 | 110.6 | 5% | 500,000 | 4.0 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1700 | 15.3 | 21 | 5% | 1,045 | 4.0 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 798 | 30.9 | 98 | 5% | 225,529 | 16.5 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 2768 | 8.4 | 13 | 5% | 446 | 93.2 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 269 | 83.4 | 109.2 | 4% | 180,688 | 14.6 MB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2505 | 8.2 | 16 | 4% | 6,800 | 59.4 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.1 KB | +0% |
| All JavaScript | 5.8 MB | 5.9 MB | +2% |
| All CSS | 249.1 KB | 255.6 KB | +3% |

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
| traces | 972 | 988 | 95 | 108 | 37.8 MB | 2487 | 250 |  |
| logs-6h | 900 | 896 | 45 | 41 | 36.9 MB | 2105 | 250 |  |
| logs | 892 | 892 | 36 | 37 | 42.5 MB | 2304 | 250 |  |
| metrics | 624 | 852 | 44 | 29 | 20.6 MB | 1109 | 168 | 🔴 slower |
| metrics-6h | 620 | 812 | 44 | 28 | 20.8 MB | 1109 | 168 | 🔴 slower |
| alerts | 768 | 780 | 41 | 63 | 28.6 MB | 1460 | 184 |  |
| dashboards | 508 | 632 | 59 | 50 | 28.2 MB | 1037 | 120 |  |
| exceptions | 596 | 620 | 81 | 70 | 27.1 MB | 1736 | 166 |  |
| home | 588 | 592 | 30 | 36 | 24.1 MB | 2950 | 115 |  |
| trace-details | 236 | 248 | 115 | 120 | 54.8 MB | 3446 | 209 |  |
| services | 376 | 232 | 89 | 74 | 18.5 MB | 960 | 85 | 🟢 faster |
| service-map | 228 | 228 | 65 | 69 | 17.5 MB | 722 | 73 |  |
| settings | 232 | 228 | 22 | 28 | 19.9 MB | 901 | 98 |  |
| service-details | 232 | 224 | 131 | 100 | 36.9 MB | 1691 | 234 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53346635124/after.traces.png) |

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
Compress/300_bytes-4       175372.0n ± 12%   493.1n ± 2%  -99.72% (p=0.002 n=6)
Compress/20000_bytes-4       267.78µ ± 36%   38.28µ ± 1%  -85.70% (p=0.002 n=6)
Compress/1000000_bytes-4      3.008m ± 35%   2.031m ± 0%  -32.48% (p=0.002 n=6)
geomean                       520.8µ         33.72µ       -93.53%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076780.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076787.5 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076967.0 ± 0%   631.0 ± 0%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        526.3       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               516.0µ ± 1%   480.1µ ±  1%   -6.95% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.482µ ± 2%   2.469µ ±  4%        ~ (p=0.818 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            525.9µ ± 1%   487.0µ ±  1%   -7.41% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      127.40µ ± 8%   43.98µ ± 11%  -65.48% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1172.7µ ± 1%   359.5µ ±  1%  -69.34% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.561m ± 1%   3.529m ±  1%  -69.48% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    119.78m ± 2%   38.38m ±  5%  -67.96% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.928m ± 1%   2.629m ±  3%  -75.94% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.085m ± 1%   1.016m ±  0%   -6.34% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.82m ± 4%   15.93m ±  2%   -5.28% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          89.48m ± 1%   84.86m ±  1%   -5.16% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    130.2m ± 4%   125.4m ±  1%   -3.69% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               109.2n ± 1%   108.8n ±  2%        ~ (p=0.712 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          118.0n ± 1%   118.5n ±  1%        ~ (p=1.000 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           169.8n ± 2%   175.2n ±  1%   +3.18% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 924.1n ± 2%   939.5n ±  1%   +1.66% (p=0.026 n=6)
GetUniqueSeriesKey/1_label-4                                             104.6n ± 1%   109.1n ±  1%   +4.30% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                            369.2n ± 1%   363.1n ±  1%   -1.67% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                           1.012µ ± 1%   1.006µ ±  1%        ~ (p=0.126 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.452µ ± 1%   2.460µ ±  1%        ~ (p=0.420 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.874µ ± 1%   6.906µ ± 21%        ~ (p=0.485 n=6)
BucketCache_ConcurrentOperations-4                                       357.4µ ± 3%   212.1µ ±  4%  -40.65% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.285µ ± 1%   3.253µ ±  2%        ~ (p=0.240 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        77.92µ ± 2%   76.49µ ±  7%        ~ (p=0.310 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       322.7µ ± 1%   311.4µ ±  2%   -3.51% (p=0.002 n=6)
geomean                                                                  69.85µ        53.07µ        -24.03%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.368 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.132 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    381.1Ki ± 0%   287.7Ki ± 0%  -24.51% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.693Mi ± 2%   2.841Mi ± 1%  -23.06% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.81Mi ± 6%   32.62Mi ± 5%  -21.98% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.589Mi ± 3%   2.595Mi ± 1%  -27.70% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.372 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.699 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.063 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.90Mi ± 0%   69.87Mi ± 0%        ~ (p=0.394 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.5Ki ± 1%   210.3Ki ± 0%  -13.98% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.41Ki        37.86Ki        -6.33%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60595.5 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.831 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%   -0.01% (p=0.004 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.420 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.380k ± 0%  -58.98% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          3.408µ ±  1%
QueryStringToKeysSelectors/complex-4         8.883µ ±  1%
AddLogsCursorCondition-4                     1.236µ ± 17%
StepIntervalForMetric/recommended_1h-4       58.07n ±  1%
StepIntervalForMetric/recommended_24h-4      68.34n ±  0%
StepIntervalForMetric/min_allowed_1h_30s-4   109.4n ±  0%
geomean                                      503.2n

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
PostgresFormatter/JSONExtractString-4     574.6n ± 26%
PostgresFormatter/JSONExtractMapValue-4   235.5n ± 23%
PostgresFormatter/EscapeLikePattern-4     1.922µ ±  3%
geomean                                   638.2n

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
SQLiteFormatter/JSONExtractString-4     177.7n ±  3%   164.2n ±  0%  -7.54% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.230µ ± 13%   2.126µ ±  3%  -4.66% (p=0.002 n=6)
SQLiteFormatter/EscapeLikePattern-4     2.030µ ±  5%   2.110µ ± 33%       ~ (p=1.000 n=6)
geomean                                 929.9n         903.2n        -2.88%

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
EvolutionCache_Get/hit-4               2.549µ ± 1%
EvolutionCache_Get/full_miss-4         9.175µ ± 7%
EvolutionCache_Get/expired_refetch-4   5.331µ ± 1%
EvolutionCache_Get/concurrent_hit-4    3.115µ ± 2%
geomean                                4.439µ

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
CachedData_JSONMarshal_10kbuckets-4                      34.50m ± 13%   35.10m ±  7%        ~ (p=0.937 n=6)
CachedData_Clone_10kbuckets-4                            2.144m ±  3%   2.144m ±  3%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.787 ±  1%    6.835 ±  1%        ~ (p=0.485 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  152.9m ±  5%   153.0m ±  5%        ~ (p=1.000 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.888 ±  3%    1.896 ±  4%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.278 ±  2%    7.291 ±  1%        ~ (p=0.818 n=6)
FormulaEvaluator_Memory_Reuse-4                          79.59m ±  1%   79.78m ±  3%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                        359.0m ± 15%   347.7m ± 22%        ~ (p=0.394 n=6)
FormulaEvaluator_EvaluationOnly-4                         10.50 ±  5%    10.47 ±  2%        ~ (p=0.394 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     949.0µ ±  4%   267.6µ ±  6%  -71.80% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   45.71m ±  7%   12.81m ±  3%  -71.98% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            857.3µ ±  5%   840.0µ ±  1%   -2.01% (p=0.002 n=6)
geomean                                                  122.8m         99.21m        -19.21%

                                                       │    baseline    │               current                │
                                                       │      B/op      │     B/op       vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ± 10%   38.28Mi ± 18%        ~ (p=0.589 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ±  0%        ~ (p=0.316 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ±  0%        ~ (p=0.589 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ±  0%        ~ (p=1.000 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ±  0%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ±  0%        ~ (p=0.485 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.62Mi ±  0%   19.62Mi ±  0%        ~ (p=0.818 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ±  0%        ~ (p=0.411 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ±  0%        ~ (p=0.310 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.8Ki ±  1%   198.0Ki ±  1%  -26.35% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.004Mi ± 17%   9.977Mi ±  5%  -23.28% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             419.1Ki ±  1%   418.4Ki ±  0%        ~ (p=0.240 n=6)
geomean                                                   37.25Mi         35.52Mi         -4.66%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.05k ± 0%   30.06k ± 0%        ~ (p=0.857 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.121 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.545 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.273 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.405 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.506 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.271 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.277 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.262k ± 0%   1.171k ± 1%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.90% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   235.55m ± 1%   63.06m ± 1%  -73.23% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.36% (p=0.002 n=6)
```

</details>


