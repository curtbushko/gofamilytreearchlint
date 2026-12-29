package familytree

import (
	"path/filepath"
	"testing"
)

// canonicalTempDir keeps fixture paths consistent with physical ownership keys
// and subprocess working directories, even when the OS temp directory is a symlink.
func canonicalTempDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}
