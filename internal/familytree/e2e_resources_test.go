package familytree

import (
	"go/types"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const fixtureGoWorkOff = "GOWORK=off"

// This exercises the delivered ownership stage, not the still-unimplemented
// dependency rules, diagnostic transport or release CLI.
func TestE2EDiskOwnership(t *testing.T) {
	root, err := filepath.Abs("testdata/ownership")
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Tests: true, Env: []string{fixtureGoWorkOff}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err = source.Extract(t.Context(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := buildResources(snapshot, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp, "cmd/app"}}})
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		file  string
		owner ResourceID
		class PackageClass
	}{
		{"app/api/api.go", ownershipAPI, GovernedPackage},
		{"app/api/api_test.go", ownershipAPI, GovernedPackage},
		{"app/server/generated.pb.go", "app/server", GovernedPackage},
		{"pkg/wire/message.pb.go", "pkg/wire", GlobalPackage},
		{"app/pkg/local.go", "app/pkg", GovernedPackage},
		{"cmd/app/main.go", "cmd/app", GovernedPackage},
	}
	for _, check := range checks {
		path := filepath.Join(root, check.file)
		if got := tree.FileOwners[path]; got != check.owner {
			t.Errorf("%s owner = %q, want %q", check.file, got, check.owner)
		}
		found := false
		for _, definition := range snapshot.Definitions {
			if definition.File == path {
				found = true
				if tree.PackageClasses[definition.PackageID] != check.class {
					t.Errorf("%s definition class = %s", check.file, tree.PackageClasses[definition.PackageID])
				}
			}
		}
		if !found {
			t.Errorf("no definitions for %s", check.file)
		}
	}
	aliasFound := false
	for _, definition := range snapshot.Definitions {
		if definition.Name != "Alias" {
			continue
		}
		aliasFound = true
		alias, ok := definition.Object.Type().(*types.Alias)
		if !ok {
			t.Fatalf("alias lost Go identity: %T", definition.Object.Type())
		}
		original, ok := types.Unalias(alias).(*types.Named)
		if !ok || original.Obj().Pkg().Path() != "example.com/ownership/pkg/wire" {
			t.Fatalf("alias changed original definition: %v", original)
		}
		if tree.FileOwners[definition.File] != ownershipAPI {
			t.Error("alias declaration moved out of its disk owner")
		}
	}
	if !aliasFound {
		t.Fatal("missing alias definition")
	}
	rel, path, err := relation(tree, ownershipAPI, "app/server")
	if err != nil || rel != CrossBranch || !reflect.DeepEqual(path, []ResourceID{ownershipAPI, ownershipApp, "app/server"}) {
		t.Fatalf("test sibling relation = %s %v %v", rel, path, err)
	}
	for _, pkg := range snapshot.Packages {
		if pkg.ImportPath == "testing" && tree.PackageClasses[pkg.ID] != ExternalPackage {
			t.Errorf("standard package class = %s", tree.PackageClasses[pkg.ID])
		}
	}
}

func TestE2ESamePackageDiskOwners(t *testing.T) {
	root, err := filepath.Abs("testdata/e2e/module")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Patterns: []string{"./same"}, Env: []string{fixtureGoWorkOff}})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := buildResources(snapshot, Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.go", "two.go"} {
		if owner := tree.FileOwners[filepath.Join(root, "same", name)]; owner != "same" {
			t.Errorf("%s owner = %q", name, owner)
		}
	}
}
