package familytree

import (
	"bytes"
	"context"
	"io"
	"testing"
)

const helpArgument = "--help"

func TestRunOutputFailureAndRecovery(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{cgoModuleFile: "module example.com/runner\n\ngo 1.25\n", duplicateAppFile: "package app\nfunc Run(){}\n"})
	t.Chdir(root)
	calls := 0
	var report bytes.Buffer
	if code := Run(t.Context(), []string{lintCommand, "--format=json"}, failingWriter{calls: &calls}, &report); code == 0 || calls != 1 || report.Len() == 0 {
		t.Fatalf("output failure: code=%d writes=%d report=%s", code, calls, &report)
	}
	report.Reset()
	var out bytes.Buffer
	if code := Run(t.Context(), []string{lintCommand, "--format=json"}, &out, &report); code != 0 || out.String() != "[]\n" || report.Len() != 0 {
		t.Fatalf("recovery: code=%d out=%q report=%q", code, &out, &report)
	}
	out.Reset()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if code := Run(ctx, []string{graphCommand}, &out, &report); code == 0 || out.Len() != 0 {
		t.Fatalf("canceled export: code=%d out=%q", code, &out)
	}
	if code := Run(t.Context(), nil, nil, io.Discard); code == 0 {
		t.Fatal("nil output accepted")
	}
	if code := Run(t.Context(), []string{helpArgument}, io.Discard, shortOutput{}); code == 0 {
		t.Fatal("short help write accepted")
	}
	calls = 0
	if code := Run(t.Context(), []string{helpArgument}, io.Discard, failingWriter{calls: &calls}); code == 0 || calls == 0 {
		t.Fatal("help writer failure accepted")
	}
}
