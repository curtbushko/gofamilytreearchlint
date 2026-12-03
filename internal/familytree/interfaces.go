package familytree

import (
	"context"
	"errors"
	"fmt"
	"go/types"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	ruleSatisfaction = "FTA004"
	ruleBinding      = "FTA005"
	satisfactionEdge = "satisfaction"
	bindingEdge      = "binding"
)

// SatisfactionRule is the proposed FTA004 value/pointer method-set check.
type SatisfactionRule struct{}

// ID returns the provisional satisfaction identifier.
func (SatisfactionRule) ID() RuleID { return ruleSatisfaction }

// Check checks independently observed value and pointer satisfaction, not uses.
// One diagnostic describes each concrete/interface pair, even if both sets match.
func (r SatisfactionRule) Check(ctx context.Context, analysis Analysis) ([]Diagnostic, error) {
	return checkInterfaces(ctx, analysis, r.ID(), satisfactionEdge)
}

// BindingRule is the proposed FTA005 explicit offending-binding check.
type BindingRule struct{}

// ID returns the provisional binding identifier.
func (BindingRule) ID() RuleID { return ruleBinding }

// Check reports explicit bindings separately, retaining caller and concrete owner.
func (r BindingRule) Check(ctx context.Context, analysis Analysis) ([]Diagnostic, error) {
	return checkInterfaces(ctx, analysis, r.ID(), bindingEdge)
}

func checkInterfaces(ctx context.Context, analysis Analysis, code RuleID, kind EdgeKind) ([]Diagnostic, error) {
	if err := validateInterfaceAnalysis(ctx, analysis); err != nil {
		return nil, fmt.Errorf("check %s: %w", code, err)
	}
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range analysis.Graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	var bindingTypes map[Edge]bool
	if kind == bindingEdge {
		var err error
		bindingTypes, err = concreteBindings(ctx, analysis.Source)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", code, err)
		}
	}
	type pair struct{ concrete, target SymbolID }
	seen := make(map[pair]bool)
	var diagnostics []Diagnostic
	for _, edge := range analysis.Graph.Edges {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("check %s: %w", code, err)
		}
		if edge.Kind != kind || (kind == bindingEdge && !bindingTypes[edge]) {
			continue
		}
		key := pair{edge.Concrete, edge.Target}
		if kind == satisfactionEdge && seen[key] {
			continue
		}
		seen[key] = true
		diagnostic, forbidden, err := interfaceDiagnostic(analysis.Tree, symbols, edge, code)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", code, err)
		}
		if forbidden {
			diagnostics = append(diagnostics, diagnostic)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check %s: %w", code, err)
	}
	return diagnostics, nil
}

func validateInterfaceAnalysis(ctx context.Context, analysis Analysis) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(analysis.Tree.Resources) == 0 || len(analysis.Graph.Resources) == 0 || len(analysis.Source.Packages) == 0 {
		return errors.New("missing interface analysis")
	}
	return nil
}

// Binding compatibility uses actual instantiated/pointer types, not origins.
// Interface-to-interface conversions do not establish a concrete implementation.
func concreteBindings(ctx context.Context, snapshot source.Snapshot) (map[Edge]bool, error) {
	definitions := typeDefinitions(snapshot)
	bindings := make(map[Edge]bool)
	for _, fact := range snapshot.Facts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if fact.Kind != source.Binding || fact.FromType == nil || fact.ToType == nil {
			continue
		}
		if _, isInterface := fact.FromType.Underlying().(*types.Interface); isInterface {
			continue
		}
		from, fromOK := definitions[namedDefinition(fact.FromType)]
		to, toOK := definitions[namedDefinition(fact.ToType)]
		iface, ok := fact.ToType.Underlying().(*types.Interface)
		if !fromOK || !toOK || !ok || !iface.IsMethodSet() || !types.Implements(fact.FromType, iface) {
			continue
		}
		bindings[Edge{Kind: bindingEdge, Source: SymbolID(fact.Source), Target: SymbolID(to.ID), Concrete: SymbolID(from.ID), Position: graphPosition(fact.Position), Resolved: true}] = true
	}
	return bindings, nil
}

func interfaceDiagnostic(tree ResourceTree, symbols map[SymbolID]Symbol, edge Edge, code RuleID) (Diagnostic, bool, error) {
	from, fromOK := symbols[edge.Concrete]
	to, toOK := symbols[edge.Target]
	caller, callerOK := symbols[edge.Source]
	if !fromOK || !toOK || !callerOK {
		return Diagnostic{}, false, errors.New("missing interface endpoint or binding caller")
	}
	path, forbidden, err := forbiddenSatisfaction(tree, from, to)
	if err != nil || !forbidden {
		return Diagnostic{}, false, err
	}
	return Diagnostic{Rule: code, Severity: severityError, Position: edge.Position,
		Source: edge.Source, Target: edge.Target, SourceOwner: caller.Owner, TargetOwner: to.Owner,
		Concrete: edge.Concrete, ConcreteOwner: from.Owner, Dependency: edge.Kind, TreePath: path,
		Reason: fmt.Sprintf("%s: concrete type %s satisfies non-immediate ancestor interface %s", edge.Kind, from.Name, to.Name),
		Fix:    "Define the consumed interface in the immediate parent, or move shared contracts into repository-root pkg/."}, true, nil
}

func forbiddenSatisfaction(tree ResourceTree, concrete, iface Symbol) ([]ResourceID, bool, error) {
	for _, symbol := range []Symbol{concrete, iface} {
		if err := validateEndpoint(tree, symbol); err != nil {
			return nil, false, err
		}
	}
	if concrete.Class != GovernedPackage || iface.Class != GovernedPackage {
		return nil, false, nil
	}
	// relation is queried ancestor -> implementation so the diagnostic explains
	// the intervening ownership path in the same direction as the design.
	rel, path, err := relation(tree, iface.Owner, concrete.Owner)
	return path, rel == Descendant, err
}

// DuplicateNameRule is the proposed FTA007 ancestry-only interface-name warning.
type DuplicateNameRule struct{}

// ID returns the provisional duplicate-name identifier.
func (DuplicateNameRule) ID() RuleID { return "FTA007" }

// Check reports unavailable duplicate-name analysis.
func (r DuplicateNameRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	return nil, unavailableRule(ctx, r.ID())
}
