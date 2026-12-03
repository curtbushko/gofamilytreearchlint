package familytree

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// Directive retains a declaration-local warning request and its explanation.
// Declaration is the physical name position, never a declaration body range.
type Directive struct {
	Rule                  RuleID
	Reason                string
	Position, Declaration token.Position
	// Additional direct names in a grouped declaration (never nested bodies).
	declarations []token.Position
}

const (
	warningRule   RuleID = "FTA007"
	ruleUnknown   RuleID = "FTA008"
	ruleMalformed RuleID = "FTA009"
	ruleUnused    RuleID = "FTA010"
	ruleForbidden RuleID = "FTA011"
)

// parseDirectives validates syntax before consulting the frozen rule registry.
// Physical positions deduplicate syntax repeated in compiler/test variants and
// prevent //line directives from moving an exemption to another declaration.
func parseDirectives(snapshot source.Snapshot) ([]Directive, []Diagnostic) {
	var directives []Directive
	var diagnostics []Diagnostic
	seen := make(map[token.Position]bool)
	for _, pkg := range snapshot.Packages {
		if pkg.FileSet == nil {
			continue
		}
		for _, file := range pkg.Files {
			if file == nil {
				continue
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if !strings.HasPrefix(comment.Text, "//") {
						continue
					}
					text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
					if !strings.HasPrefix(text, "familytree:ignore") {
						continue
					}
					position := pkg.FileSet.PositionFor(comment.Pos(), false)
					if seen[position] {
						continue
					}
					seen[position] = true
					directive, code := parseDirective(text)
					if trailingDirective(pkg.FileSet, file, comment) {
						code = ruleMalformed
					}
					directive.Position = position
					if code != "" {
						diagnostics = append(diagnostics, directiveDiagnostic(code, directive))
						continue
					}
					directive.declarations = followingDeclarations(pkg.FileSet, file, group)
					if len(directive.declarations) > 0 {
						directive.Declaration = directive.declarations[0]
					}
					directives = append(directives, directive)
				}
			}
		}
	}
	slices.SortFunc(directives, func(a, b Directive) int { return compareDirectivePosition(a.Position, b.Position) })
	slices.SortFunc(diagnostics, func(a, b Diagnostic) int { return compareDirectivePosition(a.Position, b.Position) })
	return directives, diagnostics
}

func compareDirectivePosition(a, b token.Position) int {
	if order := strings.Compare(a.Filename, b.Filename); order != 0 {
		return order
	}
	return a.Offset - b.Offset
}

func parseDirective(text string) (Directive, RuleID) {
	fields := strings.Fields(text)
	directive := Directive{}
	if len(fields) < 4 || fields[0] != "familytree:ignore" || fields[2] != "--" {
		return directive, ruleMalformed
	}
	directive.Rule = RuleID(fields[1])
	_, explanation, _ := strings.Cut(text, "--")
	directive.Reason = strings.TrimSpace(explanation)
	id := string(directive.Rule)
	if len(id) != 6 || !strings.HasPrefix(id, "FTA") {
		return directive, ruleMalformed
	}
	for _, digit := range id[3:] {
		if digit < '0' || digit > '9' {
			return directive, ruleMalformed
		}
	}
	switch directive.Rule {
	case warningRule:
		return directive, ""
	case "FTA001", "FTA002", "FTA003", "FTA004", "FTA005", "FTA006", ruleUnknown, ruleMalformed, ruleUnused, ruleForbidden:
		return directive, ruleForbidden
	default:
		return directive, ruleUnknown
	}
}

func trailingDirective(fs *token.FileSet, file *ast.File, comment *ast.Comment) bool {
	line := fs.PositionFor(comment.Pos(), false).Line
	trailing := false
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			return false
		}
		if _, ok := node.(*ast.CommentGroup); ok {
			return false
		}
		if node.End() <= comment.Pos() && fs.PositionFor(node.End(), false).Line == line {
			trailing = true
		}
		return true
	})
	return trailing
}

