package report

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/nao1215/himorime/internal/metric"
	"github.com/nao1215/himorime/internal/runner"
	"github.com/nao1215/himorime/internal/stats"
)

func importedSummaries(m *runner.Measurement, percentiles []metric.Aggregation) map[string]*MetricSummary {
	if m.Imported == nil {
		return nil
	}
	out := map[string]*MetricSummary{}
	for name, im := range m.Imported {
		def := metric.ImportedDef(name, im.Kind)
		ms := &MetricSummary{
			Name: string(name), Kind: im.Kind, Group: "imported",
			Unit: def.Unit(""), Better: string(def.Better), Scope: string(def.Scope),
			Source: "imported", ProcessAggregation: "none", Status: StatusMeasured,
			Samples: append([]float64{}, im.Samples...), Stats: importedStats(im.Samples, percentiles),
		}
		if len(im.Samples) == 0 {
			ms.Status, ms.Reason = StatusFailed, "no successful measured run"
		}
		out[string(name)] = ms
	}
	return out
}

// definition also works for saved reports, without a mutable global registry.
func definition(n metric.Name, unit string) metric.Def {
	if def, ok := metric.Lookup(n); ok {
		return def
	}
	kind := unit
	if unit == "ns" {
		kind = "duration"
	}
	return metric.ImportedDef(n, kind)
}

func commandDefs(c Command) []metric.Def {
	out := metric.Defs()
	imported := map[string]*MetricSummary{}
	for _, m := range []*Measurement{c.Base, c.Head} {
		if m != nil {
			for n, ms := range m.Imported {
				imported[n] = ms
			}
		}
	}
	names := make([]string, 0, len(imported))
	for n := range imported {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		out = append(out, metric.ImportedDef(metric.Name(n), imported[n].Kind))
	}
	return out
}

func suiteDefs(s Suite) []metric.Def {
	out := metric.Defs()
	extra := map[metric.Name]metric.Def{}
	for _, b := range s.Benchmarks {
		for _, c := range b.Commands {
			for _, d := range commandDefs(c) {
				if d.Group == "imported" {
					extra[d.Name] = d
				}
			}
		}
	}
	names := make([]string, 0, len(extra))
	for n := range extra {
		names = append(names, string(n))
	}
	sort.Strings(names)
	for _, n := range names {
		out = append(out, extra[metric.Name(n)])
	}
	return out
}

func commonImported(c *Command, n metric.Name) bool {
	base, head := metricSummary(c.Base, n), metricSummary(c.Head, n)
	if base == nil || head == nil {
		if c.ImportedChanges == nil {
			c.ImportedChanges = map[string]string{}
		}
		change := "added"
		if head == nil {
			change = "removed"
		}
		c.ImportedChanges[string(n)] = change
		return false
	}
	if base.Kind != head.Kind {
		c.Head.Error = &Error{Kind: string(runner.FailMetricCollection), Metric: "imported", Message: fmt.Sprintf("imported metric %s changed kind between base (%s) and head (%s)", n, base.Kind, head.Kind)}
		c.Result = worst(c.Result, ResultMetricError)
		return false
	}
	return true
}

func importedCompactRows(target string, c Command) []compactRow {
	var rows []compactRow
	for _, d := range commandDefs(c) {
		if d.Group != "imported" || c.Comparisons[string(d.Name)] != nil {
			continue
		}
		ms := metricSummary(c.Head, d.Name)
		side := c.Head
		if ms == nil {
			ms = metricSummary(c.Base, d.Name)
			side = c.Base
		}
		label, result := "PASS", ResultPass
		if c.Result.isError() {
			label, result = verdictLabel(c.Result), c.Result
		}
		if change := c.ImportedChanges[string(d.Name)]; change != "" {
			label = strings.ToUpper(change)
		}
		rows = append(rows, compactRow{target: target, metric: d.Label, value: statCell(side, d.Name, medianOf), result: label, verdict: result, reason: ms.Reason, order: compactOrder(result)})
	}
	return rows
}

func markdownImported(sb *strings.Builder, s Suite, level int) {
	var rows [][]string
	for _, b := range s.Benchmarks {
		for _, c := range b.Commands {
			for _, row := range importedCompactRows(b.Name+" / "+c.Name, c) {
				rows = append(rows, []string{row.target, row.metric, row.value, row.result, row.reason})
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(sb, "%s Imported metrics\n\n", heading(level+1))
	githubTable(sb, []string{"Benchmark / command", "Metric", "Median", "Result", "Reason"}, rows)
}

// Scaling by a power of two keeps extreme, finite producer values away from
// overflow in sums and squared deviations without rounding ordinary samples.
func importedScale(series ...[]float64) float64 {
	largest := 0.0
	for _, values := range series {
		for _, v := range values {
			largest = math.Max(largest, v)
		}
	}
	if largest == 0 {
		return 1
	}
	_, exp := math.Frexp(largest)
	if exp > 400 || exp < -400 {
		return math.Ldexp(1, exp-1)
	}
	return 1
}

func scaledSamples(values []float64, scale float64) []float64 {
	if scale == 1 {
		return values
	}
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = v / scale
	}
	return out
}

func importedStats(values []float64, percentiles []metric.Aggregation) *MetricStats {
	scale := importedScale(values)
	st := metricStats(scaledSamples(values, scale), percentiles)
	if st == nil {
		return nil
	}
	st.Min *= scale
	st.Max *= scale
	st.Mean *= scale
	st.Median *= scale
	st.Stddev *= scale
	for p, v := range st.Percentiles {
		st.Percentiles[p] = v * scale
	}
	return st
}

func importedAggregate(values []float64, agg metric.Aggregation) float64 {
	scale := importedScale(values)
	v, _ := stats.Aggregate(scaledSamples(values, scale), agg)
	return v * scale
}
