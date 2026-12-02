package main

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree"
)

// Exercise the real process boundary: a runner failure must not become exit-success.
func TestCommandDelegatesToRunner(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "familytree")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, output)
	}
	for _, scenario := range []struct {
		name string
		args []string
	}{
		{name: "no arguments"},
		{name: "unsupported arguments", args: []string{"unsupported", "--not-a-real-flag"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var wantOut, wantErr bytes.Buffer
			wantStatus := familytree.Run(t.Context(), scenario.args, &wantOut, &wantErr)
			var stdout, stderr bytes.Buffer
			command := exec.CommandContext(t.Context(), binary, scenario.args...)
			command.Stdout, command.Stderr = &stdout, &stderr
			err := command.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("command error = %v, want nonzero process exit", err)
			}
			if exitErr.ExitCode() != wantStatus {
				t.Errorf("exit = %d, runner returned %d", exitErr.ExitCode(), wantStatus)
			}
			if stdout.String() != wantOut.String() || stderr.String() != wantErr.String() {
				t.Errorf("streams = (%q, %q), runner wrote (%q, %q)", &stdout, &stderr, &wantOut, &wantErr)
			}
			if stdout.Len() != 0 || stderr.Len() == 0 {
				t.Errorf("unavailable analysis must report only to stderr, got (%q, %q)", &stdout, &stderr)
			}
		})
	}
}
