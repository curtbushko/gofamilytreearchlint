package familytree

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	graphFrom = "from"
	graphOne  = "one"
	graphTwo  = "two"
)

func graphFixture(t *testing.T) (source.Snapshot, ResourceTree) {
	t.Helper()
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{"shared": "package shared\n"})
	cache, err := canonicalPath(filepath.Join(root, "shared"))
	if err != nil {
		t.Fatal(err)
	}
	tree := ResourceTree{
		Resources: map[ResourceID]Resource{
			"a": {ID: "a", Class: GovernedPackage}, "b": {ID: "b", Class: GovernedPackage},
		},
		PackageClasses: map[string]PackageClass{graphOne: GovernedPackage, graphTwo: GovernedPackage},
		PackageOwners:  map[string]ResourceID{graphOne: "a", graphTwo: "b"},
		// Deliberately wrong for package one: filename alone cannot select an owner.
		FileOwners:   map[string]ResourceID{cache: "b"},
		SyntaxOwners: map[SyntaxFile]ResourceID{{PackageID: graphOne, Filename: cache}: "a", {PackageID: graphTwo, Filename: cache}: "b"},
	}
	first := source.Position{File: cache, Line: 2, Column: 3, Offset: 10}
	second := source.Position{File: cache, Line: 3, Column: 4, Offset: 20}
	snapshot := source.Snapshot{
		Packages: []source.Package{{ID: graphOne}, {ID: graphTwo}},
		Definitions: []source.Definition{
			{ID: graphFrom, Name: "From", PackageID: graphOne, File: cache, Position: first},
			{ID: "to", Name: "To", PackageID: graphTwo, File: cache, Position: second},
		},
		Facts: []source.Fact{
			{Kind: source.Reference, Source: graphFrom, Target: "to", Position: first, Resolved: true},
			{Kind: source.Selector, Source: graphFrom, Target: "to", Position: first, Resolved: true},
			{Kind: source.Reference, Source: graphFrom, Target: "to", Position: second, Resolved: true},
			{Kind: source.Call, Source: graphFrom, Position: second},
			{Kind: source.Reference, Source: graphFrom, Target: graphFrom, Position: second, Resolved: true},
		},
		Limitations: []source.Limitation{{Position: second, Reason: "dynamic call"}},
	}
	return snapshot, tree
}

func TestGraphEvidence(t *testing.T) {
	snapshot, tree := graphFixture(t)
	graph, err := buildGraph(snapshot, tree)
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Edges) != len(snapshot.Facts) || !reflect.DeepEqual(graph.Limitations, snapshot.Limitations) {
		t.Fatal("facts/limitations lost")
	}
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	if symbols[graphFrom].Owner != "a" || symbols["to"].Owner != "b" || symbols[graphFrom].Position != graphPosition(snapshot.Definitions[0].Position) {
		t.Fatalf("package-qualified ownership or position lost: %+v", graph.Symbols)
	}
	for _, fact := range snapshot.Facts {
		want := Edge{Kind: EdgeKind(fact.Kind), Source: SymbolID(fact.Source), Target: SymbolID(fact.Target), Resolved: fact.Resolved, Position: graphPosition(fact.Position)}
		if !slices.Contains(graph.Edges, want) {
			t.Fatalf("lost exact fact: %+v", want)
		}
	}
	var referenceEvidence []Edge
	for _, edge := range graph.ResourceEdges {
		if edge.Source == "a" && edge.Target == "b" && edge.Kind == EdgeKind(source.Reference) {
			referenceEvidence = edge.Evidence
		}
	}
	if len(referenceEvidence) != 2 || referenceEvidence[0].Position == referenceEvidence[1].Position {
		t.Fatalf("aggregated evidence overwritten: %+v", referenceEvidence)
	}
	slices.Reverse(snapshot.Definitions)
	slices.Reverse(snapshot.Facts)
	slices.Reverse(snapshot.Packages)
	again, err := buildGraph(snapshot, tree)
	if err != nil || !reflect.DeepEqual(graph, again) {
		t.Fatalf("input order changed graph: %v", err)
	}
	diagnostics, err := check(t.Context(), Analysis{Tree: tree, Graph: graph}, dependencyRules())
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("root-to-root should pass: %v %v", diagnostics, err)
	}
	// Make b a descendant of a third root: exactly two positioned reference
	// diagnostics, not three selector/reference duplicates or a dynamic target.
	tree.Resources["b"] = Resource{ID: "b", Parent: "c", Class: GovernedPackage}
	tree.Resources["c"] = Resource{ID: "c", Class: GovernedPackage}
	diagnostics, err = check(t.Context(), Analysis{Tree: tree, Graph: graph}, dependencyRules())
	if err != nil || len(diagnostics) != 2 {
		t.Fatalf("reporting multiplicity: %+v %v", diagnostics, err)
	}
}

func TestGraphDefinitionPathError(t *testing.T) {
	snapshot, tree := graphFixture(t)
	snapshot.Definitions[0].File = filepath.Join(t.TempDir(), "missing.go")
	graph, err := buildGraph(snapshot, tree)
	if !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(graph, Graph{}) {
		t.Fatalf("normalization error lost or partial graph returned: %+v %v", graph, err)
	}
}

func TestGraphRejectsIncompleteEvidence(t *testing.T) {
	for _, damage := range []string{"owner", "classification", "source", "target", "resolved-target", "duplicate"} {
		t.Run(damage, func(t *testing.T) {
			snapshot, tree := graphFixture(t)
			switch damage {
			case "owner":
				clear(tree.SyntaxOwners)
			case "classification":
				delete(tree.PackageClasses, graphOne)
			case "source":
				snapshot.Facts[0].Source = "absent-source"
			case "target":
				snapshot.Facts[0].Target = "absent-target"
			case "resolved-target":
				snapshot.Facts[0].Target = ""
			case "duplicate":
				snapshot.Definitions = append(snapshot.Definitions, snapshot.Definitions[0])
			}
			graph, err := buildGraph(snapshot, tree)
			if err == nil || !reflect.DeepEqual(graph, Graph{}) {
				t.Fatalf("partial/clean graph accepted: %+v %v", graph, err)
			}
		})
	}
	snapshot, tree := graphFixture(t)
	graph, err := buildGraph(snapshot, tree)
	if err != nil {
		t.Fatal(err)
	}
	for index := range graph.Symbols {
		if graph.Symbols[index].ID == "to" {
			graph.Symbols[index].Class = UnclassifiedPackage
		}
	}
	if diagnostics, err := check(t.Context(), Analysis{Tree: tree, Graph: graph}, dependencyRules()); err == nil || len(diagnostics) != 0 {
		t.Fatalf("unclassified silently passed: %+v %v", diagnostics, err)
	}
}
