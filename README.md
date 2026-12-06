[![CI](https://github.com/nao1215/himorime/actions/workflows/unit_test.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/unit_test.yml)
[![E2E](https://github.com/nao1215/himorime/actions/workflows/e2e.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/e2e.yml)
[![Lint](https://github.com/nao1215/himorime/actions/workflows/lint.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/lint.yml)
[![Gitleaks](https://github.com/nao1215/himorime/actions/workflows/gitleaks.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/gitleaks.yml)
[![Trivy](https://github.com/nao1215/himorime/actions/workflows/trivy.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/trivy.yml)
[![govulncheck](https://github.com/nao1215/himorime/actions/workflows/security.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/security.yml)
[![Gosec](https://github.com/nao1215/himorime/actions/workflows/gosec.yml/badge.svg)](https://github.com/nao1215/himorime/actions/workflows/gosec.yml)
[![tested with atago](https://img.shields.io/badge/tested%20with-atago-7c3aed?logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI%2BPHBhdGggZmlsbD0iI2ZmZiIgZD0iTTMuNiA0LjIgMTEuOSAxMmwtOC4zIDcuOC0xLjktMi4yTDcuOSAxMiAxLjcgNi40eiIvPjxyZWN0IGZpbGw9IiNmZmYiIHg9IjEyLjYiIHk9IjE3LjIiIHdpZHRoPSI5LjciIGhlaWdodD0iMi44IiByeD0iMS40Ii8%2BPC9zdmc%2B&logoColor=white)](https://github.com/nao1215/atago)
[![measured with himorime](https://img.shields.io/badge/measured%20with-himorime-d9480f?logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI%2BPHBhdGggZmlsbD0ibm9uZSIgc3Ryb2tlPSIjZmZmIiBzdHJva2Utd2lkdGg9IjIuNCIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBkPSJNNC4yIDE4LjVBOSA5IDAgMSAxIDE5LjggMTguNSIvPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSIyLjQiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgZD0iTTEyIDE0LjUgMTYuNSA5Ii8%2BPGNpcmNsZSBmaWxsPSIjZmZmIiBjeD0iMTIiIGN5PSIxNC41IiByPSIyLjIiLz48L3N2Zz4=&logoColor=white)](https://github.com/nao1215/himorime)
[![Go Reference](https://pkg.go.dev/badge/github.com/nao1215/himorime.svg)](https://pkg.go.dev/github.com/nao1215/himorime)
[![GitHub Downloads (all assets, all releases)](https://img.shields.io/github/downloads/nao1215/himorime/total)](https://github.com/nao1215/himorime/releases)
[![License](https://img.shields.io/github/license/nao1215/himorime)](./LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/nao1215/himorime/badge)](https://scorecard.dev/viewer/?uri=github.com/nao1215/himorime)


<p align="center">
  <img src="./doc/images/himorime-logo.jpeg" alt="himorime logo" width="600" />
</p>

himorime measures the latency, throughput, CPU time and peak memory of a command-line program from a YAML suite, and fails CI when a change makes them worse.

On a CI runner, a 10% slowdown hides in the noise between runs, and hyperfine does not build both revisions or judge the difference. himorime keeps benchmarks and budgets in a `himorime.yaml` next to the code. It runs the pull request's base and head in alternating rounds on one machine, so noise hits both, and states how confident it is in each verdict.

- [Budgets](https://nao1215.github.io/himorime/configuration/#metrics-budgets-and-tolerances) such as `p95 <= 100ms` or `peak_rss <= 64MiB`, checked on every run
- [Base-versus-head comparison](https://nao1215.github.io/himorime/regression-detection/) that reports pass, regression, improved or inconclusive
- [Metrics](https://nao1215.github.io/himorime/metrics/) that count child processes too: wall-clock time, records or bytes per second, user and system CPU time, peak RSS
- [A pull request comment](https://nao1215.github.io/himorime/github-actions/) from `himorime ci`, and [JSON, CSV and Markdown reports](https://nao1215.github.io/himorime/reports/)

## First run

```console
$ go run github.com/nao1215/himorime@latest init
```

```console
$ go run github.com/nao1215/himorime@latest run
1 passed · 1 benchmark · exit 0
```

`init` writes a suite with one `git --version` benchmark, a latency budget and the [JSON Schema](https://raw.githubusercontent.com/nao1215/himorime/main/schema/himorime.schema.json) URL for editor completion. Replace the command with your program and commit the file. [Getting started](https://nao1215.github.io/himorime/getting-started/) goes on from here.

## Comparing with the base branch

```console
$ himorime compare --against main
suite: jsonize benchmarks (himorime.yaml)
latency
BENCHMARK     BASE     HEAD      DIFF  CHANGE  CONFIDENCE  TOLERANCE  RESULT
df small    1.84ms   1.89ms  +50.00µs   +2.7%      100.0%       +10%  PASS
df large   14.20ms  16.41ms   +2.21ms  +15.6%       98.1%       +10%  REGRESSION
```

himorime exits with 1 when a budget is exceeded or a regression is confirmed. In GitHub Actions, `himorime ci` compares the pull request with its base, and [setup-himorime](https://github.com/nao1215/setup-himorime) posts a short comment with the result and a link to the full tables. The [GitHub Actions guide](https://nao1215.github.io/himorime/github-actions/) has the workflow.

## Measuring programs you did not write

A suite can measure any command. The suites in [bench/thirdparty](./bench/thirdparty) compare 13 groups of third-party tools and run weekly on a pinned runner. In the JSON suite, jaq is the fastest at 100 MiB, and also the only one whose memory grows with the input:

<p align="center"><img src="./website/static/real-world/json.svg" alt="Median latency of jq, gojq and jaq at 5 MiB and 100 MiB, and their peak RSS at 100 MiB" width="680"></p>

[Real-world suites](https://nao1215.github.io/himorime/real-world/) has the figures for every suite and what each one shows about writing a `himorime.yaml`.

## Install

```shell
go install github.com/nao1215/himorime@latest
```

Homebrew: `brew install --cask nao1215/tap/himorime`. Windows: `scoop bucket add nao1215 https://github.com/nao1215/scoop-bucket`, then `scoop install himorime`. Arch Linux: `yay -S himorime-bin` from the [AUR](https://aur.archlinux.org/packages/himorime-bin). The [release page](https://github.com/nao1215/himorime/releases) has archives and Linux packages.

## Limits

himorime measures whole processes and reads CPU time and memory from the operating system. It does not profile inside a language runtime, and it needs no server and keeps no history between runs. A change it cannot separate from runner noise is reported as inconclusive, which fails the job only with `--fail-on-inconclusive`. For testing a CLI's behavior, use [atago](https://github.com/nao1215/atago). The [comparison page](https://nao1215.github.io/himorime/comparison/) covers hyperfine, benchstat, Bencher and CodSpeed.

## Testing

| Technique | Bug class caught here |
|---|---|
| [Unit tests](./internal) | Wrong parsing, statistics, report rendering and exit codes |
| [CLI E2E with atago](./test/e2e/atago) | Wrong behavior of the built binary: exit codes, output, reports, Git worktrees |
| [Golden files](./internal/report/testdata) | Unintended changes to the Markdown report and job summary that people read in pull requests |
| [Statistical calibration](./internal/stats/calibration_test.go) | False regressions and missed regressions at a known noise level |
| [Metamorphic relations and properties](./internal/stats/properties_test.go) | Verdicts that change with the unit, the better direction or the sample order |
| [Differential testing against /usr/bin/time](./test/differential/rusage_test.go) | Peak RSS and CPU time that look plausible but are wrong: a unit error, user and system time swapped, the starter's memory counted as the command's |
| [Fuzzing](./internal/config/parity_test.go) | Crashes and schema/loader disagreements on arbitrary suites, durations and reports |
| [Mutation testing](./.github/workflows/mutation.yml) | Statistics and threshold code that no test would notice going wrong |

Commands and CI jobs are listed in [CONTRIBUTING](./CONTRIBUTING.md#testing).

## The name

himorime was inspired by atago and named after 火防女 (himorime), the maiden who tends the fire in Demon's Souls.

## Contributors

- [Naohiro CHIKAMATSU](https://github.com/nao1215): code and documentation
- [Rafael Baboni Dominiquini](https://github.com/Dominiquini): the [`himorime-bin`](https://aur.archlinux.org/packages/himorime-bin) AUR package

## License

[MIT](./LICENSE)
