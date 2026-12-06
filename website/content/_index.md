---
description: himorime measures the latency, throughput, CPU time and peak RSS of a command-line program from a YAML suite kept in your repository, checks budgets and fails CI when a change makes it worse.
---

himorime measures how fast and how lean a command-line program is. Benchmarks, budgets and tolerances live in a `himorime.yaml` next to your code, and the same command runs on a laptop and in GitHub Actions. To compare two revisions, it runs them in alternating rounds on one machine, so runner noise hits both, and exits with 1 when a budget is exceeded or a regression is confirmed.

```console
$ himorime compare --against main
suite: jsonize benchmarks (himorime.yaml)
latency
BENCHMARK     BASE     HEAD      DIFF  CHANGE  CONFIDENCE  TOLERANCE  RESULT
df small    1.84ms   1.89ms  +50.00µs   +2.7%      100.0%       +10%  PASS
df large   14.20ms  16.41ms   +2.21ms  +15.6%       98.1%       +10%  REGRESSION

peak rss
BENCHMARK       BASE      HEAD      DIFF  CHANGE  CONFIDENCE  TOLERANCE  RESULT
df small     9.82MiB   9.84MiB  +16.00KiB  +0.2%      100.0%        +5%  PASS
df large    31.40MiB  31.52MiB  +128.00KiB  +0.4%      100.0%        +5%  PASS
```

It measures:

- latency: wall-clock time of each run, with percentiles;
- throughput: work you declare (records, bytes of a file) per second;
- CPU time and utilization: user and system time of the process tree;
- peak RSS: the largest resident memory of any process in the tree.

Each metric can have absolute budgets (`p95 <= 100ms`, `>= 50MiB/s`, `<= 64MiB`) and a tolerance against a Git base revision, judged in the direction that is worse for it.

![Median latency of jq, gojq and jaq at 5 MiB and 100 MiB, and their peak RSS at 100 MiB](real-world/json.svg)

The figure comes from one of the [real-world suites](/real-world/), which measure third-party tools every week: jaq is the fastest of the three at 100 MiB, and the only one whose memory grows with the input.

## Where to go

| I want to | Page |
|---|---|
| try it in a minute | [Getting started](/getting-started/) |
| install it | [Installation](/install/) |
| write a suite | [Configuration](/configuration/) |
| understand what each metric includes | [Metrics](/metrics/) |
| look up commands, flags or exit codes | [Reference](/reference/) |
| choose an output format | [Reports](/reports/) |
| understand PASS, REGRESSION and INCONCLUSIVE | [Regression detection](/regression-detection/) |
| run it on pull requests | [GitHub Actions](/github-actions/) |
| copy a working example | [Cookbook](/cookbook/) |
| compare performance tools | [Comparison](/comparison/) |
| fix a problem | [Troubleshooting](/troubleshooting/) |

## What it does not do

himorime measures whole processes and reads CPU time and peak memory from the operating system. It does not profile or look inside a language runtime, and it keeps no server or result database. It cannot remove a shared runner's noise, so revisions run interleaved and a change it cannot separate from noise is reported as inconclusive. To test that a CLI behaves correctly, use [atago](https://github.com/nao1215/atago).
