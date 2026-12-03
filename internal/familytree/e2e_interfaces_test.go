package familytree

import (
	"path/filepath"
	"reflect"
	"testing"
)

const (
	e2eImmediateParent     = "immediate-parent-interface"
	e2eSiblingSatisfaction = "sibling-incidental-satisfaction"
)

func e2eInterfaceOwned(name string) bool {
	switch name {
	case e2eIncidentalValue, e2eIncidentalPointer, e2eBinding, e2eSiblingSatisfaction, e2eImmediateParent:
		return true
	default:
		return false
	}
}

// This runner uses the production source, ownership, graph and rule stages.
// Renderer/CLI behavior and duplicate-name warnings have different owners.
func e2eInterfaceScenario(t *testing.T, scenario e2eScenario) {
	t.Helper()
	root := e2eCopy(t, "testdata/e2e/module")
	var tags []string
	if scenario.Tags != "" {
		tags = []string{scenario.Tags}
	}
	analysis := dependencyAnalysis(t, root, nil, false, tags)
	diagnostics, err := check(t.Context(), analysis, append(dependencyRules(), SatisfactionRule{}, BindingRule{}))
	if err != nil {
		t.Fatal(err)
	}
	symbols := make(map[SymbolID]Symbol)
	for _, s := range analysis.Graph.Symbols {
		symbols[s.ID] = s
	}
	var got []Diagnostic
	for _, d := range diagnostics {
		if d.Rule != ruleSatisfaction && d.Rule != ruleBinding {
			continue
		}
		relative, err := filepath.Rel(root, d.Position.Filename)
		if err != nil {
			t.Fatal(err)
		}
		// The binding case also asserts the independent structural result in value.go.
		if filepath.ToSlash(relative) == scenario.File || (scenario.Name == e2eBinding && d.SourceOwner == "contracts/middle/value") {
			got = append(got, d)
		}
	}
	if len(got) != len(scenario.Diagnostics) {
		t.Fatalf("got %+v; want %+v", got, scenario.Diagnostics)
	}
	for _, want := range scenario.Diagnostics {
		// The scaffold anchored the declared variable. Typed source facts anchor
		// the converted expression, DB{}, rather than manufacturing a use site.
		if want.Rule == ruleBinding {
			want.Position.Column = 31
		}
		found := false
		for _, d := range got {
			relative, err := filepath.Rel(root, d.Position.Filename)
			if err != nil {
				t.Fatal(err)
			}
			if d.Rule == want.Rule && filepath.ToSlash(relative) == want.Position.Filename && d.Position.Line == want.Position.Line && d.Position.Column == want.Position.Column && d.Severity == want.Severity && d.SourceOwner == want.SourceOwner && d.TargetOwner == want.TargetOwner && reflect.DeepEqual(d.TreePath, want.TreePath) && d.Dependency == want.Dependency && symbols[d.Target].Name == "Store" && symbols[d.Concrete].Name == "DB" && d.ConcreteOwner == want.SourceOwner {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing exact interface evidence: %+v; got %+v", want, got)
		}
	}
}
