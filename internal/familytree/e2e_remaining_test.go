package familytree

import (
	"path/filepath"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	e2eSamePackage = "same-package-files"
	e2eDefaultTags = "default-tags"
	e2eSameOwner   = "same"
)

// The remaining loader/graph-owned registry controls now traverse Analyze too.
// Fail closed if a future scenario is added without a real enforcing assertion.
func e2eRemainingScenario(t *testing.T, scenario e2eScenario) {
	t.Helper()
	switch scenario.Name {
	case e2eSamePackage, e2eDefaultTags:
	default:
		t.Fatalf("scenario %s has no real conformance runner", scenario.Name)
	}
	root := e2eCopy(t, "testdata/e2e/module")
	result, err := Analyze(t.Context(), Options{Root: root, Build: source.Config{Env: []string{fixtureGoWorkOff}}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, scenario.File)
	loaded := false
	for _, symbol := range result.Graph.Symbols {
		if symbol.Position.Filename == file {
			loaded = true
		}
	}
	if !loaded {
		t.Fatalf("control file not analyzed: %s", file)
	}
	for _, d := range result.Diagnostics {
		if d.Position.Filename == file {
			t.Fatalf("legal control rejected: %+v", d)
		}
	}
	if scenario.Name == e2eDefaultTags {
		for _, s := range result.Graph.Symbols {
			if s.Position.Filename == filepath.Join(root, "tagged/alternate.go") {
				t.Fatal("default build included alternate source")
			}
		}
		return
	}
	// Same-package calls spanning files are real edges, not a vacuous clean file.
	symbols := make(map[SymbolID]Symbol)
	for _, s := range result.Graph.Symbols {
		symbols[s.ID] = s
	}
	for _, edge := range result.Graph.Edges {
		from, to := symbols[edge.Source], symbols[edge.Target]
		if edge.Kind == EdgeKind(source.Call) && from.Owner == e2eSameOwner && to.Owner == e2eSameOwner && from.Position.Filename != to.Position.Filename {
			return
		}
	}
	t.Fatal("same-package cross-file call was not observed")
}
