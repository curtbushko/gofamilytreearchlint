package familytree

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

func TestOwnershipDoesNotTrustNamesOrLineDirectives(t *testing.T) {
	root := canonicalTempDir(t)
	local := ownershipPackage(t, root, "local", "app/code.go")
	if err := os.Symlink(local.Dir, filepath.Join(root, "pkg")); err != nil {
		t.Fatal(err)
	}
	// A pkg symlink is not a move into the global subtree. Import identities
	// and package.Dir are likewise not evidence of a definition's location.
	local.Dir = filepath.Join(root, "pkg")
	local.ImportPath = "example.com/pkg/trusted"
	local.FileSet = token.NewFileSet()
	name := filepath.Join(root, "app/code.go")
	file, err := parser.ParseFile(local.FileSet, name, "//line /fabricated/pkg/elsewhere.go:1\npackage fixture\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	local.Files = []*ast.File{file}
	prefix := ownershipPackage(t, root, "prefix", "application/code.go")
	tree, err := buildResources(source.Snapshot{Packages: []source.Package{local, prefix}}, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}})
	if err != nil {
		t.Fatal(err)
	}
	if tree.PackageClasses["local"] != GovernedPackage || tree.PackageClasses["prefix"] != UnclassifiedPackage {
		t.Fatalf("names granted scope: %v", tree.PackageClasses)
	}
	if tree.FileOwners[name] != ownershipApp {
		t.Fatalf("line directive changed physical owner: %v", tree.FileOwners)
	}
}

func TestInvalidOwnershipInputsReturnNoPartialTree(t *testing.T) {
	root := canonicalTempDir(t)
	pkg := ownershipPackage(t, root, "valid", "app/one.go")
	other := ownershipPackage(t, root, "other", "elsewhere/two.go")
	duplicate := other
	duplicate.ID = pkg.ID
	mixed := pkg
	mixed.FileSet = token.NewFileSet()
	for _, name := range []string{"app/one.go", "elsewhere/two.go"} {
		file, err := parser.ParseFile(mixed.FileSet, filepath.Join(root, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		mixed.Files = append(mixed.Files, file)
	}
	tests := []struct {
		name     string
		packages []source.Package
	}{
		{"mixed disk directories", []source.Package{mixed}},
		{"conflicting package identity", []source.Package{pkg, duplicate}},
		{"missing syntax position", []source.Package{{ID: "no-position", Files: pkg.Files}}},
		{"nil syntax", []source.Package{{ID: "nil", FileSet: token.NewFileSet(), Files: []*ast.File{nil}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildResources(source.Snapshot{Packages: tt.packages}, Options{Root: root})
			if err == nil || !reflect.DeepEqual(got, ResourceTree{}) {
				t.Fatalf("invalid input = %#v %v", got, err)
			}
		})
	}
}

func TestInvalidRelationAncestry(t *testing.T) {
	for _, resources := range []map[ResourceID]Resource{
		{"a": {ID: "a", Parent: "a"}},
		{"a": {ID: "a", Parent: "missing"}},
		{"a": {ID: "a", Parent: "b"}, "b": {ID: "b", Parent: "a"}},
	} {
		rel, path, err := relation(ResourceTree{Resources: resources}, "a", "a")
		if err == nil || rel != "" || path != nil {
			t.Fatalf("invalid ancestry = %s %v %v", rel, path, err)
		}
	}
}
