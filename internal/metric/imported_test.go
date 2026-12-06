package metric

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"pgregory.net/rapid"
)

func TestImportedSchemaParity(t *testing.T) {
	data, err := os.ReadFile("../../schema/metrics.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("disk.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("disk.json")
	if err != nil {
		t.Fatal(err)
	}
	valid := `{"format":"himorime-metrics/1","metrics":[{"name":"open","kind":"duration","value":0}]}`
	tests := []struct {
		name, doc string
		valid     bool
	}{
		{"zero", valid, true},
		{"fraction", strings.Replace(valid, `"value":0`, `"value":0.5`, 1), true},
		{"version", strings.Replace(valid, "metrics/1", "metrics/2", 1), false},
		{"extra root", strings.Replace(valid, `"format"`, `"extra":true,"format"`, 1), false},
		{"extra metric", strings.Replace(valid, `"value"`, `"better":"higher","value"`, 1), false},
		{"name", strings.Replace(valid, `"open"`, `"Open"`, 1), false},
		{"empty name", strings.Replace(valid, `"open"`, `""`, 1), false},
		{"negative", strings.Replace(valid, `"value":0`, `"value":-1`, 1), false},
		{"overflow", strings.Replace(valid, `"value":0`, `"value":1e309`, 1), false},
		{"null", strings.Replace(valid, `"value":0`, `"value":null`, 1), false},
		{"kind", strings.Replace(valid, `"duration"`, `"rate"`, 1), false},
		{"empty", `{"format":"himorime-metrics/1","metrics":[]}`, false},
		{"missing", `{"format":"himorime-metrics/1"}`, false},
		{"no value", strings.Replace(valid, `,"value":0`, "", 1), false},
	}
	for _, d := range Defs() {
		tests = append(tests, struct {
			name, doc string
			valid     bool
		}{string(d.Name), strings.Replace(valid, `"open"`, fmt.Sprintf("%q", d.Name), 1), false})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			instance, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.doc))
			if err != nil {
				t.Fatal(err)
			}
			if got := sch.Validate(instance) == nil; got != tc.valid {
				t.Errorf("schema accepts=%v", got)
			}
			if _, err := ParseImported([]byte(tc.doc)); (err == nil) != tc.valid {
				t.Errorf("parser: %v", err)
			}
		})
	}
	for _, bad := range []string{valid + valid, strings.Replace(valid, `"value":0`, `"value":NaN`, 1), `{"format":"himorime-metrics/1","metrics":[{"name":"x","kind":"count","value":1},{"name":"x","kind":"bytes","value":2}]}`} {
		if _, err := ParseImported([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestImportedRoundTripProperty(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		values := []ImportedValue{}
		n := rapid.IntRange(1, 20).Draw(t, "n")
		for i := range n {
			values = append(values, ImportedValue{Name: Name(fmt.Sprintf("step.%d", i)), Kind: rapid.SampledFrom([]string{"duration", "bytes", "count", "percent"}).Draw(t, "kind"), Value: rapid.Float64Range(0, 1e12).Draw(t, "value")})
		}
		doc := struct {
			Format  string          `json:"format"`
			Metrics []ImportedValue `json:"metrics"`
		}{MetricsFormat, values}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseImported(data)
		if err != nil || !reflect.DeepEqual(got, values) {
			t.Fatalf("roundtrip = %v, %v", got, err)
		}
	})
}

func TestImportedScalarQuantities(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		k    Kind
		s    string
		want float64
	}{{KindCount, "12.5", 12.5}, {KindPercent, "125%", 125}, {KindCount, "0", 0}} {
		v, _, err := ParseQuantity(tc.k, tc.s)
		if err != nil || v != tc.want {
			t.Fatalf("%s = %v %v", tc.s, v, err)
		}
		th, err := ParseThreshold(tc.k, LowerIsBetter, "<= "+tc.s)
		if tc.want > 0 && (err != nil || th.Limit != tc.want || !th.Allows(tc.want) || th.Allows(math.Inf(1))) {
			t.Fatalf("threshold = %+v %v", th, err)
		}
	}
	for _, s := range []string{"NaN", "-1", "1e999", "10%", ""} {
		if _, _, err := ParseQuantity(KindCount, s); err == nil {
			t.Errorf("accepted count %q", s)
		}
	}
	if _, err := ParseThreshold(KindCount, LowerIsBetter, ">= 5"); err == nil {
		t.Fatal("accepted lower bound")
	}
}
