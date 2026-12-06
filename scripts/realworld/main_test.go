package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = `{
  "himorime_version": "v1.2.3",
  "started_at": "2026-12-02T11:00:00Z",
  "environment": {"os": "linux", "cpu_model": "Test CPU"},
  "suites": [{"benchmarks": [{
    "name": "large input",
    "baseline": "old",
    "commands": [
      {"name": "old", "head": {"metrics": {
        "latency": {"status": "measured", "stats": {"median": 1500000000}},
        "peak_rss": {"status": "measured", "stats": {"median": 10485760}}}}},
      {"name": "new", "head": {"metrics": {
        "latency": {"status": "measured", "stats": {"median": 75000000}},
        "peak_rss": {"status": "unsupported", "stats": {"median": 0}}}}}
    ]}]}]
}`

func TestExtractAndRender(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tools.json"), []byte(fixture), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := extract(dir, "42")
	if err != nil {
		t.Fatal(err)
	}
	if data.Run != (Run{ID: "42", Date: "2026-12-02", OS: "linux", CPU: "Test CPU", Himorime: "v1.2.3"}) {
		t.Errorf("run = %+v", data.Run)
	}
	progs := data.Suites[0].Benchmarks[0].Programs
	if progs[0].Latency != 1500 || progs[0].PeakRSS == nil || *progs[0].PeakRSS != 10 {
		t.Errorf("old = %+v", progs[0])
	}
	if progs[1].PeakRSS != nil {
		t.Errorf("an unsupported peak RSS was kept: %v", *progs[1].PeakRSS)
	}

	out := t.TempDir()
	if err := render(data, out); err != nil {
		t.Fatal(err)
	}
	svg, err := os.ReadFile(filepath.Join(out, "tools.svg"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"large input: latency, median", "old (baseline)", "1.50 s", "75.0 ms", "large input: peak RSS, median", "10.0 MiB", "prefers-color-scheme:dark"} {
		if !strings.Contains(string(svg), want) {
			t.Errorf("SVG lacks %q", want)
		}
	}
}

func TestExtractRejectsMissingLatency(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	broken := strings.Replace(fixture, `"latency": {"status": "measured", "stats": {"median": 75000000}},`, "", 1)
	if err := os.WriteFile(filepath.Join(dir, "tools.json"), []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := extract(dir, "42"); err == nil || !strings.Contains(err.Error(), "has no latency") {
		t.Fatalf("err = %v, want a missing-latency error", err)
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		v    float64
		unit string
		want string
	}{
		{999.4, "ms", "999 ms"}, {1000, "ms", "1.00 s"}, {74.94, "ms", "74.9 ms"}, {1786, "MiB", "1786 MiB"}, {8.7, "MiB", "8.7 MiB"},
	} {
		if got := format(c.v, c.unit); got != c.want {
			t.Errorf("format(%v, %s) = %q, want %q", c.v, c.unit, got, c.want)
		}
	}
}
