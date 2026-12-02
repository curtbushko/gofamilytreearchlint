package source

import (
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractMapIndexBindings(t *testing.T) {
	const code = `package mapbindings
type I interface{ M() }
type T struct{}
func (T) M() {}
type Named map[I]int
type Alias = I
func Put(m map[I]int, value T) { m[value] = 1 }
func PutNamed(m Named, value T) { (m)[value] = 1 }
func PutGeneric[M ~map[I]int](m M, value T) { m[value] = 1 }
func PutAlias(m map[Alias]int, value T) { m[value] = 1 }
func PutBoth(m map[I]I, value T) { m[value] = value }
func PutTuple(m map[I]I, value T) { m[value], _ = pair() }
func pair() (T, int) { return T{}, 1 }
func Read(m map[I]int, value T) { _ = m[value] }
func ReadGeneric[M ~map[I]int](m M, value T) { _, _ = m[value] }
func NonInterface(m map[T]int, value T, s []int, a [1]int) { m[value] = 1; s[0] = 1; a[0] = 1; identity[int](1) }
func identity[V any](value V) {}
`
	dir := fixture(t, map[string]string{moduleFile: "module example.test/mapbindings\n\ngo 1.26.0\n", "bindings.go": code})
	input, err := Load(t.Context(), Config{Dir: dir, Env: []string{workspaceOff}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := Extract(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	defs := make(map[ObjectID]Definition)
	for _, def := range snapshot.Definitions {
		defs[def.ID] = def
	}
	bindings := make(map[int][]Fact)
	for _, fact := range snapshot.Facts {
		if fact.Kind == Binding {
			bindings[fact.Position.Line] = append(bindings[fact.Position.Line], fact)
		}
	}
	lines := strings.Split(code, "\n")
	const keySite = "value]"
	scenarios := []struct {
		line   int
		owner  string
		target string
		sites  []string
	}{
		{7, "Put", "I", []string{keySite}},
		{8, "PutNamed", "I", []string{keySite}},
		{9, "PutGeneric", "I", []string{keySite}},
		{10, "PutAlias", aliasName, []string{keySite}},
		{11, "PutBoth", "I", []string{keySite, "value }"}},
		{12, "PutTuple", "I", []string{keySite, "pair() }"}},
		{14, "Read", "I", []string{keySite}},
		{15, "ReadGeneric", "I", []string{keySite}},
	}
	for _, scenario := range scenarios {
		facts := bindings[scenario.line]
		if len(facts) != len(scenario.sites) {
			t.Errorf("%s bindings = %v, want %d", scenario.owner, facts, len(scenario.sites))
			continue
		}
		for i, site := range scenario.sites {
			column := strings.Index(lines[scenario.line-1], site)
			want := Position{File: filepath.Join(dir, "bindings.go"), Line: scenario.line, Column: column + 1, Offset: len(strings.Join(lines[:scenario.line-1], "\n")) + column + 1}
			fact := facts[i]
			from := types.TypeString(fact.FromType, func(*types.Package) string { return "" })
			target := defs[fact.Target]
			if from != "T" || target.Name != scenario.target || target.Object == nil || !types.Identical(fact.ToType, target.Object.Type()) || !fact.Resolved || fact.Position != want || defs[fact.Source].Name != scenario.owner {
				t.Errorf("%s binding = %#v (%s), want T -> %s at %#v", scenario.owner, fact, from, scenario.target, want)
			}
		}
	}
	if len(bindings) != len(scenarios) || len(snapshot.Limitations) != 0 {
		t.Errorf("unexpected binding sites/limitations: %v / %v", bindings, snapshot.Limitations)
	}
}
