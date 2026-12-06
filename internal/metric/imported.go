package metric

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/nao1215/himorime/schema"
)

// MetricsFormat identifies the strict command-written JSON contract.
const MetricsFormat = "himorime-metrics/1"

// ImportedValue is one command-reported value in its kind's canonical unit.
type ImportedValue struct {
	Name  Name    `json:"name"`
	Kind  string  `json:"kind"`
	Value float64 `json:"value"`
}

// ImportedKind maps the wire kind to its physical kind.
func ImportedKind(s string) Kind {
	switch s {
	case "duration":
		return KindDuration
	case "bytes":
		return KindBytes
	case "percent":
		return KindPercent
	case "count":
		return KindCount
	}
	return 0
}

// ImportedDef describes a metric supplied by the measured command.
func ImportedDef(n Name, kind string) Def {
	return Def{Name: n, Group: "imported", Kind: ImportedKind(kind), Better: LowerIsBetter, Scope: "command", Label: string(n) + " (imported)", Comparable: true}
}

var importedSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema.Metrics))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(schema.MetricsURL, doc); err != nil {
		return nil, err
	}
	return c.Compile(schema.MetricsURL)
})

// ParseImported validates the embedded schema before decoding. Uniqueness by
// name is checked here because JSON Schema uniqueItems compares whole objects.
func ParseImported(data []byte) ([]ImportedValue, error) {
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid metrics JSON: %w", err)
	}
	sch, err := importedSchema()
	if err != nil {
		return nil, err
	}
	if err := sch.Validate(instance); err != nil {
		return nil, fmt.Errorf("expected %s: %w", MetricsFormat, err)
	}
	var doc struct {
		Format  string          `json:"format"`
		Metrics []ImportedValue `json:"metrics"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	seen := map[Name]bool{}
	for _, m := range doc.Metrics {
		if seen[m.Name] {
			return nil, fmt.Errorf("duplicate metric name %q", m.Name)
		}
		seen[m.Name] = true
	}
	return doc.Metrics, nil
}

var countBudgetRE = regexp.MustCompile(`^\s*(<=|<)\s*([0-9]+(\.[0-9]+)?)\s*$`)
var scalarRE = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func parseScalar(k Kind, s string) (float64, error) {
	s = strings.TrimSpace(s)
	if k == KindPercent {
		if !strings.HasSuffix(s, "%") {
			return 0, fmt.Errorf("percentage %q needs %%", s)
		}
		s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	}
	if !scalarRE.MatchString(s) {
		return 0, fmt.Errorf("invalid %s quantity %q", k, s)
	}
	return finiteFloat(s)
}
