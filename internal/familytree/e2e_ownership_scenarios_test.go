package familytree

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	ownershipAppSource = "app/code.go"
	ownershipCommand   = "cmd/app"
	ownershipServer    = "app/server"
	ownershipWire      = "pkg/wire"
)

func loadOwnershipFacts(t *testing.T, root string) source.Snapshot {
	t.Helper()
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Env: []string{fixtureGoWorkOff}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err = source.Extract(t.Context(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestE2EUnusedChildOwnership(t *testing.T) {
	root := canonicalTempDir(t)
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile:        "module example.com/unused\n\ngo 1.25\n",
		ownershipAppSource:   "package app\nfunc Parent() {}\n",
		"app/unused/code.go": "package unused\nfunc NeverCalled() {}\n",
	})
	snapshot := loadOwnershipFacts(t, root)
	for _, fact := range snapshot.Facts {
		if fact.Kind == source.Import || fact.Kind == source.Call {
			t.Fatalf("unused-child fixture unexpectedly has a dependency: %+v", fact)
		}
	}
	tree, err := buildResources(snapshot, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}})
	if err != nil {
		t.Fatal(err)
	}
	const child = "app/unused"
	file := filepath.Join(root, child, "code.go")
	found := false
	for _, definition := range snapshot.Definitions {
		if definition.Name != "NeverCalled" {
			continue
		}
		found = true
		if definition.File != file || definition.Position.Line != 2 || definition.Object == nil {
			t.Fatalf("unused definition lost physical identity: %+v", definition)
		}
		if tree.PackageClasses[definition.PackageID] != GovernedPackage || tree.PackageOwners[definition.PackageID] != child || tree.FileOwners[definition.File] != child {
			t.Fatalf("unused child lost ownership: %+v", tree)
		}
	}
	if !found {
		t.Fatal("unused child was not loaded/extracted")
	}
	rel, path, err := relation(tree, ownershipApp, child)
	if err != nil || rel != Child || !reflect.DeepEqual(path, []ResourceID{ownershipApp, child}) {
		t.Fatalf("unused child relation = %s %v %v", rel, path, err)
	}
}

func TestE2ERelocationIntoGlobalPkg(t *testing.T) {
	root := canonicalTempDir(t)
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile:         "module example.com/relocate\n\ngo 1.25\n",
		ownershipAppSource:    "package app\n",
		"app/feature/code.go": "package feature\nfunc Relocated() {}\n",
	})
	opts := Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}}
	oldFile := filepath.Join(root, "app/feature/code.go")
	newFile := filepath.Join(root, "pkg/feature/code.go")
	for _, stage := range []struct {
		name  string
		file  string
		owner ResourceID
		class PackageClass
	}{
		{"before", oldFile, "app/feature", GovernedPackage},
		{"after", newFile, "pkg/feature", GlobalPackage},
	} {
		t.Run(stage.name, func(t *testing.T) {
			if stage.class == GlobalPackage {
				if err := os.MkdirAll(filepath.Dir(newFile), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(oldFile, newFile); err != nil {
					t.Fatal(err)
				}
			}
			// Reload both Go tooling and the layout with exactly the same policy:
			// no allowlist or configuration change makes this definition global.
			snapshot := loadOwnershipFacts(t, root)
			tree, err := buildResources(snapshot, opts)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, definition := range snapshot.Definitions {
				if definition.Name != "Relocated" {
					continue
				}
				found = true
				if definition.File != stage.file || definition.Position.Line != 2 || definition.Object == nil || definition.Object.Pkg().Path() != "example.com/relocate/"+string(stage.owner) {
					t.Fatalf("relocated definition identity = %+v", definition)
				}
				if tree.PackageClasses[definition.PackageID] != stage.class || tree.PackageOwners[definition.PackageID] != stage.owner || tree.FileOwners[stage.file] != stage.owner || tree.Resources[stage.owner].Class != stage.class {
					t.Fatalf("%s classification/owner did not follow physical move: %+v", stage.name, tree)
				}
			}
			if !found {
				t.Fatal("missing relocated definition")
			}
			if !reflect.DeepEqual(tree.Roots, []ResourceID{ownershipApp}) {
				t.Fatalf("global acquired governed-root status: %v", tree.Roots)
			}
			if stage.class == GlobalPackage {
				if _, exists := tree.FileOwners[oldFile]; exists {
					t.Error("stale governed file owner after reload")
				}
				if _, exists := tree.PackageClasses["example.com/relocate/app/feature"]; exists {
					t.Error("stale governed package after reload")
				}
				assertRelocatedGlobalConsumers(t, root, opts)
			}
		})
	}
}

