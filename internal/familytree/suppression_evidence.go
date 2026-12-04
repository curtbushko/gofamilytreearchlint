package familytree

import (
	"fmt"
	"go/token"
)

// contextualizeSuppressions attaches source/disk evidence after filtering. A
// directive is not a Go object or a runtime dependency: its physical location is
// its identity, and its path is the single resource containing the association.
// Directives without a named graph declaration target themselves instead.
func contextualizeSuppressions(analysis Analysis, diagnostics []Diagnostic) error {
	pending := make(map[token.Position]int)
	for i, d := range diagnostics {
		switch d.Rule {
		case ruleUnknown, ruleMalformed, ruleUnused, ruleForbidden:
			pending[d.Position] = i
		}
	}
	if len(pending) == 0 {
		return nil
	}
	contexts, err := suppressionContexts(analysis, pending)
	if err != nil {
		return err
	}
	// Compiler/test variants can share a physical declaration. Choose a stable
	// existing graph representative, never a fabricated object ID.
	symbols := make(map[token.Position]Symbol)
	for _, symbol := range analysis.Graph.Symbols {
		if !symbol.Position.IsValid() {
			continue
		}
		previous, exists := symbols[symbol.Position]
		if !exists || symbol.ID < previous.ID {
			symbols[symbol.Position] = symbol
		}
	}
	for position, index := range pending {
		context := contexts[position]
		d := &diagnostics[index]
		d.Source = SymbolID(fmt.Sprintf("directive:%s:%d", position.Filename, position.Offset))
		d.Target = d.Source
		d.SourceOwner, d.TargetOwner = context.owner, context.owner
		d.Dependency = "suppression"
		d.TreePath = []ResourceID{context.owner}
		if symbol, exists := symbols[context.declaration]; exists {
			d.Target, d.TargetOwner = symbol.ID, symbol.Owner
		}
	}
	return nil
}

type suppressionContext struct {
	owner       ResourceID
	declaration token.Position
}

func suppressionContexts(analysis Analysis, pending map[token.Position]int) (map[token.Position]suppressionContext, error) {
	contexts := make(map[token.Position]suppressionContext)
	for _, pkg := range analysis.Source.Packages {
		if pkg.FileSet == nil {
			continue
		}
		for _, file := range pkg.Files {
			if file == nil {
				continue
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					position := pkg.FileSet.PositionFor(comment.Pos(), false)
					_, needed := pending[position]
					if !needed {
						continue
					}
					filename, err := canonicalPath(position.Filename)
					if err != nil {
						return nil, fmt.Errorf("suppression evidence: normalize source: %w", err)
					}
					owner := analysis.Tree.SyntaxOwners[SyntaxFile{PackageID: pkg.ID, Filename: filename}]
					if owner == "" {
						return nil, fmt.Errorf("suppression evidence: missing owner for %s", position)
					}
					context := suppressionContext{owner: owner}
					if declarations := followingDeclarations(pkg.FileSet, file, group); len(declarations) > 0 {
						context.declaration = declarations[0]
					}
					contexts[position] = context
				}
			}
		}
	}
	if len(contexts) != len(pending) {
		return nil, fmt.Errorf("suppression evidence: %d directives missing source context", len(pending)-len(contexts))
	}
	return contexts, nil
}
