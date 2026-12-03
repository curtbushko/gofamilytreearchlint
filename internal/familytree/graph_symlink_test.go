package familytree

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// ARCH-001: physical and aliased roots must use the same canonical ownership,
// without rewriting the source's original symbol identity or position.
func TestGraphSymlinkRoot(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile: "module example.com/alias\n\ngo 1.25\n",
		ownershipAppSource: `package app
import (
 "example.com/alias/app/child"
 "example.com/alias/app/child/leaf"
)
func Run() { child.Open(); leaf.Open() }
`,
		"app/child/code.go":      "package child\nfunc Open() {}\n",
		"app/child/leaf/code.go": "package leaf\nfunc Open() {}\n",
	})
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	type verdict struct {
		Rule           RuleID
		Source, Target ResourceID
		Kind           EdgeKind
		File           string
		Line, Column   int
	}
	var physical []verdict
	for _, input := range []string{root, alias} {
		t.Run(filepath.Base(input), func(t *testing.T) {
			analysis := dependencyAnalysis(t, input, []string{"app"}, false, nil)
			symbols := make(map[SymbolID]Symbol)
			for _, symbol := range analysis.Graph.Symbols {
				symbols[symbol.ID] = symbol
			}
			for _, definition := range analysis.Source.Definitions {
				symbol := symbols[SymbolID(definition.ID)]
				wantOwner := ResourceID(filepath.ToSlash(filepath.Dir(mustRelativeGraphPath(t, input, definition.File))))
				if symbol.Owner != wantOwner || symbol.Position != graphPosition(definition.Position) {
					t.Fatalf("definition ownership/position changed: %+v; definition %+v", symbol, definition)
				}
			}
			diagnostics, err := check(t.Context(), analysis, dependencyRules())
			if err != nil {
				t.Fatal(err)
			}
			var got []verdict
			for _, d := range diagnostics {
				if d.Rule != ruleSkipped || d.SourceOwner != "app" || d.TargetOwner != depLeaf {
					t.Fatalf("unexpected dependency verdict: %+v", d)
				}
				got = append(got, verdict{d.Rule, d.SourceOwner, d.TargetOwner, d.Dependency, mustRelativeGraphPath(t, input, d.Position.Filename), d.Position.Line, d.Position.Column})
			}
			if len(got) == 0 {
				t.Fatal("missing skipped-child diagnostics")
			}
			if input == root {
				physical = got
			} else if !reflect.DeepEqual(got, physical) {
				t.Fatalf("aliased verdicts = %+v, physical = %+v", got, physical)
			}
		})
	}
}

func mustRelativeGraphPath(t *testing.T, root, path string) string {
	t.Helper()
	relative, err := filepath.Rel(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return relative
}
