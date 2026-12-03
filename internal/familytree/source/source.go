// Package source owns Go tooling facts only. It never imports the parent
// familytree resource or assigns architectural policy.
package source

import (
	"errors"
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

// FactKind distinguishes calls, references, selectors, imports and bindings.
type FactKind string

// Source relationship kinds are independent of architectural policy.
const (
	Reference FactKind = "reference"
	Selector  FactKind = "selector"
	Import    FactKind = "import"
	Call      FactKind = "call"
	Binding   FactKind = "binding"
)

// Definition retains its analysis-local Go object; it is not a wire format.
// File, closure and grouped-declaration containers have no Object. Aliases retain their declared
// objects; generated definitions are treated exactly like ordinary source.
// Implicit type-switch locals are positioned at their declaring case clause,
// since distinct case objects share the guard identifier's Go object position.
type Definition struct {
	ID                    ObjectID
	Name, PackageID, File string
	Position              Position
	Object                types.Object
}

// Fact records an observed relationship, including unresolved targets.
// Import targets use "package:" followed by the loaded package ID. Builtins
// and objects without selected syntax have symbolic targets, not invented
// definitions. Resolved is false for dynamic calls and anonymous binding
// targets; binding types remain available even without a named target.
// Selector facts supplement Reference facts for selected fields, methods and
// package-qualified names. Both identify the selected object at the selector's
// identifier position; a selector does not imply a statically resolved call.
type Fact struct {
	Kind           FactKind
	Source, Target ObjectID
	Position       Position
	Resolved       bool
	Detail         string
	// Binding types retain the actual Go types, including pointer method sets
	// and alias spelling. Target identifies a named interface when available.
	// Destinations are runtime interfaces, not type-parameter constraints.
	FromType, ToType types.Type
}

// Package contains build-selected syntax and type information.
type Package struct {
	ID, ImportPath, ModulePath, Dir string
	Files                           []*ast.File
	FileSet                         *token.FileSet
	Info                            *types.Info
	Types                           *types.Package
	compilerOrigins                 map[*ast.File][]string
	downloadedModuleDir             string
}

// DownloadedModuleDir returns the resolved directory of a versioned dependency.
// Only Load establishes this provenance from Go tooling. Main/workspace modules
// and filesystem replacements have no downloaded-module provenance. Callers must
// still canonicalize this directory and validate syntax containment within it.
func (p Package) DownloadedModuleDir() string {
	return p.downloadedModuleDir
}

// CompilerOrigins returns build-selected source filenames for syntax synthesized
// by the trusted Go toolchain (for example CGO output). Only Load establishes
// this provenance; handwritten generated files and line directives do not. The
// caller must still canonicalize and validate every origin before using it.
func (p Package) CompilerOrigins(file *ast.File) []string {
	return append([]string(nil), p.compilerOrigins[file]...)
}

// Limitation records an analysis uncertainty rather than inventing an edge.
type Limitation struct {
	Position Position
	Reason   string
}

// Snapshot is source-only input to the parent resource's analysis.
// Load populates Packages; Extract derives Definitions, Facts and Limitations.
type Snapshot struct {
	Packages    []Package
	Definitions []Definition
	Facts       []Fact
	Limitations []Limitation
}
