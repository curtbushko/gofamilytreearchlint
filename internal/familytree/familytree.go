// Package familytree coordinates source loading, ownership, graph construction,
// rules and reporting in one resource. Its sole production child is source:
// familytree -> source -> standard Go tooling, never the reverse.
//
// This is a skeleton, not a released analyzer. Policy, diagnostic identifiers and
// wire/CLI contracts remain provisional. Unsupported stages return inspectable
// errors; no empty analysis is advertised as a successful check.
package familytree

import (
	"context"
	"errors"
	"fmt"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// ErrNotImplemented identifies unavailable architectural analysis.
var ErrNotImplemented = errors.New("familytree: not implemented")

// Analysis joins source facts with their ownership and observed graph.
type Analysis struct {
	Source source.Snapshot
	Tree   ResourceTree
	Graph  Graph
}

// Result holds the observed graph and diagnostics, not source-tooling handles.
type Result struct {
	Graph       Graph
	Diagnostics []Diagnostic
}

// Analyze coordinates real stages and selects the concrete rule suite. The
// remaining unavailable rules still fail explicitly, never yielding false success.
//
//nolint:staticcheck // SA4023: contracted skeleton stages always fail; retain the future pipeline error boundaries.
func Analyze(ctx context.Context, opts Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	snapshot, err := load(ctx, opts)
	if err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	tree, err := buildResources(snapshot, opts)
	if err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	graph, err := buildGraphContext(ctx, snapshot, tree)
	if err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	diagnostics, err := check(ctx, Analysis{Source: snapshot, Tree: tree, Graph: graph}, defaultRules())
	if err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	directives, validation := parseDirectives(snapshot)
	diagnostics = append(applySuppressions(diagnostics, directives), validation...)
	return Result{Graph: graph, Diagnostics: diagnostics}, nil
}