// Exercise the moved implementation through production analysis, not just disk
// classification. Both sibling descendants must observe and legally use it.
func assertRelocatedGlobalConsumers(t *testing.T, root string, opts Options) {
	t.Helper()
	writeOwnershipFiles(t, root, map[string]string{
		"app/left/code.go":  "package left\nimport \"example.com/relocate/pkg/feature\"\nfunc Use() { feature.Relocated(); _ = feature.Relocated }\n",
		"app/right/code.go": "package right\nimport \"example.com/relocate/pkg/feature\"\nfunc Use() { feature.Relocated(); _ = feature.Relocated }\n",
	})
	opts.Build.Env = []string{fixtureGoWorkOff}
	result, err := Analyze(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Diagnostics) != 0 {
		t.Fatalf("legal imports/references after relocation rejected: %+v", result.Diagnostics)
	}
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range result.Graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	for _, branch := range []ResourceID{"app/left", "app/right"} {
		observed := make(map[EdgeKind]bool)
		for _, edge := range result.Graph.Edges {
			from, to := symbols[edge.Source], symbols[edge.Target]
			if from.Owner != branch || to.PackageID != "example.com/relocate/pkg/feature" {
				continue
			}
			if !edge.Resolved || from.Class != GovernedPackage || to.Class != GlobalPackage || to.Owner != "pkg/feature" {
				t.Fatalf("relocated dependency lost governed/global ownership: %+v -> %+v (%+v)", from, to, edge)
			}
			if edge.Position.Filename != filepath.Join(root, string(branch), "code.go") || edge.Position.Line < 2 || edge.Position.Column < 1 {
				t.Fatalf("relocated dependency lost source position: %+v", edge)
			}
			// Qualifier references may target the package symbol; require the
			// call and value-reference controls to reach the actual definition.
			if edge.Kind != EdgeKind(source.Import) {
				if to.Name != "Relocated" {
					continue
				}
				if to.Position.Filename != filepath.Join(root, "pkg/feature/code.go") || to.Position.Line != 2 {
					t.Fatalf("dependency does not target the moved definition: %+v", to)
				}
			}
			observed[edge.Kind] = true
		}
		for _, kind := range []EdgeKind{EdgeKind(source.Import), EdgeKind(source.Call), EdgeKind(source.Reference)} {
			if !observed[kind] {
				t.Errorf("%s: missing observed %s edge to relocated global implementation", branch, kind)
			}
		}
	}
}

func TestE2EGeneratedServiceOwnership(t *testing.T) {
	root, err := canonicalPath("testdata/ownership")
	if err != nil {
		t.Fatal(err)
	}
	snapshot := loadOwnershipFacts(t, root)
	tree, err := buildResources(snapshot, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp, ownershipCommand}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		name  string
		owner ResourceID
		class PackageClass
	}{
		{"ServerService", ownershipServer, GovernedPackage},
		{"WireService", ownershipWire, GlobalPackage},
	} {
		t.Run(check.name, func(t *testing.T) {
			file := filepath.Join(root, string(check.owner), "service_grpc.pb.go")
			found := false
			for _, definition := range snapshot.Definitions {
				if definition.Name != check.name {
					continue
				}
				found = true
				if definition.Object == nil {
					t.Fatal("generated service lost Go object identity")
				}
				service, ok := definition.Object.Type().Underlying().(*types.Interface)
				if !ok || service.NumMethods() != 1 || service.Method(0).Name() != "Serve" {
					t.Fatalf("generated service is not the expected interface: %v", definition.Object)
				}
				if definition.File != file || tree.FileOwners[file] != check.owner || tree.SyntaxOwners[SyntaxFile{PackageID: definition.PackageID, Filename: file}] != check.owner || tree.PackageClasses[definition.PackageID] != check.class {
					t.Fatalf("generated service lost ordinary disk ownership: %+v", definition)
				}
			}
			if !found {
				t.Fatal("missing generated service interface definition")
			}
			generated := false
			for _, pkg := range snapshot.Packages {
				for _, syntax := range pkg.Files {
					if pkg.FileSet.PositionFor(syntax.Pos(), false).Filename == file {
						generated = ast.IsGenerated(syntax)
					}
				}
			}
			if !generated {
				t.Fatal("fixture does not exercise generated Go syntax")
			}
		})
	}
}
