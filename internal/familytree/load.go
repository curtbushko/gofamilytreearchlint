package familytree

import (
	"context"
	"errors"
	"fmt"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// load is the immediate-parent call to the source child. Keep both sentinels
// inspectable so callers can distinguish source unavailability from other errors.
//
//nolint:staticcheck // SA4023: source.Load always fails in the skeleton; retain the loader error boundary.
func load(ctx context.Context, opts Options) (source.Snapshot, error) {
	snapshot, err := source.Load(ctx, opts.Build)
	if errors.Is(err, source.ErrNotImplemented) {
		return source.Snapshot{}, fmt.Errorf("load: %w", errors.Join(ErrNotImplemented, err))
	}
	if err != nil {
		return source.Snapshot{}, fmt.Errorf("load: %w", err)
	}
	return snapshot, nil
}
