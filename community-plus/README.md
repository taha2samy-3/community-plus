<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.158.0 (`d1c9f2786`), **now** is this fork, branch community-plus (`dedaa80a5`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/community-plus/actions/runs/53127532606).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| JavaScript and CSS on every page | 858.5 KB | 860.0 KB | +0% |
| Page load, typical page | 671 ms | 728 ms | +9% |

### ❌ Problems

- The load test did not finish. See the log of the `system` job.

### Changes

- 🔴 slower: page `metrics` lcp 712 → 964 ms
- 🔴 slower: page `metrics-6h` lcp 664 → 968 ms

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
| traces | 1220 | 1184 | 186 | 192 | 37.9 MB | 2473 | 250 |  |
| logs-6h | 1012 | 1112 | 77 | 123 | 37.7 MB | 2325 | 250 |  |
| logs | 1004 | 1104 | 83 | 94 | 37.8 MB | 2237 | 250 |  |
| metrics-6h | 664 | 968 | 57 | 77 | 29.2 MB | 1126 | 168 | 🔴 slower |
| metrics | 712 | 964 | 55 | 63 | 27.9 MB | 1138 | 168 | 🔴 slower |
| alerts | 856 | 856 | 81 | 95 | 32.2 MB | 1424 | 184 |  |
| dashboards | 584 | 732 | 69 | 101 | 27.9 MB | 1024 | 120 |  |
| trace-details | 732 | 712 | 161 | 143 | 49.8 MB | 2930 | 209 |  |
| home | 660 | 692 | 50 | 68 | 24.2 MB | 2962 | 115 |  |
| exceptions | 684 | 676 | 98 | 95 | 25.8 MB | 1684 | 165 |  |
| settings | 556 | 584 | 46 | 43 | 19.7 MB | 892 | 98 |  |
| service-details | 444 | 428 | 168 | 152 | 36.5 MB | 1680 | 233 |  |
| services | 400 | 408 | 109 | 110 | 18.4 MB | 951 | 85 |  |
| service-map | 392 | 408 | 102 | 102 | 17.5 MB | 713 | 73 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/browser-logs.png)

<details><summary>Before / after screenshots</summary>

