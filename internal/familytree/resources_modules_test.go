package familytree

import (
	"archive/zip"
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// A private file proxy exercises real Go module resolution without a network or
// reliance on the developer's module cache. Versioned replacements are downloads;
// filesystem replacements and workspace members are local even with remote names.
func TestLoadedModuleClassification(t *testing.T) {
	base := t.TempDir()
	proxy := filepath.Join(base, "proxy")
	writeOwnershipModule(t, proxy, "example.com/download")
	writeOwnershipModule(t, proxy, "example.com/replacement")
	root := filepath.Join(base, "repo")
	writeOwnershipFiles(t, base, map[string]string{
		"repo/go.mod": `module example.com/main

go 1.25
require (
 example.com/download v1.0.0
 example.com/renamed v1.0.0
 example.com/local v1.0.0
)
replace example.com/renamed => example.com/replacement v1.0.0
replace example.com/local => ../local
`,
		"repo/app/code.go": `package app
import (
 _ "example.com/download"
 _ "example.com/renamed"
 _ "example.com/local"
 _ "example.com/workspace"
 _ "example.com/main/other"
)
`,
		"repo/other/code.go": "package other\n",
		"local/go.mod":       "module example.com/local\n\ngo 1.25\n",
		"local/code.go":      "package local\n",
		"workspace/go.mod":   "module example.com/workspace\n\ngo 1.25\n",
		"workspace/code.go":  "package workspace\n",
		"go.work":            "go 1.25\nuse (\n ./repo\n ./workspace\n)\n",
	})
	snapshot, err := source.Load(t.Context(), source.Config{Dir: root, Patterns: []string{"./app"}, Env: []string{
		"GOWORK=" + filepath.Join(base, "go.work"), "GOPROXY=file://" + filepath.ToSlash(proxy),
		"GOMODCACHE=" + filepath.Join(base, "cache"), "GOSUMDB=off", "GOFLAGS=-mod=readonly -modcacherw",
	}})
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{Root: root, Classification: ClassificationPolicy{GovernedRoots: []string{ownershipApp}}}
	tree, err := buildResources(snapshot, opts)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]PackageClass{
		"example.com/main/app":   GovernedPackage,
		"example.com/main/other": UnclassifiedPackage,
		"example.com/download":   ExternalPackage,
		"example.com/renamed":    ExternalPackage,
		"example.com/local":      UnclassifiedPackage,
		"example.com/workspace":  UnclassifiedPackage,
	} {
		if got := tree.PackageClasses[id]; got != want {
			t.Errorf("%s class = %q, want %q", id, got, want)
		}
		if want != GovernedPackage && tree.PackageOwners[id] != "" {
			t.Errorf("non-governed dependency %s acquired an owner", id)
		}
	}
	// Even authentic download provenance cannot authorize syntax outside that
	// module's canonical directory (including symlink escapes).
	for _, pkg := range snapshot.Packages {
		if pkg.ImportPath != "example.com/download" {
			continue
		}
		outside := ownershipPackage(t, t.TempDir(), pkg.ID, "code.go")
		link := filepath.Join(base, "linked.go")
		if err := os.Symlink(filepath.Join(outside.Dir, "code.go"), link); err != nil {
			t.Fatal(err)
		}
		pkg.FileSet = token.NewFileSet()
		file, err := parser.ParseFile(pkg.FileSet, link, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg.Files = []*ast.File{file}
		pkg.Dir = filepath.Dir(link)
		escaped, err := buildResources(source.Snapshot{Packages: []source.Package{pkg}}, opts)
		if err != nil || escaped.PackageClasses[pkg.ID] != UnclassifiedPackage {
			t.Fatalf("download provenance escaped its directory: %v, %v", escaped.PackageClasses, err)
		}
	}
}

func writeOwnershipFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func writeOwnershipModule(t *testing.T, proxy, module string) {
	t.Helper()
	mod := "module " + module + "\n\ngo 1.25\n"
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, body := range map[string]string{"go.mod": mod, "code.go": "package dependency\n"} {
		entry, err := writer.Create(module + "@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	writeOwnershipFiles(t, filepath.Join(proxy, module, "@v"), map[string]string{
		"v1.0.0.mod":  mod,
		"v1.0.0.info": `{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`,
		"v1.0.0.zip":  buffer.String(),
	})
}
