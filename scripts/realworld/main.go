// Command realworld turns the reports of the weekly third-party workflow
// (.github/workflows/thirdparty.yml) into the figures of the Real-world
// suites page:
//
//	go run ./scripts/realworld extract -run <run id> <reports dir> website/data/realworld.json
//	go run ./scripts/realworld render website/data/realworld.json website/static/real-world
//
// extract keeps the median latency and peak RSS from each report, so the figures can be drawn again without the artifact. render
// writes one SVG per suite: one panel per benchmark for latency, and one for
// the peak RSS of the largest input when the suite measures it. The SVGs
// follow the reader's light or dark color scheme.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "realworld:", err)
		os.Exit(1)
	}
}

func run(args []string, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: realworld extract -run <id> <reports dir> <data.json> | render <data.json> <out dir>")
	}
	switch args[0] {
	case "extract":
		fs := flag.NewFlagSet("extract", flag.ContinueOnError)
		fs.SetOutput(stderr)
		runID := fs.String("run", "", "workflow run the reports came from")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 2 || *runID == "" {
			return errors.New("usage: realworld extract -run <id> <reports dir> <data.json>")
		}
		data, err := extract(fs.Arg(0), *runID)
		if err != nil {
			return err
		}
		out, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(fs.Arg(1), append(out, '\n'), 0o644)
	case "render":
		if len(args) != 3 {
			return errors.New("usage: realworld render <data.json> <out dir>")
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var data Data
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("%s: %w", args[1], err)
		}
		return render(data, args[2])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// Data is what the figures are drawn from, kept in website/data/realworld.json.
type Data struct {
	Run    Run     `json:"run"`
	Suites []Suite `json:"suites"`
}

// Run identifies where the numbers were measured.
type Run struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	OS       string `json:"os"`
	CPU      string `json:"cpu"`
	Himorime string `json:"himorime"`
}

// Suite is one directory of bench/thirdparty.
type Suite struct {
	Name       string      `json:"name"`
	Benchmarks []Benchmark `json:"benchmarks"`
}

// Benchmark is one job done by several programs.
type Benchmark struct {
	Name     string    `json:"name"`
	Baseline string    `json:"baseline"`
	Programs []Program `json:"programs"`
}

// Program holds one command's medians; a nil PeakRSS was not measured.
type Program struct {
	Name    string   `json:"name"`
	Latency float64  `json:"latency_ms"`
	PeakRSS *float64 `json:"peak_rss_mib,omitempty"`
}

type report struct {
	HimorimeVersion string `json:"himorime_version"`
	StartedAt       string `json:"started_at"`
	Environment     struct {
		OS       string `json:"os"`
		CPUModel string `json:"cpu_model"`
	} `json:"environment"`
	Suites []struct {
		Benchmarks []struct {
			Name     string `json:"name"`
			Baseline string `json:"baseline"`
			Commands []struct {
				Name string `json:"name"`
				Head *struct {
					Metrics map[string]struct {
						Status string `json:"status"`
						Stats  struct {
							Median float64 `json:"median"`
						} `json:"stats"`
					} `json:"metrics"`
				} `json:"head"`
			} `json:"commands"`
		} `json:"benchmarks"`
	} `json:"suites"`
}

func extract(dir, runID string) (Data, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return Data{}, err
	}
	if len(files) == 0 {
		return Data{}, fmt.Errorf("%s: no reports", dir)
	}
	sort.Strings(files)
	data := Data{Run: Run{ID: runID}}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return Data{}, err
		}
		var r report
		if err := json.Unmarshal(raw, &r); err != nil {
			return Data{}, fmt.Errorf("%s: %w", file, err)
		}
		data.Run.OS, data.Run.CPU, data.Run.Himorime = r.Environment.OS, r.Environment.CPUModel, r.HimorimeVersion
		if len(r.StartedAt) >= 10 {
			data.Run.Date = r.StartedAt[:10]
		}
		suite, err := suiteOf(file, r)
		if err != nil {
			return Data{}, err
		}
		data.Suites = append(data.Suites, suite)
	}
	return data, nil
}

// suiteOf keeps the medians of one report, named after its file.
func suiteOf(file string, r report) (Suite, error) {
	suite := Suite{Name: strings.TrimSuffix(filepath.Base(file), ".json")}
	for _, s := range r.Suites {
		for _, b := range s.Benchmarks {
			bench := Benchmark{Name: b.Name, Baseline: b.Baseline}
			for _, c := range b.Commands {
				if c.Head == nil {
					return Suite{}, fmt.Errorf("%s: %s/%s has no measurement", file, b.Name, c.Name)
				}
				lat, ok := c.Head.Metrics["latency"]
				if !ok || lat.Status != "measured" {
					return Suite{}, fmt.Errorf("%s: %s/%s has no latency", file, b.Name, c.Name)
				}
				p := Program{Name: c.Name, Latency: round(lat.Stats.Median / 1e6)}
				if rss, ok := c.Head.Metrics["peak_rss"]; ok && rss.Status == "measured" {
					v := round(rss.Stats.Median / (1 << 20))
					p.PeakRSS = &v
				}
				bench.Programs = append(bench.Programs, p)
			}
			suite.Benchmarks = append(suite.Benchmarks, bench)
		}
	}
	return suite, nil
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }

