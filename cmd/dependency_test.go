package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Resolve a real versioned dependency through an isolated file proxy, rather
// than a filesystem replacement (which is intentionally classified as local).
func TestProcessExternalDependencyDirectives(t *testing.T) {
	binary := buildBinary(t)
	base := t.TempDir()
	t.Setenv("GOMODCACHE", filepath.Join(base, "cache"))
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOPRIVATE", "")
	t.Setenv("GONOPROXY", "")
	const dependency = "example.test/dependency"
	const libraryFile = "library.go"
	const mod = "module " + dependency + "\n\ngo 1.26\n"
	const code = `package dependency
//familytree:ignore FTA007 -- intentional name
type Store interface { Save() }
//familytree:ignore FTA7 -- malformed ID
type Other interface { Read() }
//familytree:ignore FTA999 -- unknown ID
func Run() {}
//familytree:ignore FTA001 -- forbidden ID
func OtherRun() {}
`
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, body := range map[string]string{"go.mod": mod, "dep.go": code} {
		entry, err := writer.Create(dependency + "@v1.0.0/" + name)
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
	proxy := filepath.Join(base, "proxy")
	versions := filepath.Join(proxy, dependency, "@v")
	if err := os.MkdirAll(versions, 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"v1.0.0.mod":  mod,
		"v1.0.0.info": `{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`,
		"v1.0.0.zip":  archive.String(),
	} {
		if err := os.WriteFile(filepath.Join(versions, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const library = "package app\nimport dep \"example.test/dependency\"\nfunc Run(){dep.Run()}\n"
	dir := module(t, map[string]string{libraryFile: library})
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.test/app\n\ngo 1.26\nrequire "+dependency+" v1.0.0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	download := exec.CommandContext(t.Context(), "go", "mod", "download", dependency)
	download.Dir = dir
	download.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-modcacherw", "GOTOOLCHAIN=local", "GOPROXY=file://"+filepath.ToSlash(proxy))
	if out, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download dependency: %v: %s", err, out)
	}
	out, report, status := invoke(t, binary, dir, graphOperation)
	if status != 0 || report != "" {
		t.Fatalf("external directives abort graph: %d %s %s", status, out, report)
	}
	var graph struct {
		Symbols []struct{ ID, PackageID, Class string }
		Edges   []struct{ Target string }
	}
	if err := json.Unmarshal([]byte(out), &graph); err != nil {
		t.Fatal(err)
	}
	external := make(map[string]bool)
	for _, symbol := range graph.Symbols {
		if symbol.PackageID == dependency && symbol.Class == "external" {
			external[symbol.ID] = true
		}
	}
	observed := false
	for _, edge := range graph.Edges {
		observed = observed || external[edge.Target]
	}
	if !observed {
		t.Fatalf("dependency disappeared from observed graph: %s", out)
	}
	out, report, status = invoke(t, binary, dir, lintOperation, "--format=json")
	if status != 0 || report != "" || out != "[]\n" {
		t.Fatalf("external directives affect lint: %d %s %s", status, out, report)
	}
	// Excluding external comments must not exclude repository validation.
	for directive, want := range map[string]string{
		"FTA007 -- unused on function": "FTA010",
		"FTA7 -- malformed ID":         "FTA009",
		"FTA999 -- unknown ID":         "FTA008",
		"FTA001 -- forbidden ID":       "FTA011",
	} {
		t.Run(directive, func(t *testing.T) {
			text := library + "//familytree:ignore " + directive + "\nfunc Local() {}\n"
			if err := os.WriteFile(filepath.Join(dir, libraryFile), []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
			validationOut, validationReport, validationStatus := invoke(t, binary, dir, lintOperation, "--format=json")
			var diagnostics []struct{ Rule string }
			if err := json.Unmarshal([]byte(validationOut), &diagnostics); err != nil {
				t.Fatalf("diagnostics: %v: %s %s", err, validationOut, validationReport)
			}
			if validationStatus != 1 || validationReport != "" || len(diagnostics) != 1 || diagnostics[0].Rule != want {
				t.Fatalf("local validation %s: %d %s %s", want, validationStatus, validationOut, validationReport)
			}
		})
	}
	// External directives must not mask a repository hard-rule violation.
	leaf := filepath.Join(dir, "child", "leaf")
	if err := os.MkdirAll(leaf, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leaf, "leaf.go"), []byte("package leaf\nfunc Run() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const hard = `package app
import dep "example.test/dependency"
import "example.test/app/child/leaf"
//familytree:ignore FTA001 -- forbidden request
func Run() { dep.Run(); leaf.Run() }
`
	if err := os.WriteFile(filepath.Join(dir, libraryFile), []byte(hard), 0600); err != nil {
		t.Fatal(err)
	}
	out, report, status = invoke(t, binary, dir, lintOperation, "--format=json")
	var diagnostics []struct{ Rule string }
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
		t.Fatalf("hard diagnostics: %v: %s %s", err, out, report)
	}
	found := make(map[string]bool)
	for _, diagnostic := range diagnostics {
		found[diagnostic.Rule] = true
	}
	if status != 1 || report != "" || !found[skippedRule] || !found[forbiddenRule] {
		t.Fatalf("hard rule suppressed: %d %s %s", status, out, report)
	}
}
