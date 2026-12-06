package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/himorime/internal/config"
	"github.com/nao1215/himorime/internal/metric"
	"github.com/nao1215/himorime/internal/proc"
)

func TestImportedRuns(t *testing.T) {
	for _, tc := range []struct {
		name, mode, want string
		count            int
	}{
		{"pass", "pass", "", 3}, {"missing", "missing", "metrics.json", 0}, {"invalid", "invalid", "himorime-metrics/1", 0}, {"stale", "stale", "metrics.json", 0}, {"names", "names", "changed since the first run", 0}, {"kind", "kind", "changed since the first run", 0}, {"failed command", "exit", "exited with status", 0}, {"late failure", "late", "changed since the first run", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			b := bench("import", 3, f.command("a", "ok"))
			b.Warmup = 1
			b.MetricsFrom = "${workdir}/metrics.json"
			b.Commands[0].Argv = []string{"fake", "${workdir}/metrics.json"}
			calls := 0
			f.runner.Exec = func(_ context.Context, s proc.Spec, _ proc.Clock) (proc.Result, error) {
				calls++
				p := s.Args[0]
				if _, err := os.Stat(p); !os.IsNotExist(err) {
					t.Fatalf("stale file before run %d: %v", calls, err)
				}
				res := proc.Result{Elapsed: time.Millisecond}
				if tc.mode == "missing" || tc.mode == "stale" && calls > 1 {
					return res, nil
				}
				if tc.mode == "exit" {
					res.ExitCode = 7
					return res, nil
				}
				name, kind := "open", "duration"
				if tc.mode == "names" && calls > 1 || tc.mode == "late" && calls > 2 {
					name = "close"
				}
				if tc.mode == "kind" && calls > 1 {
					kind = "bytes"
				}
				data := fmt.Sprintf(`{"format":"himorime-metrics/1","metrics":[{"name":%q,"kind":%q,"value":%d}]}`, name, kind, calls)
				if tc.mode == "invalid" {
					data = `{"format":"bad"}`
				}
				return res, os.WriteFile(p, []byte(data), 0o600)
			}
			res := f.runner.Measure(t.Context(), b, []Side{f.side})
			m := res.Commands[0].Sides[SideHead]
			if tc.want == "" {
				if m.Failure != nil || len(m.Imported["open"].Samples) != 3 || m.Imported["open"].Samples[0] != 2 || m.Warmups != 1 {
					t.Fatalf("measurement=%+v imported=%+v", m, m.Imported)
				}
			} else if m.Failure == nil || !strings.Contains(m.Failure.Message, tc.want) {
				t.Fatalf("failure=%+v", m.Failure)
			}
			if len(m.Samples) != tc.count {
				t.Errorf("samples=%v", m.Samples)
			}
			for _, im := range m.Imported {
				if len(im.Samples) != len(m.Samples) {
					t.Fatal("partial metric samples")
				}
			}
		})
	}
}

func TestImportedBudgetAndContract(t *testing.T) {
	b := config.Benchmark{Budgets: []config.Budget{{Command: "a", Metric: "open", Imported: true, Threshold: metric.Threshold{Raw: "<= 1ms"}}}}
	values := []metric.ImportedValue{{Name: "open", Kind: "duration", Value: 1}}
	for _, tc := range []struct{ name, side, kind, raw, want string }{
		{"head", "head", "duration", "<= 1ms", ""}, {"wrong unit", "head", "bytes", "<= 1ms", "byte size"}, {"base ignores head budget", "base", "count", "<= 1ms", ""}, {"count", "head", "count", "<= 10", ""}, {"percent", "head", "percent", "<= 120%", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := b
			b.Budgets = append([]config.Budget{}, b.Budgets...)
			b.Budgets[0].Threshold.Raw = tc.raw
			vals := append([]metric.ImportedValue{}, values...)
			vals[0].Kind = tc.kind
			err := checkImported(vals, b, tc.side, "a", &Measurement{})
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("error=%v", err)
			}
		})
	}
	b.Budgets[0].Metric = "absent"
	if err := checkImported(values, b, SideHead, "a", &Measurement{}); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatal(err)
	}
	b.Budgets = nil
	b.Regression.ImportedMinDifference = "1MiB"
	if err := checkImported(values, b, SideHead, "a", &Measurement{}); err == nil {
		t.Fatal("incompatible tolerance accepted")
	}
	m := &Measurement{}
	b.Regression.ImportedMinDifference = ""
	values = append(values, metric.ImportedValue{Name: "frames", Kind: "count", Value: 3})
	if err := checkImported(values, b, SideHead, "a", m); err != nil {
		t.Fatal(err)
	}
	values[0], values[1] = values[1], values[0]
	if err := checkImported(values, b, SideHead, "a", m); err != nil {
		t.Fatal("order changed contract", err)
	}
}

func TestImportedDoesNotRemoveDirectory(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := filepath.Join(f.side.Root, "metrics.json")
	if err := os.Mkdir(p, 0o700); err != nil {
		t.Fatal(err)
	}
	_, fail := f.runner.removeImported(config.Benchmark{MetricsFrom: "metrics.json"}, &sideState{side: f.side})
	if fail == nil {
		t.Fatal("accepted directory")
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal("removed directory", err)
	}
}

func TestImportedSymlinkRemovalPreservesTarget(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	target := filepath.Join(f.side.Root, "target.json")
	link := filepath.Join(f.side.Root, "metrics.json")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	p, fail := f.runner.removeImported(config.Benchmark{MetricsFrom: "metrics.json"}, &sideState{side: f.side})
	if fail != nil || !sameDirEntry(t, p, link) {
		t.Fatalf("remove=%s %+v", p, fail)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "keep" {
		t.Fatalf("target changed: %q %v", data, err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("link not removed: %v", err)
	}
}

func TestImportedRejectsProducerSymlinkEscape(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte(`{"format":"himorime-metrics/1","metrics":[{"name":"x","kind":"count","value":1}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(f.side.Root, "metrics.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	_, fail := f.runner.readImported(link, config.Benchmark{}, &sideState{side: f.side}, &unit{})
	if fail == nil || !strings.Contains(fail.Message, "outside") {
		t.Fatalf("failure=%+v", fail)
	}
}

// sameDirEntry compares two paths whose final element may no longer exist:
// macOS reports temporary directories under /private and Windows may shorten
// them, so the parent directories are resolved before comparing.
func sameDirEntry(t *testing.T, a, b string) bool {
	t.Helper()
	resolve := func(p string) string {
		dir, err := filepath.EvalSymlinks(filepath.Dir(p))
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(dir, filepath.Base(p))
	}
	return resolve(a) == resolve(b)
}
