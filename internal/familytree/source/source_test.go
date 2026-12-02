package source

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestLoadUnsupported(t *testing.T) {
	for _, cfg := range []Config{{}, {Dir: ".", Patterns: []string{"./..."}, GOOS: "linux", GOARCH: "amd64", BuildTags: []string{"integration"}, Env: []string{"CGO_ENABLED=0"}, Tests: true}} {
		snapshot, err := Load(context.Background(), cfg)
		if !errors.Is(err, ErrNotImplemented) {
			t.Fatalf("Load error = %v, want ErrNotImplemented", err)
		}
		if !reflect.DeepEqual(snapshot, Snapshot{}) {
			t.Fatalf("Load fabricated snapshot: %#v", snapshot)
		}
	}
}

func TestLoadCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	snapshot, err := Load(ctx, Config{})
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(snapshot, Snapshot{}) {
		t.Fatalf("Load = %#v, %v", snapshot, err)
	}
}
