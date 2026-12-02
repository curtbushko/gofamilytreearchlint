package familytree

import (
	"context"
	"fmt"
	"io"
)

// Run is a provisional in-process runner, not a CLI contract. All arguments are
// unsupported, stdout is untouched and the result is nonzero. Exact exit values,
// flags and formats await approval. Writers remain caller-owned; nil stderr
// discards the report. No os.Exit, file loading or source rewriting occurs here.
func Run(ctx context.Context, _ []string, _ io.Writer, stderr io.Writer) int {
	err := ErrNotImplemented
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if stderr != nil {
		if _, writeErr := fmt.Fprintf(stderr, "familytree unavailable: %v\n", err); writeErr != nil {
			return 1
		}
	}
	return 1
}
