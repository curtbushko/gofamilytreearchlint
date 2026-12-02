package familytree

import "context"

// SatisfactionRule is the proposed FTA004 value/pointer method-set check.
type SatisfactionRule struct{}

// ID returns the provisional satisfaction identifier.
func (SatisfactionRule) ID() RuleID { return "FTA004" }

// Check is unavailable; it does not reduce structural checking to assignments.
func (r SatisfactionRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	return nil, unavailableRule(ctx, r.ID())
}

// BindingRule is the proposed FTA005 explicit offending-binding check.
type BindingRule struct{}

// ID returns the provisional binding identifier.
func (BindingRule) ID() RuleID { return "FTA005" }

// Check reports unavailable binding analysis.
func (r BindingRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	return nil, unavailableRule(ctx, r.ID())
}

// DuplicateNameRule is the proposed FTA007 ancestry-only interface-name warning.
type DuplicateNameRule struct{}

// ID returns the provisional duplicate-name identifier.
func (DuplicateNameRule) ID() RuleID { return "FTA007" }

// Check reports unavailable duplicate-name analysis.
func (r DuplicateNameRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	return nil, unavailableRule(ctx, r.ID())
}
