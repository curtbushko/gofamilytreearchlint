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

const cgoModuleFile = "go.mod"

// Shared content-addressed compiler files must not make ownership depend on
// which package the loader visits last.
func TestSharedCompilerCacheOwnership(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		cgoModuleFile: "module example.com/sharedcache\n\ngo 1.25\n",
		"app/code.go": "package shared\n/* int answer(void) { return 42; } */\nimport \"C\"\nvar Answer = C.answer()\n",
		"pkg/code.go": "package shared\n/* int answer(void) { return 42; } */\nimport \"C\"\nvar Answer = C.answer()\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Env: []string{fixtureGoWorkOff, "CGO_ENABLED=1"}})
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}}
	tree, err := buildResources(snapshot, opts)
	if err != nil {
		t.Fatal(err)
	}
	shared := make(map[string][]string)
	for _, pkg := range snapshot.Packages {
		owner := tree.PackageOwners[pkg.ID]
		if owner != ownershipApp && owner != ownershipPkg {
			continue
		}
		for _, file := range pkg.Files {
			path, pathErr := canonicalPath(pkg.FileSet.PositionFor(file.Pos(), false).Filename)
			if pathErr != nil {
				t.Fatal(pathErr)
			}
			key := SyntaxFile{PackageID: pkg.ID, Filename: path}
			if got := tree.SyntaxOwners[key]; got != owner {
				t.Errorf("syntax %v owner=%q, want %q", key, got, owner)
			}
			if len(pkg.CompilerOrigins(file)) != 0 {
				shared[path] = append(shared[path], pkg.ID)
				if _, exists := tree.FileOwners[path]; exists {
					t.Errorf("compiler syntax has ambiguous filename-only ownership: %s", path)
				}
			}
		}
	}
	collisions := 0
	for _, packages := range shared {
		if len(packages) > 1 {
			collisions++
		}
	}
	if collisions == 0 {
		t.Fatal("real loader did not exercise shared compiler cache syntax")
	}
	extracted, err := source.Extract(t.Context(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	graph, err := buildGraph(extracted, tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, symbol := range graph.Symbols {
		if symbol.Name == "Answer" && symbol.Owner != tree.PackageOwners[symbol.PackageID] {
			t.Errorf("graph lost compiler package ownership: %+v", symbol)
		}
	}
	diagnostics, err := check(t.Context(), Analysis{Source: extracted, Tree: tree, Graph: graph}, dependencyRules())
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("independent CGO packages rejected: %+v %v", diagnostics, err)
	}
	answers := 0
	for _, definition := range extracted.Definitions {
		if definition.Name != "Answer" {
			continue
		}
		owner := tree.PackageOwners[definition.PackageID]
		if owner != ownershipApp && owner != ownershipPkg {
			continue
		}
		key := SyntaxFile{PackageID: definition.PackageID, Filename: definition.File}
		if tree.SyntaxOwners[key] != owner || definition.Object == nil {
			t.Errorf("definition identity/ownership lost: %v", key)
		}
		answers++
	}
	if answers != 2 {
		t.Fatalf("extracted %d Answer definitions, want 2", answers)
	}
	if tree.PackageClasses["example.com/sharedcache/app"] != GovernedPackage || tree.PackageClasses["example.com/sharedcache/pkg"] != GlobalPackage {
		t.Fatal("fixture did not cross governed/global boundaries")
	}
	slices.Reverse(snapshot.Packages)
	reversed, err := buildResources(snapshot, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tree, reversed) {
		t.Error("compiler cache ownership depends on package order")
	}
}

// Exercise both standard-library and governed compiler-generated syntax through
// the real loader. No import spelling or //line directive supplies ownership.
func TestCompilerGeneratedOwnership(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		cgoModuleFile:     "module example.com/cgoownership\n\ngo 1.25\n",
		"app/code.go":     "package app\n/* int answer(void) { return 42; } */\nimport \"C\"\nimport \"net\"\nvar Answer = C.answer()\nvar Address net.IP\n",
		"app/ordinary.go": "package app\nvar Ordinary = 1\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Env: []string{fixtureGoWorkOff, "CGO_ENABLED=1"}})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := buildResources(snapshot, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}})
	if err != nil {
		t.Fatal(err)
	}
	if tree.PackageClasses["net"] != ExternalPackage || tree.PackageClasses["example.com/cgoownership/app"] != GovernedPackage {
		t.Fatalf("classes: net=%q app=%q", tree.PackageClasses["net"], tree.PackageClasses["example.com/cgoownership/app"])
	}
	generated := 0
	for _, pkg := range snapshot.Packages {
		if pkg.ID != "example.com/cgoownership/app" {
			continue
		}
		for _, file := range pkg.Files {
			path, pathErr := canonicalPath(pkg.FileSet.PositionFor(file.Pos(), false).Filename)
			if pathErr != nil {
				t.Fatal(pathErr)
			}
			key := SyntaxFile{PackageID: pkg.ID, Filename: path}
			if tree.SyntaxOwners[key] != ownershipApp {
				t.Errorf("compiled file %v owner=%q", key, tree.SyntaxOwners[key])
			}
			if filepath.Dir(path) != filepath.Join(root, ownershipApp) {
				generated++
			}
		}
	}
	if generated == 0 {
		t.Fatal("CGO load did not exercise compiler-generated syntax")
	}

	// Provenance is not permission to ignore missing or escaped original files.
	original := filepath.Join(root, "app/code.go")
	outside := filepath.Join(t.TempDir(), "code.go")
	if err = os.Rename(original, outside); err != nil {
		t.Fatal(err)
	}
	missing, err := buildResources(snapshot, Options{Root: root})
	if !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(missing, ResourceTree{}) {
		t.Fatalf("missing compiler origin = %#v, %v", missing, err)
	}
	if err = os.Symlink(outside, original); err != nil {
		t.Fatal(err)
	}
	escaped, err := buildResources(snapshot, Options{Root: root})
	if err == nil || !reflect.DeepEqual(escaped, ResourceTree{}) {
		t.Fatalf("mixed canonical compiler origins accepted: %#v, %v", escaped, err)
	}
}
