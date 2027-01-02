<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`ace351fd0`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53260103801).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 50.7 ms | 40.9 ms | -19% |
| Server memory per request, typical | 2.8 MB | 987.8 KB | -66% |
| Failed requests | 0 | 0 |  |
| JavaScript and CSS on every page | 858.5 KB | 860.1 KB | +0% |
| Page load, typical page | 661 ms | 697 ms | +5% |

### Changes

- 🟢 less memory: `alerts: list rules` 1.1 MB → 88.4 KB per request (-92%)
- 🟢 less memory: `dashboards: list` 1.1 MB → 89.3 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.5 MB → 4.4 MB per request (-21%)
- 🟢 faster: `fields: log field names` 33.8 → 15.2 ms (-55%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 205.1 KB per request (-84%)
- 🟢 less memory: `fields: metric field names` 1.1 MB → 118.3 KB per request (-90%)
- 🟢 faster: `fields: trace field names` 52.0 → 17.6 ms (-66%)
- 🟢 less memory: `fields: trace field names` 1.7 MB → 594.4 KB per request (-66%)
- 🟢 less memory: `fields: trace values of service.name` 1.2 MB → 127.9 KB per request (-89%)
- 🟢 faster: `fields: values of service.name` 14.0 → 11.9 ms (-16%)
- 🟢 less memory: `fields: values of service.name` 1.2 MB → 127.5 KB per request (-89%)
- 🟢 faster: `logs: attribute filter` 88.0 → 63.0 ms (-28%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-34%)
- 🟢 faster: `logs: count every 5 seconds` 142 → 124 ms (-13%)
- 🟢 faster: `logs: count over time by service` 110 → 97.0 ms (-12%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 931.6 KB per request (-54%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 354.6 KB per request (-76%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.7 MB per request (-37%)
- 🟢 faster: `logs: rare text search` 43.2 → 29.3 ms (-32%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 375.6 KB per request (-75%)
- and 31 more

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
| dashboards: panel with 4 queries | 503 | 452 | -10% | 620 | 560 | 5.5 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 413 | 414 | +0% | 457 | 501 | 40.7 MB | 40.0 MB | 0 |  |
| traces: open 5000-span trace | 544 | 383 | -30% | 606 | 443 | 121.9 MB | 110.7 MB | 0 | 🟢 faster |
| metrics: request rate by route | 248 | 241 | -3% | 301 | 329 | 1.8 MB | 819.9 KB | 0 |  |
| logs: newest 1000 | 164 | 157 | -5% | 203 | 200 | 16.6 MB | 16.3 MB | 0 |  |
| logs: text search | 172 | 149 | -14% | 215 | 187 | 3.0 MB | 1.9 MB | 0 | 🟢 faster |
| logs: count every 5 seconds | 142 | 124 | -13% | 178 | 163 | 9.0 MB | 7.9 MB | 0 | 🟢 faster |
| traces: attribute filter | 157 | 125 | -20% | 183 | 162 | 6.4 MB | 5.5 MB | 0 | 🟢 faster |
| logs: newest 100 | 117 | 122 | +4% | 154 | 155 | 2.7 MB | 1.7 MB | 0 |  |
| traces: newest 100 spans | 141 | 120 | -15% | 168 | 146 | 5.0 MB | 4.1 MB | 0 | 🟢 faster |
| logs: count over time by service | 110 | 97.0 | -12% | 144 | 133 | 2.0 MB | 931.6 KB | 0 | 🟢 faster |
| traces: failed spans | 123 | 103 | -16% | 162 | 129 | 5.9 MB | 4.9 MB | 0 | 🟢 faster |
| services: list | 113 | 95.6 | -15% | 149 | 120 | 2.4 MB | 1.3 MB | 0 | 🟢 faster |
| logs: top 100 users | 91.8 | 83.0 | -10% | 125 | 117 | 1.4 MB | 358.3 KB | 0 |  |
| metrics: average CPU by pod | 96.0 | 81.5 | -15% | 119 | 99.4 | 11.9 MB | 10.8 MB | 0 | 🟢 faster |
| logs: attribute filter | 88.0 | 63.0 | -28% | 120 | 86.9 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| services: top operations | 83.1 | 65.7 | -21% | 111 | 85.1 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 62.3 | 64.5 | +4% | 86.7 | 82.0 | 1.4 MB | 318.8 KB | 0 |  |
| traces: p99 over time by service | 64.4 | 58.8 | -9% | 83.0 | 79.6 | 2.3 MB | 1.2 MB | 0 |  |
| traces: count over time by service | 52.8 | 44.5 | -16% | 68.1 | 59.3 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: rare text search | 43.2 | 29.3 | -32% | 58.3 | 41.7 | 1.4 MB | 375.6 KB | 0 | 🟢 faster |
| services: dependency graph | 19.7 | 19.0 | -3% | 27.3 | 25.8 | 1.2 MB | 151.7 KB | 0 |  |
| fields: trace field names | 52.0 | 17.6 | -66% | 68.5 | 25.6 | 1.7 MB | 594.4 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 18.1 | 15.7 | -13% | 25.8 | 23.0 | 1.4 MB | 360.7 KB | 0 |  |
| fields: log field names | 33.8 | 15.2 | -55% | 48.6 | 22.1 | 1.3 MB | 205.1 KB | 0 | 🟢 faster |
| fields: values of service.name | 14.0 | 11.9 | -16% | 21.5 | 18.6 | 1.2 MB | 127.5 KB | 0 | 🟢 faster |
| fields: trace values of service.name | 14.1 | 12.3 | -13% | 21.3 | 18.4 | 1.2 MB | 127.9 KB | 0 |  |
| fields: metric field names | 12.5 | 10.8 | -14% | 19.0 | 17.4 | 1.1 MB | 118.3 KB | 0 |  |
| metrics: list names | 7.7 | 6.9 | -11% | 13.7 | 13.6 | 1.1 MB | 104.0 KB | 0 |  |
| logs: count over time, cached | 3.7 | 2.2 | -39% | 8.7 | 7.9 | 1.5 MB | 354.6 KB | 0 |  |
| dashboards: list | 2.9 | 2.2 | -24% | 7.9 | 7.1 | 1.1 MB | 89.3 KB | 0 |  |
| alerts: list rules | 2.4 | 1.9 | -24% | 7.1 | 7.0 | 1.1 MB | 88.4 KB | 0 |  |
| saved views: list | 2.3 | 1.6 | -27% | 6.9 | 6.9 | 1.1 MB | 80.6 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 456 ms | 123 ms | -73% |  |
| Peak memory | 435.3 MB | 438.6 MB | +1% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (50,636/s) |  |  |
| Stored metrics |  | 408,000 (250,406/s) |  |  |
| Stored traces |  | 205,529 (38,005/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: ea9eea2e43a67bfcad941c917366e82cb21fd88c
Type: cpu
Time: 2027-01-02 06:33:42 UTC
Duration: 297.11s, Total samples = 256.08s (86.19%)
Showing nodes accounting for 82.65s, 32.28% of 256.08s total
Dropped 3419 nodes (cum <= 1.28s)
Showing top 25 nodes out of 552
      flat  flat%   sum%        cum   cum%
    14.79s  5.78%  5.78%     14.79s  5.78%  internal/runtime/syscall/linux.Syscall6
     8.72s  3.41%  9.18%      8.72s  3.41%  runtime.procyieldAsm
     4.78s  1.87% 11.05%      6.36s  2.48%  internal/sync.(*Mutex).Unlock (inline)
     4.66s  1.82% 12.87%      7.63s  2.98%  runtime.tryDeferToSpanScan
     4.51s  1.76% 14.63%      4.51s  1.76%  runtime.memmove
     3.51s  1.37% 16.00%     74.45s 29.07%  modernc.org/sqlite/lib._yy_reduce
     3.01s  1.18% 17.17%      3.01s  1.18%  runtime.futex
     2.79s  1.09% 18.26%      7.67s  3.00%  runtime.scanObject
     2.77s  1.08% 19.35%      2.77s  1.08%  modernc.org/libc.Xmemcpy
     2.74s  1.07% 20.42%     12.26s  4.79%  internal/sync.(*Mutex).lockSlow
     2.61s  1.02% 21.43%         3s  1.17%  modernc.org/libc.(*TLS).Alloc
     2.56s     1% 22.43%      4.15s  1.62%  modernc.org/sqlite/lib._sqlite3GetToken
     2.55s     1% 23.43%      2.55s     1%  internal/runtime/maps.memHashAES
     2.36s  0.92% 24.35%      5.55s  2.17%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.23s  0.87% 25.22%      2.31s   0.9%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.13s  0.83% 26.05%      2.54s  0.99%  modernc.org/sqlite/lib._yy_find_shift_action
     2.07s  0.81% 26.86%      2.37s  0.93%  runtime.step
     1.97s  0.77% 27.63%     75.05s 29.31%  modernc.org/sqlite/lib._sqlite3Parser
     1.96s  0.77% 28.40%     14.22s  5.55%  internal/sync.(*Mutex).Lock (inline)
     1.73s  0.68% 29.07%      2.96s  1.16%  runtime.mallocgcSmallScanNoHeaderSC2
     1.68s  0.66% 29.73%      1.68s  0.66%  runtime.memclrNoHeapPointers
     1.65s  0.64% 30.37%      2.40s  0.94%  internal/runtime/maps.(*Iter).Next
     1.64s  0.64% 31.01%      8.46s  3.30%  modernc.org/sqlite/lib._sqlite3VdbeExec
     1.62s  0.63% 31.65%      3.35s  1.31%  modernc.org/memory.(*Allocator).UintptrMalloc
     1.61s  0.63% 32.28%     75.62s 29.53%  modernc.org/sqlite/lib._sqlite3RunParser
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: ea9eea2e43a67bfcad941c917366e82cb21fd88c
Type: alloc_space
Time: 2027-01-02 06:35:29 UTC
Showing nodes accounting for 29.61GB, 61.39% of 48.24GB total
Dropped 1890 nodes (cum <= 0.24GB)
Showing top 25 nodes out of 293
      flat  flat%   sum%        cum   cum%
    2.60GB  5.39%  5.39%     4.52GB  9.37%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    2.31GB  4.79% 10.18%     2.31GB  4.79%  reflect.growslice
    2.30GB  4.76% 14.94%     2.30GB  4.76%  bytes.Clone (inline)
    2.08GB  4.32% 19.25%     3.72GB  7.72%  encoding/json/jsontext.(*encoderState).reformatObject
    1.88GB  3.89% 23.14%     1.88GB  3.89%  reflect.unsafe_New
    1.60GB  3.32% 26.46%    13.98GB 28.98%  github.com/json-iterator/go.(*frozenConfig).Marshal
    1.59GB  3.30% 29.76%     1.82GB  3.78%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
    1.49GB  3.09% 32.85%     1.98GB  4.10%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    1.44GB  2.99% 35.84%     1.44GB  2.99%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    1.39GB  2.88% 38.72%     3.73GB  7.73%  encoding/json/jsontext.(*encoderState).reformatValue
       1GB  2.08% 40.80%     1.01GB  2.09%  regexp.(*Regexp).replaceAll
    0.97GB  2.02% 42.82%     0.97GB  2.02%  github.com/json-iterator/go.(*Stream).WriteString
    0.97GB  2.01% 44.83%     1.06GB  2.20%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
    0.94GB  1.95% 46.78%     1.01GB  2.10%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.90GB  1.86% 48.64%     2.10GB  4.35%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.86GB  1.78% 50.42%     0.86GB  1.78%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.75GB  1.55% 51.97%     2.30GB  4.78%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.66GB  1.37% 53.34%     0.66GB  1.37%  github.com/json-iterator/go.(*Stream).Write
    0.64GB  1.32% 54.66%     0.64GB  1.32%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.61GB  1.26% 55.93%     0.97GB  2.00%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.59GB  1.21% 57.14%     1.34GB  2.78%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
    0.57GB  1.19% 58.33%     0.59GB  1.23%  runtime/pprof.printStackRecord
    0.51GB  1.06% 59.39%     0.51GB  1.06%  github.com/json-iterator/go.(*Stream).writeByte (inline)
    0.50GB  1.04% 60.42%     0.50GB  1.04%  github.com/klauspost/compress/flate.newFastEnc
    0.46GB  0.96% 61.39%     1.10GB  2.28%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 752 | 88.2 | 213.8 | 13% | 500,000 | 4.2 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 243 | 247.5 | 428.8 | 12% | 391,824 | 52.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 527 | 90.4 | 128.7 | 9% | 603,696 | 28.9 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 670 | 62.5 | 129 | 8% | 62,023 | 21.4 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1402 | 22.8 | 110 | 6% | 103,926 | 24.5 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 96 | 321.6 | 405 | 6% | 105,459 | 154.1 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 717 | 40.8 | 124 | 6% | 225,529 | 16.4 MB |
| `SHOW CREATE TABLE signoz_traces.distributed_signoz_index_v3` | 7108 | 3.9 | 8 | 6% | 1 | 8.8 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 296 | 89.9 | 118.5 | 5% | 330,988 | 16.4 MB |
| `WITH quantilesMergeState(?..)(duration_quantiles_state) AS duration_quantiles_state, finalizeAggregation(duration_quantiles_state) AS result SELECT src as paren` | 1920 | 13.6 | 20 | 5% | 1,045 | 4.0 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 404 | 64.8 | 98 | 5% | 500,000 | 4.0 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 885 | 26.8 | 80 | 5% | 225,529 | 12.6 MB |
| `SELECT name, field_context, field_data_type, max(priority) as priority FROM (SELECT attr_name as name, attr_type as field_context, attr_datatype as field_data_t` | 3235 | 7.2 | 11 | 5% | 446 | 93.2 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 292 | 77.5 | 98 | 4% | 164,192 | 12.9 MB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2835 | 7.2 | 14 | 4% | 6,800 | 59.4 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 860.1 KB | +0% |
| All JavaScript | 5.8 MB | 5.9 MB | +2% |
| All CSS | 249.1 KB | 255.3 KB | +3% |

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
| traces | 1076 | 1136 | 183 | 189 | 38.1 MB | 2483 | 250 |  |
| logs-6h | 1004 | 1036 | 105 | 112 | 42.5 MB | 2178 | 250 |  |
| logs | 1004 | 1000 | 109 | 102 | 42.6 MB | 2348 | 250 |  |
| metrics | 724 | 908 | 70 | 80 | 29.0 MB | 1148 | 168 | 🔴 slower |
| metrics-6h | 672 | 880 | 91 | 83 | 29.0 MB | 1149 | 168 | 🔴 slower |
| alerts | 864 | 796 | 104 | 111 | 32.0 MB | 1451 | 184 |  |
| trace-details | 696 | 716 | 153 | 170 | 49.9 MB | 2939 | 209 |  |
| home | 688 | 696 | 75 | 82 | 24.1 MB | 2986 | 116 |  |
| dashboards | 576 | 692 | 99 | 100 | 28.2 MB | 1037 | 120 | 🔴 slower |
| exceptions | 652 | 668 | 110 | 144 | 25.1 MB | 1736 | 166 |  |
| settings | 548 | 560 | 53 | 53 | 18.5 MB | 919 | 98 |  |
| service-details | 436 | 420 | 223 | 212 | 34.3 MB | 1690 | 234 |  |
| services | 400 | 400 | 113 | 118 | 18.4 MB | 960 | 85 |  |
| service-map | 392 | 396 | 100 | 105 | 17.4 MB | 722 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53260103801/after.traces.png) |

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
Compress/300_bytes-4       134441.0n ± 10%   316.9n ±  2%  -99.76% (p=0.002 n=6)
Compress/20000_bytes-4       197.16µ ± 28%   21.59µ ±  2%  -89.05% (p=0.002 n=6)
Compress/1000000_bytes-4      2.131m ± 22%   1.434m ± 21%  -32.71% (p=0.002 n=6)
geomean                       383.7µ         21.41µ        -94.42%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076778.0 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076781.5 ± 0%   497.0 ± 13%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076906.5 ± 0%   599.0 ±  3%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        516.9        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │  baseline   │               current               │
                                                                      │   sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              335.0µ ± 0%   343.6µ ±  1%   +2.57% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.609µ ± 1%   1.637µ ±  1%   +1.77% (p=0.002 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           336.6µ ± 0%   348.9µ ±  0%   +3.65% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      69.42µ ± 0%   26.28µ ± 17%  -62.15% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    710.1µ ± 6%   250.0µ ± 17%  -64.80% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.762m ± 1%   2.464m ±  2%  -63.56% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    71.81m ± 1%   28.55m ±  4%  -60.24% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.425m ± 1%   1.909m ±  1%  -70.28% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           705.8µ ± 1%   737.7µ ±  1%   +4.52% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          10.79m ± 0%   11.23m ±  2%   +4.00% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         56.83m ± 1%   58.72m ±  1%   +3.32% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   81.38m ± 3%   82.49m ±  2%        ~ (p=0.240 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              89.64n ± 1%   90.42n ±  1%   +0.88% (p=0.041 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         84.22n ± 1%   84.23n ±  1%        ~ (p=0.818 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          138.7n ± 2%   138.6n ±  1%        ~ (p=0.972 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                714.8n ± 1%   699.6n ±  1%   -2.12% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            71.57n ± 1%   75.44n ±  1%   +5.41% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           238.1n ± 1%   239.1n ±  1%        ~ (p=0.180 n=6)
GetUniqueSeriesKey/10_labels-4                                          669.5n ± 1%   674.7n ±  1%   +0.78% (p=0.009 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.698µ ± 1%   1.754µ ±  1%   +3.27% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          4.685µ ± 2%   4.700µ ±  2%        ~ (p=0.589 n=6)
BucketCache_ConcurrentOperations-4                                      190.1µ ± 5%   129.1µ ±  4%  -32.08% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.605µ ± 1%   2.367µ ±  2%   -9.12% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       65.93µ ± 2%   62.70µ ±  4%   -4.90% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      358.7µ ± 2%   347.1µ ±  2%   -3.22% (p=0.002 n=6)
geomean                                                                 47.39µ        38.14µ        -19.53%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.294 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.589 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.8Ki ± 0%   287.6Ki ± 0%  -24.47% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.729Mi ± 1%   2.847Mi ± 0%  -23.64% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    42.88Mi ± 4%   32.79Mi ± 2%  -23.54% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.583Mi ± 1%   2.621Mi ± 1%  -26.85% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.818 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.485 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%   +0.01% (p=0.041 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.88Mi ± 0%   69.88Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      246.0Ki ± 1%   210.2Ki ± 0%  -14.54% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.47Ki        37.88Ki        -6.41%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60595.0 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.864 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.552 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.2k ± 0%   144.3k ± 0%        ~ (p=0.108 n=6)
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
QueryStringToKeysSelectors/simple-4          2.665µ ± 1%
QueryStringToKeysSelectors/complex-4         7.143µ ± 0%
AddLogsCursorCondition-4                     725.4n ± 0%
StepIntervalForMetric/recommended_1h-4       40.84n ± 5%
StepIntervalForMetric/recommended_24h-4      45.54n ± 0%
StepIntervalForMetric/min_allowed_1h_30s-4   68.54n ± 0%
geomean                                      347.5n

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
PostgresFormatter/JSONExtractString-4     412.7n ± 13%
PostgresFormatter/JSONExtractMapValue-4   166.8n ±  1%
PostgresFormatter/EscapeLikePattern-4     1.282µ ±  4%
geomean                                   445.3n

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
SQLiteFormatter/JSONExtractString-4     134.8n ± 24%   128.7n ±  1%  -4.53% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.699µ ±  1%   1.704µ ±  1%       ~ (p=0.623 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.593µ ±  3%   1.565µ ± 43%       ~ (p=0.485 n=6)
geomean                                 714.5n         700.0n        -2.03%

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
EvolutionCache_Get/hit-4               1.800µ ± 2%
EvolutionCache_Get/full_miss-4         4.631µ ± 5%
EvolutionCache_Get/expired_refetch-4   3.604µ ± 1%
EvolutionCache_Get/concurrent_hit-4    1.961µ ± 1%
geomean                                2.770µ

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
                                                       │   baseline   │              current               │
                                                       │    sec/op    │   sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                       25.35m ± 3%   25.07m ± 4%        ~ (p=0.485 n=6)
CachedData_Clone_10kbuckets-4                             1.654m ± 1%   1.644m ± 2%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.832 ± 2%    5.785 ± 1%        ~ (p=0.065 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   91.03m ± 3%   92.50m ± 3%        ~ (p=0.132 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.311 ± 4%    1.278 ± 3%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_Complex-4                      6.024 ± 1%    6.002 ± 2%        ~ (p=0.818 n=6)
FormulaEvaluator_Memory_Reuse-4                           46.07m ± 2%   46.64m ± 1%   +1.22% (p=0.041 n=6)
FormulaEvaluator_LookupBuilding-4                         219.9m ± 3%   219.6m ± 3%        ~ (p=0.937 n=6)
FormulaEvaluator_EvaluationOnly-4                          7.971 ± 1%    7.947 ± 1%        ~ (p=0.240 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      559.8µ ± 1%   196.6µ ± 1%  -64.87% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   26.312m ± 4%   9.481m ± 3%  -63.97% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             565.8µ ± 0%   543.6µ ± 0%   -3.94% (p=0.002 n=6)
geomean                                                   83.71m        70.05m       -16.32%

                                                       │   baseline    │               current                │
                                                       │     B/op      │     B/op       vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  6%   35.84Mi ± 14%        ~ (p=0.310 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ±  0%        ~ (p=0.167 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ±  0%        ~ (p=0.589 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.34Mi ±  0%        ~ (p=0.240 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ±  0%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ±  0%        ~ (p=0.818 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ±  0%        ~ (p=0.589 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ±  0%        ~ (p=0.340 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ±  0%        ~ (p=0.887 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     267.5Ki ±  0%   198.1Ki ±  0%  -25.95% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.93Mi ± 21%   10.03Mi ±  4%  -22.42% (p=0.009 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            417.6Ki ±  0%   417.0Ki ±  0%        ~ (p=0.394 n=6)
geomean                                                  37.21Mi         35.33Mi         -5.05%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%        ~ (p=0.251 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.442 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.325 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.846 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.080 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.736 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.773 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.257k ± 0%   1.172k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   149.18m ± 1%   45.76m ± 0%  -69.33% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.36% (p=0.002 n=6)
```

</details>


