# Performance Testing

Select load for expected traffic, stress for breaking point, spike for sudden surge, soak for long-duration stability. Use k6 where applicable; bind gates to the project's SLA, distinguishing example targets from measured results.

## k6 Load Test

Reference stages (`duration: target users`): `30s:20`, `1m:20`, `30s:0`. Check HTTP 200 and individual response time <200ms, with 1s iteration sleep.

## Stress Test

Reference stages: `2m:100`, `5m:100`, `2m:200`, `5m:200`, `2m:0`.

## Spike Test

Reference stages: `10s:10`, `1m:10`, `10s:200`, `3m:200`, `10s:10`, `3m:10`, `10s:0`.

## API Testing with Auth

Authenticate in setup using test credentials; return token to iterations and send `Authorization: Bearer <token>` on protected requests.

## Thresholds Reference

| k6 metric | Reference gate |
|---|---|
| `http_req_duration` | `p(95)<500`, `p(99)<1000` (milliseconds) |
| `http_req_failed` | `rate<0.01` (under 1% failures) |
| `http_reqs` | `rate>100` (requests/second) |
| `http_req_duration{name:login}` | `p(95)<200` |

Report endpoint p50/p95/p99 per [report format](test-reports.md#test-report-template).

## Vetting a Measured Number

Before reporting or acting on a speedup, regression, throughput or latency, write the claim as it would ship ("export p50 30% faster on the 60k-row dataset") and answer each question with evidence from a run, never from reading the code. A quick ballpark the user asked for needs one run plus questions 4 and 7, labeled as one run; a choice between options is never a ballpark.

1. **Why not double?** Name the limiter: CPU per process, a profiler (`go tool pprof`, `perf`) in a run you do not report, I/O wait. If the load generator saturates first, you measured the load generator.
2. **Was it tuned?** Both sides run as production does: release build, production flags, pool sizes, cache warmth, same data and versions. A limiter that is a setting (debug build, commit per row, missing index) means that side is untuned; tune and remeasure before picking a winner.
3. **Did it break limits?** Do the arithmetic against disk, network and core capacity. Removing a piece that takes 10% of the run speeds it up by at most about 11%; a result past a limit measured a cache, a no-op or a bug.
4. **Did it error?** Count failures and non-success responses and check outputs are correct. Rejections are fast, timeouts slow; add the count when the script lacks one.
5. **Does it reproduce?** At least 5 runs per side, alternating A, B, A, B. Report median and range; a gap inside run-to-run variation is no measurable difference.
6. **Does it matter?** Measure the end-to-end path a user waits on next to any micro result, and give the micro result as a share of it.
7. **Did it even happen?** Confirm the work ran inside the timed region: rows written, response read, result used. Unconsumed iterators, unawaited calls and optimized-away results time nothing.

Lead the report with the verdict (faster, slower, no measurable difference, inconclusive), then the number with unit, run count, range and limiter: `p50 41 ms -> 33 ms, median of 7 runs per side, range 32-35 ms, bound by JSON decoding on one core`. Inconclusive when the limiter is unnamed, a side ran untuned, or questions 4 or 7 went unchecked; name the gap.

Adapted from the `benchmark-checklist` skill of cursor/plugins pstack (MIT).
