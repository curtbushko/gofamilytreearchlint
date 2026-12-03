package api_test

import (
	"example.com/ownership/app/server"
	"testing"
)

// Go permits this import; ownership must still report sibling resources.
func TestServer(t *testing.T) {
	if server.Value() != 1 {
		t.Fatal("value")
	}
}
