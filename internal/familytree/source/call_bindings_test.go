package source

import (
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractBuiltinAndMethodExpressionBindings(t *testing.T) {
	const code = `package callbindings
type I interface{ M() }
type T struct{}
func (T) M() {}
func Run(value T, values []I, entries map[I]int) {
_ = append(values, value)
delete(entries, value)
panic(value)
}
func Invoke(value T) { I.M(value) }
func Generic[S ~[]I](values S, value T) { _ = append(values, value) }
`
	dir := fixture(t, map[string]string{moduleFile: "module example.test/callbindings\n\ngo 1.26.0\n", "calls.go": code})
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
	var dynamicCall Fact
	var methodReference bool
	for _, fact := range snapshot.Facts {
		if fact.Kind == Binding {
			bindings[fact.Position.Line] = append(bindings[fact.Position.Line], fact)
		}
		if fact.Position.Line == 10 {
			if fact.Kind == Call {
				dynamicCall = fact
			}
			if fact.Kind == Reference && defs[fact.Target].Name == "M" {
				methodReference = true
			}
		}
	}
	for line, owner := range map[int]string{6: runName, 7: runName, 8: runName, 10: "Invoke", 11: "Generic"} {
		facts := bindings[line]
		if len(facts) != 1 {
			t.Errorf("line %d bindings = %v, want one", line, facts)
			continue
		}
		fact := facts[0]
		lines := strings.Split(code, "\n")
		column := strings.LastIndex(lines[line-1], "value") + 1
		want := Position{File: filepath.Join(dir, "calls.go"), Line: line, Column: column, Offset: len(strings.Join(lines[:line-1], "\n")) + column}
		from := types.TypeString(fact.FromType, func(*types.Package) string { return "" })
		_, toInterface := fact.ToType.Underlying().(*types.Interface)
		if from != "T" || !toInterface || fact.Position != want || defs[fact.Source].Name != owner {
			t.Errorf("line %d binding = %#v (%s), want T -> interface at %#v owned by %s", line, fact, from, want, owner)
		}
		if line != 8 && (!fact.Resolved || defs[fact.Target].Name != "I") {
			t.Errorf("line %d lost named interface target: %#v", line, fact)
		}
		if line == 8 && (fact.Resolved || fact.Target != "") {
			t.Errorf("invented named target for panic's anonymous interface: %#v", fact)
		}
	}
	if len(bindings) != 5 {
		t.Errorf("unexpected binding sites: %v", bindings)
	}
	if dynamicCall.Kind != Call || dynamicCall.Resolved || dynamicCall.Target != "" || !methodReference {
		t.Errorf("interface method expression call = %#v, reference = %v", dynamicCall, methodReference)
	}
	if len(snapshot.Limitations) != 1 || snapshot.Limitations[0].Position != dynamicCall.Position {
		t.Errorf("interface method expression limitations = %v", snapshot.Limitations)
	}
}
