package familytree

import (
	"context"
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func e2eCopyTree(destination string, source fs.FS) error {
	if err := fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("unsupported fixture file %q: %v", name, entry.Type())
		}
		return nil
	}); err != nil {
		return err
	}
	return os.CopyFS(destination, source)
}

func TestE2ERejectFixtureSymlinks(t *testing.T) {
	source := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(source, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := e2eCopyTree(t.TempDir(), os.DirFS(source)); err == nil {
		t.Fatal("fixture symlink accepted")
	}
}

func e2eFixtureFile(work, name string) error {
	if !filepath.IsLocal(name) {
		return fmt.Errorf("fixture path must be local: %q", name)
	}
	info, err := os.Lstat(filepath.Join(work, name))
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("fixture must be a regular file: %q", name)
	}
	return nil
}

// Check expectation anchors against actual Go tokens, without analyzing rules.
// Positions and expected diagnostics live outside source, so fixture edits cannot
// silently leave stale line/column assertions green behind scripted results.
func e2ePositions(t *testing.T, work string, diagnostics []Diagnostic) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		position := diagnostic.Position
		if err := e2eFixtureFile(work, position.Filename); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(work, position.Filename))
		if err != nil {
			t.Fatal(err)
		}
		symbol := diagnostic.Target
		switch diagnostic.Dependency {
		case "satisfaction", e2eBinding, "name":
			symbol = diagnostic.Source
		}
		parts := strings.Split(string(symbol), ".")
		want := parts[len(parts)-1]
		files := token.NewFileSet()
		file := files.AddFile(position.Filename, -1, len(data))
		var scan scanner.Scanner
		scan.Init(file, data, nil, 0)
		found := false
		for {
			pos, tok, literal := scan.Scan()
			if tok == token.EOF {
				break
			}
			actual := files.Position(pos)
			if actual.Line == position.Line && actual.Column == position.Column && literal == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("stale expectation: %s does not identify %q", position, want)
		}
	}
}

func TestE2EBrokenSetup(t *testing.T) {
	work := e2eCopy(t, "testdata/e2e/module")
	name := "down/root.go"
	if err := e2eFixtureFile(work, name); err != nil {
		t.Fatal(err)
	}
	// Damage only the disposable working copy. The source fixture stays intact.
	if err := os.Rename(filepath.Join(work, name), filepath.Join(work, name+".disabled")); err != nil {
		t.Fatal(err)
	}
	if err := e2eFixtureFile(work, name); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing fixture accepted: %v", err)
	}
	for _, invalid := range []string{"../outside", "/outside", "down"} {
		if err := e2eFixtureFile(work, invalid); err == nil {
			t.Fatalf("accepted invalid fixture %q", invalid)
		}
	}
	if _, err := e2eRun(t.Context(), "misspelled-script"); err == nil {
		t.Fatal("unknown fake script appeared clean")
	}
	// A fresh copy recovers after setup damage; it did not mutate tracked input.
	fresh := e2eCopy(t, "testdata/e2e/module")
	if err := e2eFixtureFile(fresh, name); err != nil {
		t.Fatal(err)
	}
}

func TestE2ESubprocessCancellation(t *testing.T) {
	work := e2eCopy(t, "testdata/e2e/module")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	stdout, stderr, err := e2eExec(ctx, work, "go", "version")
	if !errors.Is(err, context.Canceled) || len(stdout) != 0 || len(stderr) != 0 {
		t.Fatalf("canceled command: %v, %q, %q", err, stdout, stderr)
	}
	stdout, stderr, err = e2eCommand(t, work, "go", "version")
	if err != nil || !strings.Contains(string(stdout), "go version") || len(stderr) != 0 {
		t.Fatalf("command recovery: %v, %q, %q", err, stdout, stderr)
	}
}

func TestE2ELoadFailure(t *testing.T) {
	work := e2eCopy(t, "testdata/e2e/load-failure")
	stdout, stderr, err := e2eCommand(t, work, "go", "test", "./...")
	if err == nil || !strings.Contains(string(stderr), "undefined: missingSymbol") {
		t.Fatalf("broken Go not detected: %v\n%s\n%s", err, stdout, stderr)
	}
}
