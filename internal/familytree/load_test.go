package familytree

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

func TestLoadTypedSource(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":    "module example.test/parent\n\ngo 1.26.0\n",
		"parent.go": "package parent\nconst Value = 1\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{Build: source.Config{Dir: dir, Env: []string{fixtureGoWorkOff}}}
	snapshot, err := load(t.Context(), opts)
	if err != nil || len(snapshot.Packages) != 1 {
		t.Fatalf("load = %#v, %v", snapshot, err)
	}
	if snapshot.Packages[0].Types.Scope().Lookup("Value") == nil {
		t.Fatal("missing typed constant")
	}
	if writeErr := os.WriteFile(filepath.Join(dir, "parent.go"), []byte("package parent\nvar Value int = \"bad\"\n"), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	snapshot, err = load(t.Context(), opts)
	var packageErr packages.Error
	if !errors.As(err, &packageErr) || errors.Is(err, ErrNotImplemented) || len(snapshot.Packages) != 0 {
		t.Fatalf("load error boundary = %#v, %v", snapshot, err)
	}
}
