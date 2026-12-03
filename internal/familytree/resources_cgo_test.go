package familytree

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// Exercise both standard-library and governed compiler-generated syntax through
// the real loader. No import spelling or //line directive supplies ownership.
func TestCompilerGeneratedOwnership(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":          "module example.com/cgoownership\n\ngo 1.25\n",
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
	tree, err := buildResources(snapshot, Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{"app"}}})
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
			if tree.FileOwners[path] != "app" {
				t.Errorf("compiled file %s owner=%q", path, tree.FileOwners[path])
			}
			if filepath.Dir(path) != filepath.Join(root, "app") {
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
