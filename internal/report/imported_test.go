package report

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/nao1215/himorime/internal/config"
	"github.com/nao1215/himorime/internal/metric"
	"github.com/nao1215/himorime/internal/runner"
)

func importedResult() runner.BenchmarkResult {
	b := runResult("steps", "", map[string][]time.Duration{"app": samples(time.Millisecond, 12, 0)}, "app")
	b.Benchmark.Regression.Imported = b.Benchmark.Regression.Latency
	b.Benchmark.MetricsFrom = "${workdir}/metrics.json"
	mk := func(v float64) *runner.Measurement {
		m := &runner.Measurement{Samples: samples(time.Millisecond, 12, 0), Imported: map[metric.Name]*runner.ImportedMeasurement{}}
		for name, kind := range map[metric.Name]string{"open": "duration", "rss": "bytes", "frames": "count", "load": "percent"} {
			im := &runner.ImportedMeasurement{Kind: kind}
			for range 12 {
				im.Samples = append(im.Samples, v)
			}
			m.Imported[name] = im
		}
		return m
	}
	b.Commands[0].Sides = map[string]*runner.Measurement{runner.SideHead: mk(200), runner.SideBase: mk(100)}
	return b
}

func TestImportedReports(t *testing.T) {
	b := importedResult()
	b.Benchmark.Budgets = []config.Budget{{Command: "app", Metric: "frames", Imported: true, Aggregation: metric.AggMedian, Threshold: metric.Threshold{Raw: "<= 300"}}}
	for _, mode := range []Mode{ModeRun, ModeCompare} {
		t.Run(string(mode), func(t *testing.T) {
			r := judge(mode, false, b)
			c := r.Suites[0].Benchmarks[0].Commands[0]
			if c.Head.Imported["frames"].Stats.Median != 200 || c.Head.Metrics["frames"] != nil || c.Budgets[0].Status != BudgetPass {
				t.Fatalf("command=%+v", c)
			}
			if mode == ModeCompare && (c.Result != ResultRegression || r.Summary.ExitCode != 1 || c.Comparisons["open"].Verdict != "regression") {
				t.Fatalf("comparison=%+v", c)
			}
			for _, format := range config.Formats() {
				var out bytes.Buffer
				if err := Write(&out, format, r, false); err != nil {
					t.Fatal(err)
				}
				wants := []string{"open", "frames", "imported"}
				if format == config.FormatSamplesCSV {
					// Imported names never collide with built-in ones, so the samples CSV keeps its eight columns.
					wants = wants[:2]
				}
				for _, want := range wants {
					if !strings.Contains(out.String(), want) {
						t.Errorf("%s lacks %s: %s", format, want, out.String())
					}
				}
				if format == config.FormatJSON {
					saved, err := Read(out.Bytes())
					if err != nil {
						t.Fatal(err)
					}
					for _, f := range config.Formats() {
						var rendered bytes.Buffer
						if err := Write(&rendered, f, saved, false); err != nil {
							t.Fatal(err)
						}
						if !strings.Contains(rendered.String(), "open") {
							t.Fatalf("saved %s lost metrics", f)
						}
					}
				}
			}
			if mode == ModeCompare {
				var out bytes.Buffer
				if err := WriteAnnotations(&out, r); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(out.String(), "open (imported)") {
					t.Fatal(out.String())
				}
			}
		})
	}
}