// A group-level directive covers its direct names; a spec-level directive
// covers only that spec. Neither can exempt a declaration nested in a body.
func followingDeclarations(fs *token.FileSet, file *ast.File, group *ast.CommentGroup) []token.Position {
	var found []token.Position
	matched := false
	end := fs.PositionFor(group.End(), false)
	ast.Inspect(file, func(node ast.Node) bool {
		if matched {
			return false
		}
		var start token.Pos
		var names []*ast.Ident
		switch decl := node.(type) {
		case *ast.GenDecl:
			start = decl.Pos()
			for _, spec := range decl.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					names = append(names, spec.Name)
				case *ast.ValueSpec:
					names = append(names, spec.Names...)
				}
			}
		case *ast.TypeSpec:
			start, names = decl.Pos(), []*ast.Ident{decl.Name}
		case *ast.ValueSpec:
			start, names = decl.Pos(), decl.Names
		case *ast.FuncDecl:
			start, names = decl.Pos(), []*ast.Ident{decl.Name}
		case *ast.ImportSpec:
			start = decl.Pos()
		}
		if start.IsValid() {
			pos := fs.PositionFor(start, false)
			if pos.Filename == end.Filename && pos.Line == end.Line+1 {
				// AST traversal is lexical: select the first declaration/spec,
				// then exclude its body and later declarations on the same line.
				matched = true
				for _, name := range names {
					found = append(found, fs.PositionFor(name.Pos(), false))
				}
				return false
			}
		}
		return true
	})
	return found
}

func directiveDiagnostic(code RuleID, d Directive) Diagnostic {
	var reason string
	switch code {
	case ruleUnknown:
		reason = fmt.Sprintf("unknown rule ID %q in ignore directive", d.Rule)
	case ruleMalformed:
		reason = "malformed ignore directive: use //familytree:ignore FTA007 -- non-empty explanation (IDs require uppercase FTA and exactly three ASCII digits)"
	case ruleUnused:
		reason = "unused FTA007 suppression: no matching warning on the immediately following declaration"
	case ruleForbidden:
		reason = fmt.Sprintf("rule %s is an error and cannot be suppressed", d.Rule)
	}
	return Diagnostic{Rule: code, Severity: severityError, Position: d.Position, Reason: reason, Fix: "Remove the directive or place //familytree:ignore FTA007 -- explanation immediately before the warned declaration; hard errors must be fixed."}
}

// applySuppressions filters only a matching warning at the named declaration.
// Each matching physical request is used; repeated requests do not create false
// unused errors. All hard and validation diagnostics survive unchanged.
func applySuppressions(diags []Diagnostic, directives []Directive) []Diagnostic {
	used := make([]bool, len(directives))
	var result []Diagnostic
	for _, diagnostic := range diags {
		suppressed := false
		if diagnostic.Rule == warningRule && diagnostic.Severity == severityWarning {
			for i, directive := range directives {
				if directive.Rule == warningRule && directive.Reason != "" && directive.Declaration.IsValid() && directiveMatches(directive, diagnostic.Position) {
					used[i] = true
					suppressed = true
				}
			}
		}
		if !suppressed {
			result = append(result, diagnostic)
		}
	}
	for i, directive := range directives {
		if !used[i] && directive.Rule == warningRule && directive.Reason != "" {
			result = append(result, directiveDiagnostic(ruleUnused, directive))
		}
	}
	return result
}

func directiveMatches(d Directive, position token.Position) bool {
	if sameDeclaration(d.Declaration, position) {
		return true
	}
	for _, declaration := range d.declarations {
		if sameDeclaration(declaration, position) {
			return true
		}
	}
	return false
}

func sameDeclaration(a, b token.Position) bool {
	return a.Filename == b.Filename && a.Line == b.Line && a.Column == b.Column
}
