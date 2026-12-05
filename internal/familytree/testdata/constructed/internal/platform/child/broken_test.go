//go:build !corrected

package child

import (
	"example.test/dispatch/internal/platform/sibling"
	"testing"
)

func TestLabel(t *testing.T) {
	if sibling.Label() == "" {
		t.Fatal("empty label")
	}
}
