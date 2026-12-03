package familytree

import (
	"context"
	"fmt"
)

// RuleID is a provisional diagnostic identifier, not a frozen machine contract.
type RuleID string

// These identifiers and severity remain provisional, internal analysis values.
const (
	ruleSkipped   = "FTA001"
	ruleUpward    = "FTA002"
	ruleBranch    = "FTA003"
	ruleGlobal    = "FTA006"
	severityError = "error"
)

// Rule is the consumer-owned checking seam. Implementations stay in this resource.
type Rule interface {
	ID() RuleID
	Check(ctx context.Context, analysis Analysis) ([]Diagnostic, error)
}

// DependencyRule represents one of the proposed dependency checks 001/002/003/006.
type DependencyRule struct{ Code RuleID }

// ID returns the configured provisional rule identifier.
func (r DependencyRule) ID() RuleID { return r.Code }

// Check reports one diagnostic per observed violating import, call or reference.
// Selector/reference duplicates at the same endpoint and position are collapsed
// to a reference diagnostic; distinct calls and imports remain separately visible.
// Graph evidence is never deduplicated. Binding facts belong to FTA005, not these
// checks: structural compatibility does not invent a runtime dependency.
func (r DependencyRule) Check(ctx context.Context, analysis Analysis) ([]Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check %s: %w", r.ID(), err)
	}
	if err := r.validateAnalysis(analysis); err != nil {
		return nil, err
	}
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range analysis.Graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	seen := make(map[Edge]bool)
	var diagnostics []Diagnostic
	for _, edge := range analysis.Graph.Edges {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("check %s: %w", r.ID(), err)
		}
		dependency, err := isDependency(edge.Kind)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", r.ID(), err)
		}
		if !dependency {
			continue
		}
		// No runtime target is inferred for dynamic calls.
		if !edge.Resolved && edge.Target == "" {
			continue
		}
		from, to, err := dependencyEndpoints(edge, symbols)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", r.ID(), err)
		}
		code, path, err := dependencyVerdict(analysis.Tree, from, to)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", r.ID(), err)
		}
		if code != r.Code {
			continue
		}
		if edge.Kind == "selector" {
			edge.Kind = "reference"
		}
		if seen[edge] {
			continue
		}
		seen[edge] = true
		diagnostics = append(diagnostics, Diagnostic{Rule: r.Code, Severity: severityError, Position: edge.Position,
			Source: edge.Source, Target: edge.Target, SourceOwner: from.Owner, TargetOwner: to.Owner,
			Dependency: edge.Kind, TreePath: path, Reason: fmt.Sprintf("%s dependency from %s to %s violates the resource boundary", edge.Kind, from.Owner, to.Owner),
			Fix: "Follow immediate child boundaries; compose branches in their parent or move shared contracts into repository-root pkg/."})
	}
	return diagnostics, nil
}

func (r DependencyRule) validateAnalysis(analysis Analysis) error {
	switch r.Code {
	case ruleSkipped, ruleUpward, ruleBranch, ruleGlobal:
	default:
		return fmt.Errorf("unknown dependency rule %q", r.Code)
	}
	if len(analysis.Tree.Resources) == 0 || len(analysis.Graph.Resources) == 0 {
		return fmt.Errorf("check %s: missing resource analysis", r.ID())
	}
	return nil
}

func isDependency(kind EdgeKind) (bool, error) {
	switch kind {
	case "call", "reference", "selector", "import":
		return true, nil
	case bindingEdge, satisfactionEdge:
		return false, nil
	default:
		return false, fmt.Errorf("unsupported dependency kind %q", kind)
	}
}

func dependencyEndpoints(edge Edge, symbols map[SymbolID]Symbol) (Symbol, Symbol, error) {
	from, ok := symbols[edge.Source]
	if !ok {
		return Symbol{}, Symbol{}, fmt.Errorf("missing source %q", edge.Source)
	}
	to, ok := symbols[edge.Target]
	if !ok {
		return Symbol{}, Symbol{}, fmt.Errorf("missing target %q", edge.Target)
	}
	return from, to, nil
}

func validateEndpoint(tree ResourceTree, symbol Symbol) error {
	switch symbol.Class {
	case ExternalPackage:
	case GlobalPackage, GovernedPackage:
		resource, exists := tree.Resources[symbol.Owner]
		if !exists || resource.Class != symbol.Class {
			return fmt.Errorf("invalid owner for symbol %q", symbol.ID)
		}
	case UnclassifiedPackage:
		return fmt.Errorf("unclassified dependency endpoint %q", symbol.ID)
	default:
		return fmt.Errorf("unknown classification for %q", symbol.ID)
	}
	return nil
}

func dependencyVerdict(tree ResourceTree, from, to Symbol) (RuleID, []ResourceID, error) {
	for _, symbol := range []Symbol{from, to} {
		if err := validateEndpoint(tree, symbol); err != nil {
			return "", nil, err
		}
	}
	if from.Class == ExternalPackage || to.Class == ExternalPackage || to.Class == GlobalPackage {
		return "", nil, nil
	}
	rel, path, err := relation(tree, from.Owner, to.Owner)
	if err != nil {
		return "", nil, err
	}
	if from.Class == GlobalPackage {
		return ruleGlobal, path, nil
	}
	switch rel {
	case Self, Child, RootToRoot:
		return "", nil, nil
	case Descendant:
		return ruleSkipped, path, nil
	case Ancestor:
		return ruleUpward, path, nil
	case CrossBranch, CrossRoot:
		return ruleBranch, path, nil
	default:
		return "", nil, fmt.Errorf("unsupported dependency relation %q", rel)
	}
}

func defaultRules() []Rule {
	return []Rule{
		DependencyRule{Code: ruleSkipped}, DependencyRule{Code: ruleUpward},
		DependencyRule{Code: ruleBranch}, SatisfactionRule{}, BindingRule{},
		DependencyRule{Code: ruleGlobal}, DuplicateNameRule{},
	}
}

func unavailableRule(ctx context.Context, code RuleID) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("check %s: %w", code, err)
	}
	return fmt.Errorf("check %s: %w", code, ErrNotImplemented)
}

func check(ctx context.Context, analysis Analysis, rules []Rule) ([]Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check: %w", err)
	}
	var diagnostics []Diagnostic
	for _, rule := range rules {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("check: %w", err)
		}
		found, err := rule.Check(ctx, analysis)
		if err != nil {
			return nil, fmt.Errorf("rule %s: %w", rule.ID(), err)
		}
		diagnostics = append(diagnostics, found...)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check: %w", err)
	}
	return diagnostics, nil
}
