package familytree

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	suppressionEvidenceFile     = "app/child/child.go"
	suppressionEvidenceTestFile = "app/child/child_test.go"
)

func TestSuppressionEvidenceMissingContext(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile:    "module example.com/missing\n\ngo 1.25\n",
		duplicateAppFile: "package app\n//familytree:ignore FTA999 -- unknown\ntype Contract interface{}\n",
	})
	analysis := dependencyAnalysis(t, root, []string{ownershipApp}, false, nil)
	_, validation := parseDirectives(analysis.Source)
	if len(validation) != 1 {
		t.Fatalf("expected validation error: %+v", validation)
	}
	for _, tc := range []struct {
		name     string
		analysis Analysis
		position token.Position
		want     string
	}{
		{name: "missing source", position: validation[0].Position, want: "missing source context"},
		{name: "missing owner", analysis: Analysis{Source: analysis.Source}, position: validation[0].Position, want: "missing owner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := []Diagnostic{{Rule: ruleUnknown, Position: tc.position}}
			if err := contextualizeSuppressions(tc.analysis, diagnostics); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("missing evidence must not silently succeed: %v", err)
			}
		})
	}
	if err := contextualizeSuppressions(analysis, validation); err != nil {
		t.Fatalf("recovery with complete source context: %v", err)
	}
	if err := contextualizeSuppressions(Analysis{}, []Diagnostic{{Rule: ruleSkipped}}); err != nil {
		t.Fatalf("ordinary diagnostics require no directive context: %v", err)
	}
}

// Validate the public analysis/render path, not just the presence of JSON keys.
func TestSuppressionDiagnosticEvidence(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile:               "module example.com/evidence\n\ngo 1.25\n",
		duplicateAppFile:            "package app\ntype Contract interface { Parent() }\n",
		suppressionEvidenceTestFile: "package child\n",
		suppressionEvidenceFile: `package child
//line spoof.go:900
//familytree:ignore FTA999 -- unknown
 type Unknown interface { Unknown() }
//familytree:ignore FTA007
 type Malformed interface { Malformed() }
//familytree:ignore FTA007 -- no warning
 type Unused interface { Unused() }
//familytree:ignore FTA001 -- forbidden
 type Forbidden interface { Forbidden() }
//familytree:ignore FTA007 -- no following declaration
`,
	})
	result, err := Analyze(t.Context(), Options{Root: root, Build: source.Config{Tests: true}})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := writeDiagnostics(&output, renderJSON, result.Diagnostics); err != nil {
		t.Fatal(err)
	}
	var diagnostics []Diagnostic
	if err := json.Unmarshal(output.Bytes(), &diagnostics); err != nil {
		t.Fatal(err)
	}
	counts := make(map[RuleID]int)
	for _, d := range diagnostics {
		counts[d.Rule]++
		if d.Severity != severityError || d.Position.Filename != filepath.Join(root, suppressionEvidenceFile) || d.Position.Column != 1 {
			t.Errorf("lost directive position/severity: %+v", d)
		}
		wantSource := SymbolID(fmt.Sprintf("directive:%s:%d", d.Position.Filename, d.Position.Offset))
		if d.Source != wantSource || d.SourceOwner != depChild || d.TargetOwner != d.SourceOwner || d.Dependency != "suppression" || !slices.Equal(d.TreePath, []ResourceID{depChild}) {
			t.Errorf("missing directive identity/ownership: %+v", d)
		}
		if d.Position.Line == 11 {
			if d.Target != d.Source {
				t.Errorf("unattached directive must target itself, not invent a declaration: %+v", d)
			}
		} else {
			if !slices.ContainsFunc(result.Graph.Symbols, func(s Symbol) bool {
				return s.ID == d.Target && s.Owner == d.TargetOwner && s.Position.Line == d.Position.Line+1
			}) {
				t.Errorf("missing following declaration identity: %+v", d)
			}
		}
		var text bytes.Buffer
		if err := writeDiagnostics(&text, textFormat, []Diagnostic{d}); err != nil {
			t.Fatal(err)
		}
		for _, evidence := range []string{strconv.Quote(string(d.Source)), strconv.Quote(string(d.Target)), depChild, "suppression"} {
			if !strings.Contains(text.String(), evidence) {
				t.Errorf("text lost %q: %s", evidence, &text)
			}
		}
	}
	if len(diagnostics) != 5 {
		t.Fatalf("unexpected diagnostics (or duplicate test variants): %+v", diagnostics)
	}
	for rule, want := range map[RuleID]int{ruleUnknown: 1, ruleMalformed: 1, ruleUnused: 2, ruleForbidden: 1} {
		if counts[rule] != want {
			t.Errorf("%s count = %d, want %d", rule, counts[rule], want)
		}
	}
}
