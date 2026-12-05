//go:build corrected

package child

import "testing"

func TestRun(t *testing.T) {
	if Run() != "ready" {
		t.Fatal("missing leaf result")
	}
}
