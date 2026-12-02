package familytree

import (
	"fmt"
	"go/token"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// SymbolID identifies an observed symbol.
type SymbolID string

// EdgeKind distinguishes call, reference, import, satisfaction and binding edges.
type EdgeKind string

// Symbol preserves definition location and resource ownership.
type Symbol struct {
	ID              SymbolID
	Name, PackageID string
	Owner           ResourceID
	Class           PackageClass
	Position        token.Position
}

// Edge preserves a source relationship without inventing dynamic targets.
type Edge struct {
	Kind           EdgeKind
	Source, Target SymbolID
	Position       token.Position
	Resolved       bool
}

// ResourceEdge aggregates edges without discarding contributing source locations.
type ResourceEdge struct {
	Source, Target ResourceID
	Kind           EdgeKind
	Evidence       []Edge
}

// Graph contains observed relationships, never serialized go/types handles.
type Graph struct {
	Resources     []Resource
	Symbols       []Symbol
	Edges         []Edge
	ResourceEdges []ResourceEdge
	Limitations   []source.Limitation
}

// buildGraph returns no partial graph while source translation is unimplemented.
//
//nolint:unparam // The contracted zero result must accompany the skeleton error.
func buildGraph(_ source.Snapshot, _ ResourceTree) (Graph, error) {
	return Graph{}, fmt.Errorf("build graph: %w", ErrNotImplemented)
}
