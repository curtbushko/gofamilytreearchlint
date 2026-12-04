// Package familytree coordinates source loading, ownership, graph construction,
// rules and reporting in one resource. Its sole production child is source:
// familytree -> source -> standard Go tooling, never the reverse.
//
// Analysis reports statically observed dependencies, not a complete runtime call graph.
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

// Analyze loads and extracts source facts, assigns disk ownership, constructs the
// observed graph and applies every rule and warning-only suppression.
func Analyze(ctx context.Context, opts Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	snapshot, err := load(ctx, opts)
	if err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	snapshot, err = source.Extract(ctx, snapshot)
	if err != nil {
		return Result{}, fmt.Errorf("analyze: extract: %w", err)
	}
	if len(opts.Classification.GovernedRoots) == 0 {
		opts, err = discoverLayout(snapshot, opts)
		if err != nil {
			return Result{}, fmt.Errorf("analyze: discover: %w", err)
		}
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
	// External syntax remains graph evidence, but its comments do not govern
	// repository diagnostics. Use disk/provenance classification, not import
	// spelling or missing syntax ownership, to select directive sources.
	var directiveSource source.Snapshot
	for _, pkg := range snapshot.Packages {
		if tree.PackageClasses[pkg.ID] != ExternalPackage {
			directiveSource.Packages = append(directiveSource.Packages, pkg)
		}
	}
	directives, validation := parseDirectives(directiveSource)
	diagnostics = append(applySuppressions(diagnostics, directives), validation...)
	if err := contextualizeSuppressions(Analysis{Source: snapshot, Tree: tree, Graph: graph}, diagnostics); err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("analyze: %w", err)
	}
	return Result{Graph: graph, Diagnostics: diagnostics}, nil
}
