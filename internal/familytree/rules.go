package familytree

import (
	"context"
	"fmt"
)

// RuleID is a provisional diagnostic identifier, not a frozen machine contract.
type RuleID string

// Rule is the consumer-owned checking seam. Implementations stay in this resource.
type Rule interface {
	ID() RuleID
	Check(ctx context.Context, analysis Analysis) ([]Diagnostic, error)
}

// DependencyRule represents one of the proposed dependency checks 001/002/003/006.
type DependencyRule struct{ Code RuleID }

// ID returns the configured provisional rule identifier.
func (r DependencyRule) ID() RuleID { return r.Code }

// Check reports unavailable dependency checking rather than declaring code valid.
func (r DependencyRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	return nil, unavailableRule(ctx, r.ID())
}

func defaultRules() []Rule {
	return []Rule{
		DependencyRule{Code: "FTA001"}, DependencyRule{Code: "FTA002"},
		DependencyRule{Code: "FTA003"}, SatisfactionRule{}, BindingRule{},
		DependencyRule{Code: "FTA006"}, DuplicateNameRule{},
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
