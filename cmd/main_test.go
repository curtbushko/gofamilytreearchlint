package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	graphOperation  = "graph"
	commandMainFile = "cmd/app/main.go"
	brokenFile      = "broken.go"
	childSource     = "package child\nfunc Run(){}\n"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "familytree")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	return binary
}
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.test/app\n\ngo 1.26\n"
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
func invoke(t *testing.T, binary, dir string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=", "GOTOOLCHAIN=local")
	var out, report bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &report
	err := cmd.Run()
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	return out.String(), report.String(), code
}
func TestRepositoryCommands(t *testing.T) {
	binary := buildBinary(t)
	good := map[string]string{
		commandMainFile:                    "package main\nimport \"example.test/app/internal/platform\"\nfunc main(){platform.Run()}\n",
		"cmd/other/main.go":                "package main\nfunc main(){}\n",
		"internal/platform/platform.go":    "package platform\nimport \"example.test/app/internal/platform/child\"\nfunc Run(){child.Run()}\n",
		"internal/platform/child/child.go": "package child\nimport \"example.test/app/pkg/shared\"\nfunc Run(){shared.Run()}\n",
		"pkg/shared/shared.go":             "package shared\nfunc Run(){}\n",
	}
	dir := module(t, good)
	for _, args := range [][]string{nil, {lintOperation}, {lintOperation, "--format=json"}, {graphOperation}} {
		out, report, code := invoke(t, binary, dir, args...)
		if code != 0 || report != "" {
			t.Fatalf("%v: code=%d out=%s stderr=%s", args, code, out, report)
		}
		if len(args) > 0 && args[0] == graphOperation {
			var graph struct {
				Resources []struct{ ID, Parent string }
				Edges     []json.RawMessage
			}
			if err := json.Unmarshal([]byte(out), &graph); err != nil || len(graph.Edges) == 0 {
				t.Fatalf("graph: %v %s", err, out)
			}
			roots := map[string]bool{}
			for _, r := range graph.Resources {
				if r.Parent == "" {
					roots[r.ID] = true
				}
			}
			for _, r := range []string{"cmd/app", "cmd/other", "internal/platform", "pkg"} {
				if !roots[r] {
					t.Fatalf("missing root %s: %s", r, out)
				}
			}
		}
	}
	// A root entry point may call Platform, but never Platform's descendant.
	good[commandMainFile] = "package main\nimport \"example.test/app/internal/platform/child\"\nfunc main(){child.Run()}\n"
	bad := module(t, good)
	out, report, code := invoke(t, binary, bad, lintOperation, "--format=json")
	if code == 0 || report != "" || !strings.Contains(out, "FTA003") {
		t.Fatalf("cross-root descendant accepted: %d %s %s", code, out, report)
	}
	// Descendants cannot inherit root-to-root privilege.
	good[commandMainFile] = "package main\nfunc main(){}\n"
	good["internal/platform/child/child.go"] = "package child\nimport \"example.test/app/internal/other\"\nfunc Run(){other.Run()}\n"
	good["internal/other/other.go"] = "package other\nfunc Run(){}\n"
	out, report, code = invoke(t, binary, module(t, good), lintOperation)
	if code == 0 || !strings.Contains(out, "FTA003") {
		t.Fatalf("descendant privilege: %d %s %s", code, out, report)
	}
}
func TestNestedCommandRoots(t *testing.T) {
	binary := buildBinary(t)
	mainSource := "package main\nimport \"example.test/app/internal/platform\"\nfunc main(){platform.Run()}\n"
	files := map[string]string{
		"cmd/main.go":                   mainSource,
		commandMainFile:                 mainSource,
		"cmd/helper/helper.go":          "package helper\nfunc Run(){}\n",
		"cmd/app/child/child.go":        childSource,
		"internal/platform/platform.go": "package platform\nfunc Run(){}\n",
	}
	dir := module(t, files)
	if out, report, code := invoke(t, binary, dir); code != 0 || report != "" {
		t.Fatalf("nested commands: %d %s %s", code, out, report)
	}
	out, report, code := invoke(t, binary, dir, graphOperation)
	if code != 0 || report != "" {
		t.Fatalf("graph: %d %s %s", code, out, report)
	}
	var graph struct{ Resources []struct{ ID, Parent string } }
	if err := json.Unmarshal([]byte(out), &graph); err != nil {
		t.Fatal(err)
	}
	roots := map[string]bool{}
	for _, r := range graph.Resources {
		if r.Parent == "" {
			roots[r.ID] = true
		}
	}
	for _, root := range []string{"cmd", "cmd/app", "internal/platform"} {
		if !roots[root] {
			t.Fatalf("missing independent root %s: %s", root, out)
		}
	}
	for name, replacement := range map[string]string{
		commandMainFile:          "package main\nimport \"example.test/app/cmd/helper\"\nfunc main(){helper.Run()}\n",
		"cmd/main.go":            "package main\nimport \"example.test/app/cmd/app/child\"\nfunc main(){child.Run()}\n",
		"cmd/helper/helper.go":   "package helper\nimport \"example.test/app/internal/platform\"\nfunc Run(){platform.Run()}\n",
		"cmd/app/child/child.go": "package child\nimport \"example.test/app/internal/platform\"\nfunc Run(){platform.Run()}\n",
	} {
		t.Run(name, func(t *testing.T) {
			original := files[name]
			files[name] = replacement
			out, report, code := invoke(t, binary, module(t, files), lintOperation, "--format=json")
			files[name] = original
			if code == 0 || report != "" || !strings.Contains(out, "FTA003") {
				t.Fatalf("descendant boundary lost: %d %s %s", code, out, report)
			}
		})
	}
}

