package familytree

import (
	"go/token"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// Directive retains a declaration-local warning request and its explanation.
type Directive struct {
	Rule                  RuleID
	Reason                string
	Position, Declaration token.Position
}

// parseDirectives is an inert skeleton helper, not a successful parser. It must
// remain outside Analyze until parsing and validation diagnostics are implemented.
func parseDirectives(_ source.Snapshot) ([]Directive, []Diagnostic) { return nil, nil }

// applySuppressions is an inert skeleton helper: it preserves all diagnostics,
// including warnings. It must not be used to claim suppression support.
func applySuppressions(diags []Diagnostic, _ []Directive) []Diagnostic { return diags }