| Page | Before | After |
| --- | --- | --- |
| `alerts` | [![before alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.alerts.png) | [![after alerts](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.alerts.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.alerts.png) |
| `dashboards` | [![before dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.dashboards.png) | [![after dashboards](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.dashboards.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.dashboards.png) |
| `exceptions` | [![before exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.exceptions.png) | [![after exceptions](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.exceptions.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.exceptions.png) |
| `home` | [![before home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.home.png) | [![after home](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.home.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.home.png) |
| `logs` | [![before logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.logs.png) | [![after logs](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.logs.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.logs.png) |
| `logs-6h` | [![before logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.logs-6h.png) | [![after logs-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.logs-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.logs-6h.png) |
| `metrics` | [![before metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.metrics.png) | [![after metrics](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.metrics.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.metrics.png) |
| `metrics-6h` | [![before metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.metrics-6h.png) | [![after metrics-6h](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.metrics-6h.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.metrics-6h.png) |
| `service-details` | [![before service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.service-details.png) | [![after service-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.service-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.service-details.png) |
| `service-map` | [![before service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.service-map.png) | [![after service-map](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.service-map.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.service-map.png) |
| `services` | [![before services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.services.png) | [![after services](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.services.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.services.png) |
| `settings` | [![before settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.settings.png) | [![after settings](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.settings.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.settings.png) |
| `trace-details` | [![before trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.trace-details.png) | [![after trace-details](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.trace-details.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.trace-details.png) |
| `traces` | [![before traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/before.traces.png) | [![after traces](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.traces.png)](https://raw.githubusercontent.com/taha2samy-3/community-plus/bench-results/community-plus/53127532606/after.traces.png) |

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
Compress/300_bytes-4       110007.5n ± 20%   303.9n ± 22%  -99.72% (p=0.002 n=6)
Compress/20000_bytes-4       143.76µ ± 24%   17.36µ ±  2%  -87.92% (p=0.002 n=6)
Compress/1000000_bytes-4      1.555m ±  2%   1.063m ±  1%  -31.65% (p=0.002 n=6)
geomean                       290.8µ         17.77µ        -93.89%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076776.0 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076779.0 ± 0%   497.0 ± 11%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076870.5 ± 0%   566.0 ±  0%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        507.3        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline   │               current               │
                                                                      │    sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              226.4µ ±  4%   216.0µ ±  2%   -4.62% (p=0.009 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.409µ ±  2%   1.364µ ±  2%   -3.19% (p=0.004 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           225.4µ ±  0%   226.5µ ± 20%        ~ (p=1.000 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      60.58µ ±  2%   19.19µ ±  1%  -68.33% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    622.3µ ±  9%   176.6µ ±  1%  -71.62% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    5.835m ±  2%   1.726m ±  1%  -70.42% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    61.78m ± 17%   18.94m ±  3%  -69.34% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     5.318m ±  4%   1.306m ±  1%  -75.44% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           473.9µ ± 14%   464.4µ ±  1%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          7.646m ±  6%   7.385m ±  9%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         44.05m ± 13%   40.27m ±  2%   -8.60% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   68.19m ± 19%   59.50m ±  1%  -12.74% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              62.29n ±  4%   60.86n ±  2%   -2.29% (p=0.026 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         58.94n ±  2%   59.13n ±  1%        ~ (p=0.937 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          93.72n ±  2%   92.83n ±  6%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                498.4n ±  3%   484.2n ±  1%   -2.86% (p=0.004 n=6)
GetUniqueSeriesKey/1_label-4                                            53.13n ±  1%   55.49n ±  2%   +4.45% (p=0.002 n=6)
GetUniqueSeriesKey/5_labels-4                                           188.0n ±  2%   196.9n ± 11%   +4.71% (p=0.009 n=6)
GetUniqueSeriesKey/10_labels-4                                          501.6n ±  2%   514.4n ±  2%   +2.55% (p=0.004 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.257µ ± 10%   1.226µ ±  3%        ~ (p=0.082 n=6)
GetUniqueSeriesKey/50_labels-4                                          3.374µ ± 10%   3.410µ ±  1%        ~ (p=0.132 n=6)
BucketCache_ConcurrentOperations-4                                      169.1µ ±  3%   105.2µ ±  3%  -37.79% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.167µ ± 15%   2.351µ ±  4%        ~ (p=0.394 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       39.27µ ±  4%   41.56µ ±  5%   +5.84% (p=0.004 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      154.4µ ±  9%   166.6µ ±  5%   +7.95% (p=0.026 n=6)
geomean                                                                 35.19µ         26.82µ        -23.78%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.119 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.128 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ± 0%   287.6Ki ± 0%  -24.45% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.728Mi ± 2%   2.844Mi ± 0%  -23.71% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.28Mi ± 4%   33.12Mi ± 2%  -19.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.586Mi ± 1%   2.613Mi ± 1%  -27.12% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.615 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.699 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.89Mi ± 0%   69.89Mi ± 0%        ~ (p=0.699 n=6)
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
geomean                                                                 40.41Ki        37.89Ki        -6.24%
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
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    674.5 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.301 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.853 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.379k ± 0%  -59.03% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/querybuilder
                                           │   current    │
                                           │    sec/op    │
QueryStringToKeysSelectors/simple-4          2.136µ ±  1%
QueryStringToKeysSelectors/complex-4         6.056µ ± 12%
AddLogsCursorCondition-4                     514.9n ±  1%
StepIntervalForMetric/recommended_1h-4       33.18n ±  2%
StepIntervalForMetric/recommended_24h-4      40.14n ±  2%
StepIntervalForMetric/min_allowed_1h_30s-4   59.34n ± 14%
geomean                                      284.1n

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
PostgresFormatter/JSONExtractString-4     234.4n ± 1%
PostgresFormatter/JSONExtractMapValue-4   112.4n ± 2%
PostgresFormatter/EscapeLikePattern-4     907.0n ± 2%
geomean                                   288.0n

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
                                      │  baseline   │              current               │
                                      │   sec/op    │    sec/op     vs base              │
SQLiteFormatter/JSONExtractString-4     86.42n ± 2%   85.22n ± 12%       ~ (p=0.065 n=6)
SQLiteFormatter/JSONExtractMapValue-4   1.100µ ± 6%   1.120µ ± 68%       ~ (p=0.485 n=6)
SQLiteFormatter/EscapeLikePattern-4     1.031µ ± 3%   1.009µ ± 16%       ~ (p=0.608 n=6)
geomean                                 460.9n        458.3n        -0.56%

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
EvolutionCache_Get/hit-4               1.374µ ±  3%
EvolutionCache_Get/full_miss-4         3.684µ ± 10%
EvolutionCache_Get/expired_refetch-4   2.791µ ±  1%
EvolutionCache_Get/concurrent_hit-4    1.582µ ±  1%
geomean                                2.174µ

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
CachedData_JSONMarshal_10kbuckets-4                       15.80m ± 4%   15.72m ± 20%        ~ (p=0.699 n=6)
CachedData_Clone_10kbuckets-4                             1.215m ± 5%   1.290m ±  3%   +6.17% (p=0.026 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   3.683 ± 3%    3.721 ±  3%        ~ (p=0.937 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   79.84m ± 6%   78.62m ±  4%        ~ (p=1.000 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  1006.9m ± 4%   984.5m ±  4%        ~ (p=0.132 n=6)
FormulaEvaluator_10k_Series_Complex-4                      3.853 ± 3%    4.013 ±  2%   +4.14% (p=0.009 n=6)
FormulaEvaluator_Memory_Reuse-4                           40.33m ± 3%   43.08m ±  5%   +6.81% (p=0.004 n=6)
FormulaEvaluator_LookupBuilding-4                         197.7m ± 6%   199.0m ±  5%        ~ (p=0.818 n=6)
FormulaEvaluator_EvaluationOnly-4                          4.588 ± 6%    4.720 ±  3%        ~ (p=0.180 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      455.3µ ± 5%   154.5µ ±  2%  -66.07% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   22.319m ± 4%   6.867m ±  3%  -69.23% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             408.9µ ± 3%   436.1µ ±  1%   +6.67% (p=0.002 n=6)
geomean                                                   62.16m        52.50m        -15.54%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       36.84Mi ±  4%   37.56Mi ± 3%        ~ (p=0.485 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.706 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.818 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.34Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.240 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.781 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.229 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.8Ki ±  0%   198.4Ki ± 0%  -26.19% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.636Mi ± 23%   9.709Mi ± 3%  -23.17% (p=0.026 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             418.4Ki ±  0%   417.4Ki ± 0%        ~ (p=0.699 n=6)
geomean                                                   37.04Mi         35.38Mi        -4.48%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.05k ± 0%   30.06k ± 0%        ~ (p=0.686 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.665 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.506 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.515 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.623 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   436.9k ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.214 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.256k ± 0%   1.168k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.332k ± 0%   -2.94% (p=0.002 n=6)
geomean                                                    368.6k        179.4k       -51.32%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline    │              current               │
                             │    sec/op     │   sec/op     vs base               │
WaterfallFromStorableSpans-4   113.11m ± 12%   34.39m ± 1%  -69.59% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.00Mi ± 0%   54.45Mi ± 0%  -26.41% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


