package familytree

import (
	"fmt"
	"go/token"
	"io"
)

// Severity describes errors and warnings; encoding and identifiers remain open.
type Severity string

// Diagnostic retains actionable source evidence without selecting a wire schema.
type Diagnostic struct {
	Rule                     RuleID
	Severity                 Severity
	Position                 token.Position
	Source, Target           SymbolID
	SourceOwner, TargetOwner ResourceID
	Dependency               EdgeKind
	// Concrete is distinct from Source, which is the caller for explicit bindings.
	Concrete      SymbolID
	ConcreteOwner ResourceID
	TreePath      []ResourceID
	Reason, Fix   string
}

func writeDiagnostics(_ io.Writer, _ string, _ []Diagnostic) error {
	return fmt.Errorf("write diagnostics: %w", ErrNotImplemented)
}

func writeGraph(_ io.Writer, _ Graph) error {
	return fmt.Errorf("write graph: %w", ErrNotImplemented)
}