const (
	width      = 680.0
	labelWidth = 150.0
	valueWidth = 90.0
	rowHeight  = 24.0
	barHeight  = 14.0
	titleSpace = 30.0
	panelGap   = 18.0
)

// panel is one chart: a title and one bar per program.
type panel struct {
	title    string
	unit     string
	baseline string
	rows     []row
}

type row struct {
	name string
	v    float64
}

func render(data Data, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, s := range data.Suites {
		var panels []panel
		for _, b := range s.Benchmarks {
			p := panel{title: b.Name + ": latency, median", unit: "ms", baseline: b.Baseline}
			for _, prog := range b.Programs {
				p.rows = append(p.rows, row{prog.Name, prog.Latency})
			}
			panels = append(panels, p)
		}
		if last := s.Benchmarks[len(s.Benchmarks)-1]; last.Programs[0].PeakRSS != nil {
			p := panel{title: last.Name + ": peak RSS, median", unit: "MiB", baseline: last.Baseline}
			for _, prog := range last.Programs {
				if prog.PeakRSS != nil {
					p.rows = append(p.rows, row{prog.Name, *prog.PeakRSS})
				}
			}
			panels = append(panels, p)
		}
		svg := drawSVG(s.Name, panels)
		if err := os.WriteFile(filepath.Join(outDir, s.Name+".svg"), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return nil
}

const style = `<style>
text{font-family:system-ui,-apple-system,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;fill:#191919}
.t{font-size:13px;font-weight:600}.l{font-size:12px}.v{font-size:12px;fill:#666666}
.b{fill:#257de0}.a{stroke:#c2c2c2;stroke-width:1}
@media (prefers-color-scheme:dark){text{fill:#efefef}.v{fill:#9c9c9c}.b{fill:#338ced}.a{stroke:#474747}}
</style>`

func drawSVG(name string, panels []panel) string {
	height := 0.0
	for _, p := range panels {
		height += titleSpace + float64(len(p.rows))*rowHeight + panelGap
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-labelledby="title">`+"\n", width, height, width, height)
	fmt.Fprintf(&sb, "<title id=\"title\">%s: median latency and peak RSS of each program</title>\n%s\n", esc(name), style)
	y := 0.0
	for _, p := range panels {
		y = drawPanel(&sb, p, y)
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}

func drawPanel(sb *strings.Builder, p panel, y float64) float64 {
	fmt.Fprintf(sb, `<text class="t" x="0" y="%.1f">%s</text>`+"\n", y+18, esc(p.title))
	y += titleSpace
	maxV := 0.0
	for _, r := range p.rows {
		maxV = math.Max(maxV, r.v)
	}
	scale := (width - labelWidth - valueWidth) / maxV
	top := y
	for _, r := range p.rows {
		label := r.name
		if r.name == p.baseline {
			label += " (baseline)"
		}
		cy := y + rowHeight/2
		fmt.Fprintf(sb, `<text class="l" x="%.1f" y="%.1f" text-anchor="end">%s</text>`+"\n", labelWidth-10, cy+4, esc(label))
		w := math.Max(r.v*scale, 2)
		fmt.Fprintf(sb, `<path class="b" d="%s"><title>%s: median %s</title></path>`+"\n",
			bar(labelWidth, cy-barHeight/2, w, barHeight), esc(r.name), format(r.v, p.unit))
		fmt.Fprintf(sb, `<text class="v" x="%.1f" y="%.1f">%s</text>`+"\n", labelWidth+w+6, cy+4, format(r.v, p.unit))
		y += rowHeight
	}
	fmt.Fprintf(sb, `<line class="a" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+"\n", labelWidth, labelWidth, top, y)
	return y + panelGap
}

// bar is a horizontal bar square at the baseline and rounded at its end.
func bar(x, y, w, h float64) string {
	r := math.Min(4, w/2)
	return fmt.Sprintf("M%.1f %.1fH%.1fQ%.1f %.1f %.1f %.1fV%.1fQ%.1f %.1f %.1f %.1fH%.1fZ",
		x, y, x+w-r, x+w, y, x+w, y+r, y+h-r, x+w, y+h, x+w-r, y+h, x)
}

func format(v float64, unit string) string {
	if unit == "ms" && v >= 1000 {
		return fmt.Sprintf("%.2f s", v/1000)
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f %s", v, unit)
	}
	return fmt.Sprintf("%.1f %s", v, unit)
}

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
