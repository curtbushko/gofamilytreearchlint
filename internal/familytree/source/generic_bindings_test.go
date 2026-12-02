package source

import (
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractGenericSendAndCompositeBindings(t *testing.T) {
	const code = `package genericbindings
type I interface{ M() }
type T struct{}
func (T) M() {}
func Send[C interface{ ~chan I | ~chan<- I }](ch C, value T) { ch <- value }
func Slice[S ~[]I](value T) { _ = S{value} }
func Array[S ~[1]I](value T) { _ = S{value} }
func Map[S ~map[I]I](value T) { _ = S{value: value} }
func Struct[S ~struct{ Field I }](value T) { _ = S{Field: value} }
func Concrete(ch chan I, value T) { ch <- value; _ = []I{value} }
`
	dir := fixture(t, map[string]string{moduleFile: "module example.test/genericbindings\n\ngo 1.26.0\n", "bindings.go": code})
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
	owners := map[int]string{5: "Send", 6: "Slice", 7: "Array", 8: "Map", 9: "Struct", 10: "Concrete"}
	for line, count := range map[int]int{5: 1, 6: 1, 7: 1, 8: 2, 9: 1, 10: 2} {
		facts := bindings[line]
		if len(facts) != count {
			t.Errorf("line %d bindings = %v, want %d", line, facts, count)
			continue
		}
		// The declaration's parameter is not a binding site. Each subsequent
		// occurrence is the value implicitly converted to the interface.
		column := strings.Index(lines[line-1], "value T") + len("value T")
		for _, fact := range facts {
			column += strings.Index(lines[line-1][column:], "value")
			want := Position{File: filepath.Join(dir, "bindings.go"), Line: line, Column: column + 1, Offset: len(strings.Join(lines[:line-1], "\n")) + column + 1}
			from := types.TypeString(fact.FromType, func(*types.Package) string { return "" })
			target := defs[fact.Target]
			if from != "T" || target.Name != "I" || target.Object == nil || !types.Identical(fact.ToType, target.Object.Type()) || !fact.Resolved || fact.Position != want || defs[fact.Source].Name != owners[line] {
				t.Errorf("line %d binding = %#v (%s), want T -> I at %#v", line, fact, from, want)
			}
			column += len("value")
		}
	}
	if len(bindings) != 6 || len(snapshot.Limitations) != 0 {
		t.Errorf("unexpected binding sites/limitations: %v / %v", bindings, snapshot.Limitations)
	}
}
