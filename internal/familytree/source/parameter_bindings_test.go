package source

import (
	"go/types"
	"testing"
)

func TestExtractTypeParameterDestinationsAreNotInterfaceBindings(t *testing.T) {
	const code = `package parameterbindings
type I interface{ M() }
func Identity[T I](value T) T {
var assigned T = value
assigned = T(value)
return assigned
}
func Concrete[T ~int](value int) T { return T(value) }
func Invoke[T I](value T) { _ = Identity(value) }
func Real[T I](value T) I { return value }
`
	dir := fixture(t, map[string]string{moduleFile: "module example.test/parameterbindings\n\ngo 1.26.0\n", "parameters.go": code})
	input, err := Load(t.Context(), Config{Dir: dir, Env: []string{workspaceOff}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := Extract(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	var bindings []Fact
	for _, fact := range snapshot.Facts {
		if fact.Kind == Binding {
			bindings = append(bindings, fact)
		}
	}
	if len(bindings) != 1 {
		t.Fatalf("bindings = %v, want only the return conversion to I", bindings)
	}
	fact := bindings[0]
	if fact.Position.Line != 10 || !fact.Resolved {
		t.Errorf("real interface binding = %#v", fact)
	}
	if _, ok := fact.FromType.(*types.TypeParam); !ok {
		t.Errorf("lost type parameter source: %v", fact.FromType)
	}
	if named, ok := fact.ToType.(*types.Named); !ok || named.Obj().Name() != "I" {
		t.Errorf("lost named interface destination: %v", fact.ToType)
	}
}
