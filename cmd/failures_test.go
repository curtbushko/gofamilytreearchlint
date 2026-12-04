package main

import (
	"strings"
	"testing"
)

func TestProcessUsageDoesNotEmitTerminalControls(t *testing.T) {
	binary := buildBinary(t)
	dir := t.TempDir() // Usage errors must not attempt to load this non-module.
	for _, args := range [][]string{
		{lintOperation, "--\x1b[2J"},
		{graphOperation, "--tests=\x1b[2J"},
	} {
		out, report, code := invoke(t, binary, dir, args...)
		if code != 2 || out != "" || report == "" || strings.ContainsRune(report, '\x1b') {
			t.Fatalf("unsafe usage error for %q: code=%d stdout=%q stderr=%q", args, code, out, report)
		}
		if !strings.Contains(report, `\x1b`) {
			t.Fatalf("missing escaped invalid argument: %q", report)
		}
	}
	out, report, code := invoke(t, binary, dir, "--help")
	if code != 0 || out != "" || !strings.Contains(report, "Usage:") {
		t.Fatalf("help requires a repository: %d %q %q", code, out, report)
	}
}

func TestProcessOperationalFailuresNeverPublishResults(t *testing.T) {
	binary := buildBinary(t)
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{name: "empty-selection", files: map[string]string{}},
		{name: "syntax", files: map[string]string{brokenFile: "package app\nfunc Broken(\n"}},
		{name: "types", files: map[string]string{brokenFile: "package app\nvar Broken int = \"wrong\"\n"}},
		{name: "missing-import", files: map[string]string{brokenFile: "package app\nimport _ \"example.test/missing\"\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := module(t, tc.files)
			for _, operation := range []string{lintOperation, graphOperation} {
				out, report, code := invoke(t, binary, dir, operation, "--format=json")
				if code != 1 || out != "" || report == "" {
					t.Fatalf("%s published success/partial results: %d %q %q", operation, code, out, report)
				}
			}
		})
	}
	// A previous load failure must not poison a later invocation.
	dir := module(t, map[string]string{"app.go": appSource})
	out, report, code := invoke(t, binary, dir, lintOperation, "--format=json")
	if code != 0 || out != "[]\n" || report != "" {
		t.Fatalf("recovery: %d %q %q", code, out, report)
	}
}
