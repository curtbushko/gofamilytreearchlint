package familytree

import (
	"context"
	"fmt"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// load is the immediate-parent call to the source child. Preserve inspectable
// loader errors without misreporting them as unimplemented analysis.
func load(ctx context.Context, opts Options) (source.Snapshot, error) {
	if opts.Build.Dir == "" {
		opts.Build.Dir = opts.Root
	}
	snapshot, err := source.Load(ctx, opts.Build)
	if err != nil {
		return source.Snapshot{}, fmt.Errorf("load: %w", err)
	}
	return snapshot, nil
}
