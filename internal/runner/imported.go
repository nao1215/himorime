package runner

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nao1215/himorime/internal/config"
	"github.com/nao1215/himorime/internal/metric"
)

// ImportedMeasurement keeps the contract established by the first successful
// run, warmups included. Warmup values themselves are never kept.
type ImportedMeasurement struct {
	Kind    string
	Samples []float64
}

func importedFailure(path string, err error) *Failure {
	return &Failure{Kind: FailMetricCollection, Metric: "imported", Message: fmt.Sprintf("metrics_from %s: %v", path, err)}
}

func (r *Runner) removeImported(b config.Benchmark, st *sideState) (string, *Failure) {
	if b.MetricsFrom == "" {
		return "", nil
	}
	p, err := config.Expand(b.MetricsFrom, st.vars, nil)
	if err != nil {
		return "", importedFailure(b.MetricsFrom, err)
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(st.side.Root, filepath.FromSlash(p))
	}
	// Resolve parent symlinks, but remove the leaf itself, never a symlink's
	// target. A command may have left a symlink here on its previous run.
	parent, err := confine(filepath.Dir(p), r.ProjectRoot, st.side.ProjectRoot, st.side.Root, st.side.HeadRoot, st.workdir)
	if err != nil {
		return "", importedFailure(b.MetricsFrom, err)
	}
	p = filepath.Join(parent, filepath.Base(p))
	if info, err := os.Lstat(p); err == nil && info.IsDir() {
		return "", importedFailure(p, fmt.Errorf("expected a file, found a directory"))
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return "", importedFailure(p, err)
	}
	return p, nil
}

func (r *Runner) readImported(p string, b config.Benchmark, st *sideState, u *unit) ([]metric.ImportedValue, *Failure) {
	if p == "" {
		return nil, nil
	}
	// Recheck after the process exits, since it may have replaced the path.
	resolved, err := confine(p, r.ProjectRoot, st.side.ProjectRoot, st.side.Root, st.side.HeadRoot, st.workdir)
	if err != nil {
		return nil, importedFailure(p, err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, importedFailure(p, err)
	}
	if !info.Mode().IsRegular() {
		return nil, importedFailure(p, fmt.Errorf("expected a regular file"))
	}
	data, err := os.ReadFile(resolved) // #nosec G304 -- confined to the suite or benchmark workdir above
	if err != nil {
		return nil, importedFailure(p, err)
	}
	values, err := metric.ParseImported(data)
	if err != nil {
		return nil, importedFailure(p, err)
	}
	if err := checkImported(values, b, st.side.Name, b.Commands[u.command].Name, u.m); err != nil {
		return nil, importedFailure(p, err)
	}
	return values, nil
}

func checkImported(values []metric.ImportedValue, b config.Benchmark, side, command string, m *Measurement) error {
	if m.Imported != nil {
		if len(values) != len(m.Imported) {
			return fmt.Errorf("metric name set changed since the first run")
		}
		for _, v := range values {
			old, ok := m.Imported[v.Name]
			if !ok || old.Kind != v.Kind {
				return fmt.Errorf("metric %q name or kind changed since the first run", v.Name)
			}
		}
		return nil
	}
	kinds := map[metric.Name]string{}
	for _, v := range values {
		kinds[v.Name] = v.Kind
		if raw := b.Regression.ImportedMinDifference; raw != "" {
			if _, _, err := metric.ParseQuantity(metric.ImportedKind(v.Kind), raw); err != nil {
				return fmt.Errorf("regression.imported.min_difference for %s: %w", v.Name, err)
			}
		}
	}
	// Budgets constrain head only: a metric added on head may have a budget.
	if side == SideHead {
		for _, bud := range b.Budgets {
			if !bud.Imported || bud.Command != command {
				continue
			}
			kind, ok := kinds[bud.Metric]
			if !ok {
				return fmt.Errorf("budget names unknown imported metric %q", bud.Metric)
			}
			if _, err := metric.ParseThreshold(metric.ImportedKind(kind), metric.LowerIsBetter, bud.Threshold.Raw); err != nil {
				return fmt.Errorf("budget for %s: %w", bud.Metric, err)
			}
		}
	}
	m.Imported = map[metric.Name]*ImportedMeasurement{}
	for _, v := range values {
		m.Imported[v.Name] = &ImportedMeasurement{Kind: v.Kind}
	}
	return nil
}