func TestLibraryAndFailures(t *testing.T) {
	binary := buildBinary(t)
	dir := module(t, map[string]string{"library.go": "package library\nfunc Run(){}\n", commandMainFile: "package main\nimport lib \"example.test/app\"\nfunc main(){lib.Run()}\n"})
	if out, report, code := invoke(t, binary, dir); code != 0 {
		t.Fatalf("library: %d %s %s", code, out, report)
	}
	for _, args := range [][]string{{"unknown"}, {lintOperation, "--wat"}, {lintOperation, "--format=xml"}, {graphOperation, "unexpected"}} {
		out, report, code := invoke(t, binary, dir, args...)
		if code == 0 || out != "" || report == "" {
			t.Fatalf("invalid args %v: %d %q %q", args, code, out, report)
		}
	}
	broken := module(t, map[string]string{brokenFile: "package broken\nfunc Broken(\n"})
	out, report, code := invoke(t, binary, broken, graphOperation)
	if code == 0 || out != "" || report == "" {
		t.Fatalf("load failure: %d %q %q", code, out, report)
	}
	if out, report, code = invoke(t, binary, dir, lintOperation); code != 0 {
		t.Fatalf("recovery: %d %s %s", code, out, report)
	}
}
func TestCommandCancellation(t *testing.T) {
	binary := buildBinary(t)
	for _, mode := range []string{"interruptible", "interrupt-resistant"} {
		t.Run(mode, func(t *testing.T) {
			testCommandCancellation(t, binary, mode)
		})
	}
}

func testCommandCancellation(t *testing.T, binary, mode string) {
	t.Helper()
	// A local go shim makes the loader block predictably, rather than racing a fast load.
	shim := filepath.Join(t.TempDir(), "shim with space's")
	if err := os.Mkdir(shim, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(shim, "started")
	realGo := filepath.Join(shim, "real go's")
	if err := os.Symlink(mustGo(t), realGo); err != nil {
		t.Fatal(err)
	}
	const script = "#!/bin/sh\nif [ \"$1\" = version ]; then exec \"$FTA_TEST_GO\" \"$@\"; fi\nif [ \"$FTA_TEST_MODE\" = interrupt-resistant ]; then trap '' INT; fi\ntouch \"$FTA_TEST_MARKER\"\nexec sleep 30\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	dir := module(t, map[string]string{"a.go": "package app\n"})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, lintOperation)
	// Bound output-pipe draining if a descendant outlives forced cleanup.
	cmd.WaitDelay = time.Second
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+shim+":"+os.Getenv("PATH"), "GOWORK=off", "FTA_TEST_GO="+realGo, "FTA_TEST_MARKER="+marker, "FTA_TEST_MODE="+mode)
	var out, report bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &report
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var waitErr error
	// One goroutine owns Wait; closing done also publishes waitErr and output.
	go func() {
		waitErr = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("cancellation process cleanup did not finish")
		}
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("loader did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		if waitErr == nil || out.Len() != 0 || !strings.Contains(report.String(), "canceled") {
			t.Fatalf("cancellation: %v %q %q", waitErr, &out, &report)
		}
	// go/packages allows five seconds after SIGINT before killing its tool.
	// Leave headroom for that supported fallback rather than racing its timer.
	case <-time.After(10 * time.Second):
		t.Fatal("cancellation did not terminate loader")
	}
}
func mustGo(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	return p
}
