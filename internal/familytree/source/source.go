// Package source owns Go tooling facts only. It never imports the parent
// familytree resource or assigns architectural policy. Loading is not implemented.
package source

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// ErrNotImplemented identifies unavailable source analysis.
var ErrNotImplemented = errors.New("source: not implemented")

// Config describes build selection without selecting architectural policy.
type Config struct {
	Dir, GOOS, GOARCH        string
	Patterns, BuildTags, Env []string
	Tests                    bool
}

// Position preserves a source location independently of a token.FileSet.
type Position struct {
	File                 string
	Line, Column, Offset int
}

// ObjectID identifies a source object within a snapshot.
type ObjectID string

// FactKind distinguishes calls, references, imports and bindings.
type FactKind string

// Definition retains its analysis-local Go object; it is not a wire format.
type Definition struct {
	ID                    ObjectID
	Name, PackageID, File string
	Position              Position
	Object                types.Object
}

// Fact records an observed relationship, including unresolved targets.
type Fact struct {
	Kind           FactKind
	Source, Target ObjectID
	Position       Position
	Resolved       bool
	Detail         string
}

// Package contains build-selected syntax and type information.
type Package struct {
	ID, ImportPath, ModulePath, Dir string
	Files                           []*ast.File
	FileSet                         *token.FileSet
	Info                            *types.Info
	Types                           *types.Package
}

// Limitation records an analysis uncertainty rather than inventing an edge.
type Limitation struct {
	Position Position
	Reason   string
}

// Snapshot is source-only input to the parent resource's analysis.
type Snapshot struct {
	Packages    []Package
	Definitions []Definition
	Facts       []Fact
	Limitations []Limitation
}

// Load is an honest stub: it neither loads files nor returns an empty success.
func Load(ctx context.Context, _ Config) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, fmt.Errorf("load source: %w", err)
	}
	return Snapshot{}, fmt.Errorf("load source: %w", ErrNotImplemented)
}
