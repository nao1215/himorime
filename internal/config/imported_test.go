package config

import (
	"testing"
)

func TestImportedInheritance(t *testing.T) {
	t.Parallel()
	s := mustParse(t, `version: "1"
name: imported
defaults:
  metrics_from: ${workdir}/default.json
  regression:
    imported: {statistic: mean, max_percent: 7%, gate: false}
benchmarks:
  - name: inherited
    commands: {app: {command: [app], budget: {step: {p99.5: "<= 80ms"}}}}
  - name: overridden
    metrics_from: ${root}/other.json
    regression:
      imported: {statistic: median, gate: true, min_difference: 1ms}
    commands: {app: {command: [app]}}
`)
	a, b := s.Benchmarks[0], s.Benchmarks[1]
	if a.MetricsFrom != "${workdir}/default.json" || a.Regression.Imported.Metric != MetricMean || a.Regression.Imported.Gate || a.Regression.Imported.MaxPercent != 7 || !a.Budgets[0].Imported || a.Budgets[0].Threshold.Raw != "<= 80ms" {
		t.Fatalf("inherited=%+v", a)
	}
	if b.MetricsFrom != "${root}/other.json" || b.Regression.Imported.Metric != MetricMedian || !b.Regression.Imported.Gate || b.Regression.Imported.MaxPercent != 7 || b.Regression.ImportedMinDifference != "1ms" {
		t.Fatalf("override=%+v", b)
	}
}