func TestImportedChangesAndKinds(t *testing.T) {
	t.Parallel()
	b := importedResult()
	head := b.Commands[0].Sides[runner.SideHead]
	base := b.Commands[0].Sides[runner.SideBase]
	head.Imported["new"] = head.Imported["frames"]
	delete(head.Imported, "frames")
	for _, im := range head.Imported {
		for i := range im.Samples {
			im.Samples[i] = 100
		}
	}
	r := judge(ModeCompare, false, b)
	c := r.Suites[0].Benchmarks[0].Commands[0]
	if c.Result != ResultPass || c.ImportedChanges["new"] != "added" || c.ImportedChanges["frames"] != "removed" || c.Comparisons["new"] != nil {
		t.Fatalf("changes=%+v command=%+v", c.ImportedChanges, c)
	}
	for _, f := range []config.Format{config.FormatTable, config.FormatMarkdown, config.FormatGitHub, config.FormatCSV} {
		var out bytes.Buffer
		if err := Write(&out, f, r, false); err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{"added", "removed"} {
			if !strings.Contains(strings.ToLower(out.String()), word) {
				t.Errorf("%s lacks %s", f, word)
			}
		}
	}
	base.Imported["open"].Kind = "bytes"
	r = judge(ModeCompare, false, b)
	c = r.Suites[0].Benchmarks[0].Commands[0]
	if c.Result != ResultMetricError || c.Head.Error == nil || r.Summary.ExitCode != 6 {
		t.Fatalf("kind change=%+v", c)
	}
}

func TestImportedToleranceAndGate(t *testing.T) {
	t.Parallel()
	for _, pairing := range []config.Pairing{config.PairingIndependent, config.PairingRounds} {
		b := importedResult()
		b.Benchmark.Regression.Pairing = pairing
		b.Benchmark.Regression.Imported.Gate = false
		r := judge(ModeCompare, false, b)
		if r.Summary.ExitCode != 0 || r.Summary.NotGated.Regression != 4 {
			t.Fatalf("not gated=%+v", r.Summary)
		}
		b.Benchmark.Regression.Imported.Gate = true
		b.Benchmark.Regression.Imported.MaxPercent = 200
		r = judge(ModeCompare, false, b)
		if r.Summary.ExitCode != 0 {
			t.Fatalf("tolerance=%+v", r.Summary)
		}
	}
	b := importedResult()
	b.Benchmark.Budgets = []config.Budget{{Command: "app", Metric: "frames", Imported: true, Aggregation: metric.AggMax, Threshold: metric.Threshold{Raw: "< 200"}}}
	r := judge(ModeRun, false, b)
	if r.Summary.ExitCode != 1 || r.Suites[0].Benchmarks[0].Commands[0].Budgets[0].Status != BudgetFail {
		t.Fatal(r.Summary)
	}
}

func TestImportedLargeFiniteValues(t *testing.T) {
	t.Parallel()
	b := importedResult()
	for _, m := range b.Commands[0].Sides {
		for _, im := range m.Imported {
			for i := range im.Samples {
				im.Samples[i] = 1e308
			}
		}
	}
	for _, mode := range []Mode{ModeRun, ModeCompare} {
		r := judge(mode, false, b)
		var out bytes.Buffer
		if err := WriteJSON(&out, r); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(out.Bytes()); err != nil {
			t.Fatal(err)
		}
		c := r.Suites[0].Benchmarks[0].Commands[0]
		if c.Head.Imported["frames"].Stats.Median != 1e308 {
			t.Fatal(c.Head.Imported["frames"].Stats)
		}
	}
}

func TestImportedScalingPreservesVerdict(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		exponent := rapid.IntRange(-900, 900).Draw(t, "exponent")
		scale := math.Ldexp(1, exponent)
		b := importedResult()
		for _, m := range b.Commands[0].Sides {
			for _, im := range m.Imported {
				for i := range im.Samples {
					im.Samples[i] *= scale
				}
			}
		}
		r := judge(ModeCompare, false, b)
		c := r.Suites[0].Benchmarks[0].Commands[0]
		if c.Comparisons["frames"].Verdict != "regression" || c.Head.Imported["frames"].Stats.Median != 200*scale {
			t.Fatalf("scaled result = %+v", c)
		}
		var out bytes.Buffer
		if err := WriteJSON(&out, r); err != nil {
			t.Fatal(err)
		}
	})
}
