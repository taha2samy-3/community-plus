<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`f831b285f`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53091138240).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| JavaScript and CSS on every page | 858.5 KB | 859.7 KB | +0% |
| Page load, typical page | 1001 ms | 1045 ms | +4% |

### ❌ Problems

- The load test did not finish. See the log of the `system` job.

### Changes

- 🔴 slower: page `metrics` lcp 1072 → 1376 ms
- 🔴 slower: page `metrics-6h` lcp 1044 → 1360 ms
- 🟢 faster: page `alerts` lcp 1312 → 1152 ms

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

### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 858.5 KB | 859.7 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +1% |
| All CSS | 249.1 KB | 251.0 KB | +1% |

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
| traces | 1636 | 1756 | 495 | 397 | 45.8 MB | 2682 | 250 |  |
| logs | 1496 | 1656 | 264 | 304 | 46.9 MB | 2220 | 250 |  |
| logs-6h | 1540 | 1648 | 299 | 292 | 44.7 MB | 2246 | 250 |  |
| metrics | 1072 | 1376 | 207 | 185 | 29.6 MB | 1120 | 168 | 🔴 slower |
| metrics-6h | 1044 | 1360 | 217 | 216 | 29.0 MB | 1144 | 168 | 🔴 slower |
| alerts | 1312 | 1152 | 322 | 391 | 29.1 MB | 1421 | 184 | 🟢 faster |
| dashboards | 1076 | 1052 | 245 | 258 | 25.5 MB | 1025 | 120 |  |
| trace-details | 1052 | 1028 | 378 | 402 | 49.8 MB | 2930 | 209 |  |
| exceptions | 984 | 1012 | 355 | 338 | 25.8 MB | 1726 | 165 |  |
| home | 992 | 996 | 208 | 175 | 23.7 MB | 2946 | 117 |  |
| settings | 812 | 800 | 139 | 137 | 18.6 MB | 1066 | 98 |  |
| service-details | 624 | 612 | 429 | 399 | 36.1 MB | 1680 | 233 |  |
| services | 584 | 584 | 257 | 246 | 18.5 MB | 951 | 85 |  |
| service-map | 564 | 576 | 239 | 230 | 17.5 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53091138240/after.traces.png) |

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
Compress/300_bytes-4       168320.0n ± 23%   489.8n ±  1%  -99.71% (p=0.002 n=6)
Compress/20000_bytes-4       238.94µ ±  1%   37.72µ ±  0%  -84.21% (p=0.002 n=6)
Compress/1000000_bytes-4      3.439m ± 16%   2.312m ± 14%  -32.78% (p=0.002 n=6)
geomean                       517.1µ         34.95µ        -93.24%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076782.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076785.5 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076981.0 ± 0%   651.5 ± 3%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        532.0       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               511.3µ ±  1%   472.7µ ±  1%   -7.55% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.402µ ±  1%   2.417µ ±  3%        ~ (p=0.180 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            512.6µ ±  3%   490.7µ ±  9%        ~ (p=0.394 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      115.98µ ±  1%   37.68µ ±  2%  -67.51% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1271.7µ ± 12%   346.8µ ±  1%  -72.73% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.129m ±  2%   3.362m ±  1%  -69.79% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    117.53m ±  3%   37.72m ±  2%  -67.91% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.844m ±  1%   2.516m ±  1%  -76.80% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           1091.3µ ±  0%   992.1µ ±  1%   -9.09% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.47m ±  2%   15.58m ±  2%   -5.41% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          87.28m ±  5%   83.14m ±  3%   -4.74% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.3m ±  1%   122.3m ±  2%   -3.91% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               112.0n ±  2%   107.1n ±  1%   -4.33% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          122.2n ±  1%   116.3n ±  1%   -4.83% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           175.0n ±  1%   167.9n ±  1%   -4.03% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 975.5n ±  1%   923.9n ±  1%   -5.29% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                             104.6n ±  1%   107.1n ±  0%   +2.39% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                            375.2n ±  1%   355.0n ±  0%   -5.38% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          1030.5n ±  2%   986.2n ±  1%   -4.29% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.539µ ±  4%   2.421µ ±  0%   -4.65% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.907µ ±  2%   6.696µ ±  1%   -3.06% (p=0.004 n=6)
BucketCache_ConcurrentOperations-4                                       351.2µ ±  3%   237.4µ ± 18%  -32.41% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.071µ ±  1%   2.973µ ±  1%   -3.21% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        71.27µ ±  2%   70.90µ ±  2%        ~ (p=0.310 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       289.7µ ±  3%   291.8µ ±  3%        ~ (p=0.310 n=6)
geomean                                                                  69.10µ         51.52µ        -25.44%

                                                                      │   baseline    │                current                │
                                                                      │     B/op      │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ±  0%   127.4Ki ± 0%        ~ (p=0.818 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ±  0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ±  0%   128.5Ki ± 0%        ~ (p=0.370 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ±  0%   21.06Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.8Ki ±  0%   287.6Ki ± 0%  -24.47% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.703Mi ±  1%   2.857Mi ± 0%  -22.83% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    39.14Mi ± 14%   32.34Mi ± 6%  -17.38% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.582Mi ±  1%   2.599Mi ± 1%  -27.45% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ±  0%   213.1Ki ± 0%        ~ (p=0.394 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ±  0%   4.870Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ±  0%   37.97Mi ± 0%        ~ (p=0.093 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ±  0%   69.86Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ±  0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ±  0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ±  0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ±  0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ±  0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ±  0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ±  0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ±  0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ±  0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.2Ki ±  1%   210.2Ki ± 0%  -13.92% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ±  0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ±  0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ±  0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.30Ki         37.85Ki        -6.08%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.15k ± 0%   53.17k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    674.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.537 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.145 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.366 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.380k ± 0%  -58.99% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          3.312µ ±  1%
QueryStringToKeysSelectors/complex-4         8.842µ ± 19%
AddLogsCursorCondition-4                     1.041µ ± 31%
StepIntervalForMetric/recommended_1h-4       58.10n ±  1%
StepIntervalForMetric/recommended_24h-4      68.38n ±  1%
StepIntervalForMetric/min_allowed_1h_30s-4   109.2n ±  0%
geomean                                      486.3n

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
PostgresFormatter/JSONExtractString-4     516.7n ± 21%
PostgresFormatter/JSONExtractMapValue-4   242.1n ± 18%
PostgresFormatter/EscapeLikePattern-4     1.749µ ±  5%
geomean                                   602.6n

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
SQLiteFormatter/JSONExtractString-4     173.6n ±  1%   162.5n ±  1%  -6.45% (p=0.002 n=6)
SQLiteFormatter/JSONExtractMapValue-4   2.093µ ± 20%   2.084µ ±  1%       ~ (p=0.558 n=6)
SQLiteFormatter/EscapeLikePattern-4     2.044µ ± 43%   2.034µ ± 46%       ~ (p=0.818 n=6)
geomean                                 905.7n         883.0n        -2.51%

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
EvolutionCache_Get/hit-4               2.484µ ±  1%
EvolutionCache_Get/full_miss-4         8.388µ ± 14%
EvolutionCache_Get/expired_refetch-4   5.181µ ±  1%
EvolutionCache_Get/concurrent_hit-4    2.997µ ±  1%
geomean                                4.241µ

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
CachedData_JSONMarshal_10kbuckets-4                      33.88m ± 17%   33.27m ±  9%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                            1.941m ± 11%   1.953m ± 14%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.589 ±  2%    6.670 ±  2%        ~ (p=0.093 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  151.9m ±  8%   150.7m ±  4%        ~ (p=0.818 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.861 ±  5%    1.867 ±  6%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.046 ±  2%    7.080 ±  2%        ~ (p=0.394 n=6)
FormulaEvaluator_Memory_Reuse-4                          77.90m ±  1%   78.14m ±  3%        ~ (p=0.485 n=6)
FormulaEvaluator_LookupBuilding-4                        338.7m ± 19%   350.2m ± 11%        ~ (p=0.485 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.478 ±  1%    9.468 ±  2%        ~ (p=0.485 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     935.7µ ±  4%   264.8µ ±  5%  -71.70% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   45.13m ±  3%   12.55m ±  3%  -72.18% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            862.6µ ±  1%   833.5µ ±  2%   -3.37% (p=0.002 n=6)
geomean                                                  118.8m         96.09m        -19.08%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ± 17%   38.28Mi ± 8%        ~ (p=0.937 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.621 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.36Mi ±  0%   67.35Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.62Mi ±  0%   19.61Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.838 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.784 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.6Ki ±  0%   198.6Ki ± 0%  -26.06% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.44Mi ±  3%   10.14Mi ± 8%  -24.58% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            417.8Ki ±  1%   419.8Ki ± 1%        ~ (p=0.394 n=6)
geomean                                                  37.35Mi         35.59Mi        -4.71%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.05k ± 0%   30.06k ± 0%        ~ (p=0.903 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.918 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.760 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.959 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.195 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.762 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.582 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.797 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.262k ± 0%   1.171k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.333k ± 0%   -2.90% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline    │              current               │
                             │    sec/op     │   sec/op     vs base               │
WaterfallFromStorableSpans-4   250.70m ± 23%   61.63m ± 2%  -75.42% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.46Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


