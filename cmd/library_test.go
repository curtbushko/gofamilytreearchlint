package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProcessLibraryForestPreservesDescendantBoundaries(t *testing.T) {
	binary := buildBinary(t)
	files := map[string]string{
		"library.go":              "package library\nfunc Run(){}\n",
		commandMainFile:           "package main\nimport lib \"example.test/app\"\nfunc main(){lib.Run()}\n",
		"internal/child/child.go": childSource,
	}
	dir := module(t, files)
	out, report, code := invoke(t, binary, dir, graphOperation)
	if code != 0 || report != "" {
		t.Fatalf("library graph: %d %s %s", code, out, report)
	}
	var graph struct{ Resources []struct{ ID, Parent string } }
	if err := json.Unmarshal([]byte(out), &graph); err != nil {
		t.Fatal(err)
	}
	roots := map[string]bool{}
	for _, resource := range graph.Resources {
		if resource.Parent == "" {
			roots[resource.ID] = true
		}
	}
	if len(roots) != 2 || !roots["."] || !roots["cmd/app"] {
		t.Fatalf("library/command roots were not independent: %s", out)
	}
	files[commandMainFile] = "package main\nimport \"example.test/app/internal/child\"\nfunc main(){child.Run()}\n"
	out, report, code = invoke(t, binary, module(t, files), lintOperation, "--format=json")
	if code != 1 || report != "" || !strings.Contains(out, `"rule":"FTA003"`) {
		t.Fatalf("command skipped into library descendant: %d %s %s", code, out, report)
	}
}
