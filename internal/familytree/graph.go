package familytree

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"go/token"
	"slices"
	"strings"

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
	// Concrete retains the implementing type independently of the binding caller.
	Concrete SymbolID
	// MethodSet is value or pointer for structural satisfaction edges only.
	MethodSet string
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

// buildGraph translates every observed fact, including same-owner references and
// unresolved calls. Package endpoints have no fabricated definition position.
// No partial graph is returned on missing ownership or unknown static endpoints.
func buildGraph(snapshot source.Snapshot, tree ResourceTree) (Graph, error) {
	return buildGraphContext(context.Background(), snapshot, tree)
}

func buildGraphContext(ctx context.Context, snapshot source.Snapshot, tree ResourceTree) (Graph, error) {
	if err := ctx.Err(); err != nil {
		return Graph{}, fmt.Errorf("build graph: %w", err)
	}
	if len(tree.Resources) == 0 {
		return Graph{}, errors.New("build graph: missing resource tree")
	}
	graph := Graph{Limitations: slices.Clone(snapshot.Limitations)}
	symbols := make(map[SymbolID]Symbol)
	for _, resource := range tree.Resources {
		graph.Resources = append(graph.Resources, resource)
	}
	slices.SortFunc(graph.Resources, func(a, b Resource) int { return cmp.Compare(a.ID, b.ID) })
	for _, pkg := range snapshot.Packages {
		class, ok := tree.PackageClasses[pkg.ID]
		if !ok {
			return Graph{}, fmt.Errorf("build graph: missing classification for %q", pkg.ID)
		}
		id := SymbolID("package:" + pkg.ID)
		symbols[id] = Symbol{ID: id, Name: pkg.ImportPath, PackageID: pkg.ID, Class: class, Owner: tree.PackageOwners[pkg.ID]}
	}
	if err := addDefinitions(symbols, snapshot.Definitions, tree); err != nil {
		return Graph{}, err
	}
	edges, err := graphFacts(snapshot, tree, symbols)
	if err != nil {
		return Graph{}, err
	}
	edges, limitations, err := interfaceEdges(ctx, snapshot, symbols, edges)
	if err != nil {
		return Graph{}, err
	}
	graph.Limitations = append(graph.Limitations, limitations...)
	graph.Edges = edges
	for _, symbol := range symbols {
		graph.Symbols = append(graph.Symbols, symbol)
	}
	slices.SortFunc(graph.Symbols, func(a, b Symbol) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(graph.Edges, compareEdges)
	graph.ResourceEdges = aggregateResources(graph.Edges, symbols)
	if err := ctx.Err(); err != nil {
		return Graph{}, fmt.Errorf("build graph: %w", err)
	}
	return graph, nil
}

func addDefinitions(symbols map[SymbolID]Symbol, definitions []source.Definition, tree ResourceTree) error {
	for _, definition := range definitions {
		class, ok := tree.PackageClasses[definition.PackageID]
		if !ok {
			return fmt.Errorf("build graph: missing definition package %q", definition.PackageID)
		}
		filename, err := canonicalPath(definition.File)
		if err != nil {
			return fmt.Errorf("build graph: normalize definition file %q: %w", definition.File, err)
		}
		owner := tree.SyntaxOwners[SyntaxFile{PackageID: definition.PackageID, Filename: filename}]
		if (class == GovernedPackage || class == GlobalPackage) && owner == "" {
			return fmt.Errorf("build graph: missing syntax owner for %q in %q", definition.File, definition.PackageID)
		}
		id := SymbolID(definition.ID)
		if _, exists := symbols[id]; exists {
			return fmt.Errorf("build graph: duplicate symbol %q", id)
		}
		symbols[id] = Symbol{ID: id, Name: definition.Name, PackageID: definition.PackageID, Owner: owner, Class: class, Position: graphPosition(definition.Position)}
	}
	return nil
}

func graphFacts(snapshot source.Snapshot, tree ResourceTree, symbols map[SymbolID]Symbol) ([]Edge, error) {
	var edges []Edge
	for _, fact := range snapshot.Facts {
		if err := addSymbolicTarget(symbols, fact.Source, snapshot, tree); err != nil {
			return nil, err
		}
		if fact.Target != "" {
			if err := addSymbolicTarget(symbols, fact.Target, snapshot, tree); err != nil {
				return nil, err
			}
		} else if fact.Resolved {
			return nil, errors.New("build graph: resolved fact without target")
		}
		edges = append(edges, Edge{Kind: EdgeKind(fact.Kind), Source: SymbolID(fact.Source), Target: SymbolID(fact.Target), Position: graphPosition(fact.Position), Resolved: fact.Resolved})
	}
	return edges, nil
}

func aggregateResources(edges []Edge, symbols map[SymbolID]Symbol) []ResourceEdge {
	var result []ResourceEdge
	type resourceKey struct {
		from, to ResourceID
		kind     EdgeKind
	}
	indices := make(map[resourceKey]int)
	for _, edge := range edges {
		from, to := symbols[edge.Source].Owner, symbols[edge.Target].Owner
		if from == "" || to == "" {
			continue
		}
		key := resourceKey{from, to, edge.Kind}
		index, exists := indices[key]
		if !exists {
			index = len(result)
			indices[key] = index
			result = append(result, ResourceEdge{Source: from, Target: to, Kind: edge.Kind})
		}
		result[index].Evidence = append(result[index].Evidence, edge)
	}
	slices.SortFunc(result, func(a, b ResourceEdge) int {
		return cmp.Or(cmp.Compare(a.Source, b.Source), cmp.Compare(a.Target, b.Target), cmp.Compare(a.Kind, b.Kind))
	})
	return result
}

func graphPosition(pos source.Position) token.Position {
	return token.Position{Filename: pos.File, Line: pos.Line, Column: pos.Column, Offset: pos.Offset}
}

func compareEdges(a, b Edge) int {
	return cmp.Or(cmp.Compare(a.Position.Filename, b.Position.Filename), cmp.Compare(a.Position.Offset, b.Position.Offset),
		cmp.Compare(a.Position.Line, b.Position.Line), cmp.Compare(a.Position.Column, b.Position.Column),
		cmp.Compare(a.Source, b.Source), cmp.Compare(a.Target, b.Target), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Concrete, b.Concrete), cmp.Compare(a.MethodSet, b.MethodSet), cmp.Compare(boolInt(a.Resolved), boolInt(b.Resolved)))
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func addSymbolicTarget(symbols map[SymbolID]Symbol, target source.ObjectID, snapshot source.Snapshot, tree ResourceTree) error {
	id := SymbolID(target)
	if _, exists := symbols[id]; exists {
		return nil
	}
	// Source extraction explicitly identifies predeclared objects. These are
	// language primitives, not unclassified repository packages.
	if strings.HasPrefix(string(id), "builtin:") {
		symbols[id] = Symbol{ID: id, Name: string(id), Class: ExternalPackage}
		return nil
	}
	// A dependency object without selected syntax still has a known package.
	// Choose the longest exact package prefix; test-variant IDs remain distinct.
	packageID := ""
	for _, pkg := range snapshot.Packages {
		if strings.HasPrefix(string(id), "package:"+pkg.ID+":") && len(pkg.ID) > len(packageID) {
			packageID = pkg.ID
		}
	}
	if packageID == "" {
		return fmt.Errorf("build graph: unknown target %q", id)
	}
	symbols[id] = Symbol{ID: id, Name: string(id), PackageID: packageID, Owner: tree.PackageOwners[packageID], Class: tree.PackageClasses[packageID]}
	return nil
}
