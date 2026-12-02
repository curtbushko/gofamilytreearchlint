package source

import (
	"go/ast"
	"go/types"
	"reflect"
	"testing"
)

// FERN-CODE-001: each case declares a different object, even when the guard
// identifier (and, across switches, the variable name and type) is shared.
func TestExtractImplicitTypeSwitchDefinitions(t *testing.T) {
	dir := fixture(t, map[string]string{
		moduleFile: "module example.test/switches\n\ngo 1.26.0\n",
		"switches.go": `package switches
func Run(v any) {
 switch x := v.(type) {
 case int: _ = x
 case string: _ = x
 default: _ = x
 }
 switch x := v.(type) {
 case int: _ = x
 case string: _ = x
 default: _ = x
 }
}
`,
	})
	input, err := Load(t.Context(), Config{Dir: dir, Env: []string{workspaceOff}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := Extract(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	definitions := make(map[types.Object]Definition)
	for _, def := range result.Definitions {
		if def.Object != nil {
			definitions[def.Object] = def
		}
	}
	ids := make(map[ObjectID]bool)
	var cases, references int
	for _, pkg := range input.Packages {
		for node, obj := range pkg.Info.Implicits {
			if _, ok := node.(*ast.CaseClause); !ok {
				continue
			}
			cases++
			def, ok := definitions[obj]
			if !ok {
				t.Errorf("missing definition for case-local %s at %v", obj, sourcePosition(pkg, node.Pos()))
				continue
			}
			position := sourcePosition(pkg, node.Pos())
			if def.Name != "x" || def.PackageID != pkg.ID || def.File != position.File || def.Position != position {
				t.Errorf("case definition = %+v; want x at %+v", def, position)
			}
			if ids[def.ID] || def.ID == "" {
				t.Errorf("case-local identity is empty or shared: %q", def.ID)
			}
			ids[def.ID] = true
			for ident, used := range pkg.Info.Uses {
				if used != obj {
					continue
				}
				references++
				var matches int
				for _, fact := range result.Facts {
					if fact.Kind == Reference && fact.Position == sourcePosition(pkg, ident.Pos()) {
						matches++
						if fact.Target != def.ID || !fact.Resolved {
							t.Errorf("reference = %+v; want exact case object %q", fact, def.ID)
						}
					}
				}
				if matches != 1 {
					t.Errorf("case-local reference has %d facts, want 1", matches)
				}
			}
		}
	}
	if cases != 6 || len(ids) != 6 || references != 6 {
		t.Errorf("cases/identities/references = %d/%d/%d, want 6/6/6", cases, len(ids), references)
	}
	repeated, err := Extract(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, repeated) {
		t.Error("implicit definitions or references are nondeterministic")
	}
}
