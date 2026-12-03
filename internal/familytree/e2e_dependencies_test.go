package familytree

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const e2eComposition = "parent-callback-composition"

func TestE2EDependencyCorpus(t *testing.T) {
	root := e2eCopy(t, "testdata/e2e/module")
	analysis := dependencyAnalysis(t, root, nil, false, nil)
	diagnostics, err := check(t.Context(), analysis, dependencyRules())
	if err != nil {
		t.Fatal(err)
	}
	allowed := make(map[string]RuleID)
	for _, scenario := range e2eScenarios(t) {
		if scenario.Owner != e2eDependencyStory {
			continue
		}
		if len(scenario.Diagnostics) != 0 {
			allowed[scenario.File] = scenario.Diagnostics[0].Rule
		}
		if scenario.Name == e2eIndependent {
			allowed[scenario.File] = ruleGlobal
		}
	}
	seen := make(map[string]bool)
	for _, diagnostic := range diagnostics {
		name, err := filepath.Rel(root, diagnostic.Position.Filename)
		if err != nil {
			t.Fatal(err)
		}
		name = filepath.ToSlash(name)
		if allowed[name] != diagnostic.Rule {
			t.Errorf("unexpected corpus diagnostic: %+v", diagnostic)
		}
		seen[name] = true
	}
	for name := range allowed {
		if name == "tagged/alternate.go" {
			continue
		} // Verified by the alternate-tags scenario.
		if !seen[name] {
			t.Errorf("missing corpus violation in %s", name)
		}
	}
}

// The dependency stage is exercised in-process pending the public runner/output
// contract. All facts and verdicts come from production code, never e2eRule.
func e2eDependencyScenario(t *testing.T, scenario e2eScenario) {
	t.Helper()
	root := e2eCopy(t, "testdata/e2e/module")
	var tags []string
	if scenario.Tags != "" {
		tags = []string{scenario.Tags}
	}
	analysis := dependencyAnalysis(t, root, nil, false, tags)
	diagnostics, err := check(t.Context(), analysis, dependencyRules())
	if err != nil {
		t.Fatal(err)
	}
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range analysis.Graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	var got []Diagnostic
	for _, d := range diagnostics {
		relative, err := filepath.Rel(root, d.Position.Filename)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.ToSlash(relative) == scenario.File || (scenario.Name == "shared-protobuf" && filepath.ToSlash(relative) == "shared/server/server.go") {
			got = append(got, d)
		}
	}
	if scenario.Name == e2eComposition {
		bindingFound := false
		for _, edge := range analysis.Graph.ResourceEdges {
			if edge.Source == "compose/producer" && edge.Target == "compose/consumer" && edge.Kind != satisfactionEdge {
				t.Fatalf("invented sibling runtime dependency: %+v", edge)
			}
			if edge.Source == "compose" && edge.Target == "compose/consumer" && edge.Kind == EdgeKind(source.Binding) {
				bindingFound = true
			}
		}
		if !bindingFound {
			t.Fatal("fixture did not exercise parent-owned interface binding")
		}
	}
	if len(scenario.Diagnostics) == 0 && scenario.Name != e2eIndependent {
		if len(got) != 0 {
			t.Fatalf("legal fixture rejected: %+v", got)
		}
		return
	}
	if len(got) == 0 {
		t.Fatal("illegal fixture silently passed")
	}
	if scenario.Name == e2eIndependent {
		for _, d := range got {
			if d.Rule != ruleGlobal || d.SourceOwner != "pkg/independent" || d.TargetOwner != "governed/task" || d.Severity != severityError {
				t.Fatalf("wrong reverse dependency: %+v", d)
			}
		}
		return
	}
	want := scenario.Diagnostics[0]
	// The scaffold used a selected-identifier position for calls. Source facts
	// correctly anchor calls at the full call expression and references at the
	// selected identifier. Verify both rather than rewriting source evidence.
	wantKind := want.Dependency
	if wantKind == EdgeKind(source.Call) {
		wantKind = "reference"
	}
	anchored := false
	callFound := want.Dependency != EdgeKind(source.Call)
	for _, d := range got {
		if d.Rule != want.Rule || d.Severity != want.Severity || d.SourceOwner != want.SourceOwner || d.TargetOwner != want.TargetOwner || !reflect.DeepEqual(d.TreePath, want.TreePath) {
			t.Errorf("wrong boundary diagnostic: %+v; want %+v", d, want)
		}
		if d.Dependency == EdgeKind(source.Call) && d.Position.Line == want.Position.Line && d.Position.Column < want.Position.Column && symbols[d.Target].Name == "Open" {
			callFound = true
		}
		if d.Position.Line == want.Position.Line && d.Position.Column == want.Position.Column && d.Dependency == wantKind {
			sourceParts, targetParts := strings.Split(string(want.Source), "."), strings.Split(string(want.Target), ".")
			if symbols[d.Source].Name != sourceParts[len(sourceParts)-1] || symbols[d.Target].Name != targetParts[len(targetParts)-1] {
				t.Errorf("wrong endpoint identity: %+v", d)
			}
			anchored = true
		}
	}
	if !anchored || !callFound {
		t.Fatalf("missing exact source anchor: %+v; want %+v", got, want)
	}
}
