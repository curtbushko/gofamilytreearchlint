package familytree

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	constructedPlatform    = "internal/platform"
	constructedChild       = "internal/platform/child"
	constructedLeaf        = "internal/platform/child/leaf"
	constructedSibling     = "internal/platform/sibling"
	constructedContracts   = "internal/contracts"
	constructedMiddle      = "internal/contracts/middle"
	constructedDeep        = "internal/contracts/middle/deep"
	constructedReverse     = "pkg/reverse"
	constructedSuppression = "suppression"
	constructedName        = "name"
	constructedRun         = "Run"
)

type constructedExpectation struct {
	rule                     RuleID
	file                     string
	line, column             int
	kind                     EdgeKind
	sourceName, targetName   string
	sourceOwner, targetOwner ResourceID
	path                     []ResourceID
}

// Independent source anchors, not a snapshot generated from analyzer output.
// Calls are anchored at the whole expression; directives at the comment start.
func constructedExpectations() []constructedExpectation {
	return []constructedExpectation{
		{ruleSkipped, constructedPlatform + "/platform.go", 8, 28, EdgeKind(source.Call), constructedRun, "Open", constructedPlatform, constructedLeaf, []ResourceID{constructedPlatform, constructedChild, constructedLeaf}},
		{ruleUpward, constructedChild + "/broken.go", 10, 28, EdgeKind(source.Call), constructedRun, constructedRun, constructedChild, constructedPlatform, []ResourceID{constructedChild, constructedPlatform}},
		{ruleBranch, constructedChild + "/broken.go", 10, 45, EdgeKind(source.Call), constructedRun, "Label", constructedChild, constructedSibling, []ResourceID{constructedChild, constructedPlatform, constructedSibling}},
		{ruleBranch, constructedChild + "/broken_test.go", 11, 5, EdgeKind(source.Call), "TestLabel", "Label", constructedChild, constructedSibling, []ResourceID{constructedChild, constructedPlatform, constructedSibling}},
		{ruleSatisfaction, constructedDeep + "/broken.go", 7, 6, satisfactionEdge, "DB", duplicateStore, constructedDeep, constructedContracts, []ResourceID{constructedContracts, constructedMiddle, constructedDeep}},
		{ruleBinding, constructedDeep + "/broken.go", 11, 29, bindingEdge, "Bound", duplicateStore, constructedDeep, constructedContracts, []ResourceID{constructedContracts, constructedMiddle, constructedDeep}},
		{ruleGlobal, constructedReverse + "/broken.go", 7, 31, EdgeKind(source.Call), "Status", "Version", constructedReverse, constructedContracts, []ResourceID{constructedReverse, "pkg", constructedContracts}},
		{warningRule, constructedMiddle + "/broken.go", 5, 6, constructedName, duplicateStore, duplicateStore, constructedMiddle, constructedContracts, []ResourceID{constructedContracts, constructedMiddle}},
		{ruleUnknown, constructedMiddle + "/broken.go", 10, 1, constructedSuppression, "", "Unknown", constructedMiddle, constructedMiddle, []ResourceID{constructedMiddle}},
		{ruleMalformed, constructedMiddle + "/broken.go", 13, 1, constructedSuppression, "", "Malformed", constructedMiddle, constructedMiddle, []ResourceID{constructedMiddle}},
		{ruleUnused, constructedMiddle + "/broken.go", 16, 1, constructedSuppression, "", "Unused", constructedMiddle, constructedMiddle, []ResourceID{constructedMiddle}},
		{ruleForbidden, constructedPlatform + "/platform.go", 7, 1, constructedSuppression, "", constructedRun, constructedPlatform, constructedPlatform, []ResourceID{constructedPlatform}},
	}
}

func checkConstructed(root string, graph Graph, diagnostics []Diagnostic) error {
	symbols := make(map[SymbolID]Symbol)
	for _, s := range graph.Symbols {
		symbols[s.ID] = s
	}
	// Counts also reject spurious warnings, unused valid suppressions and duplicated
	// physical directives from compiler test variants. Imports/references remain real
	// diagnostics in addition to the representative call anchors below.
	counts := map[RuleID]int{ruleSkipped: 4, ruleUpward: 11, ruleBranch: 12, ruleSatisfaction: 1, ruleBinding: 1, ruleGlobal: 4, warningRule: 1, ruleUnknown: 1, ruleMalformed: 1, ruleUnused: 1, ruleForbidden: 1}
	for _, d := range diagnostics {
		counts[d.Rule]--
		severity := Severity(severityError)
		if d.Rule == warningRule {
			severity = severityWarning
		}
		if d.Severity != severity || d.Source == "" || d.Target == "" || d.Reason == "" || d.Fix == "" || !d.Position.IsValid() || d.Position.Column < 1 || len(d.TreePath) == 0 {
			return fmt.Errorf("incomplete constructed diagnostic: %+v", d)
		}
		target, ok := symbols[d.Target]
		if !ok || target.Owner != d.TargetOwner {
			return fmt.Errorf("target ownership lost: %+v", d)
		}
		if d.Dependency == constructedSuppression {
			if !strings.HasPrefix(string(d.Source), "directive:"+d.Position.Filename+":") || d.SourceOwner != d.TargetOwner {
				return fmt.Errorf("directive identity lost: %+v", d)
			}
		} else if s, ok := symbols[d.Source]; !ok || s.Owner != d.SourceOwner {
			return fmt.Errorf("source ownership lost: %+v", d)
		}
		if d.Rule == ruleSatisfaction || d.Rule == ruleBinding {
			if symbols[d.Concrete].Name != "DB" || d.ConcreteOwner != constructedDeep {
				return fmt.Errorf("concrete identity lost: %+v", d)
			}
		}
	}
	for id, remainder := range counts {
		if remainder != 0 {
			return fmt.Errorf("%s diagnostic count differs by %d", id, remainder)
		}
	}
	for _, want := range constructedExpectations() {
		found := false
		for _, d := range diagnostics {
			if d.Rule == want.rule && d.Position.Filename == filepath.Join(root, want.file) && d.Dependency == want.kind && d.SourceOwner == want.sourceOwner && d.TargetOwner == want.targetOwner && symbols[d.Target].Name == want.targetName && (want.sourceName == "" || symbols[d.Source].Name == want.sourceName) {
				// Compiler test variants may repeat the same physical dependency.
				// One correct representation must not mask another's bad anchor.
				if d.Position.Line != want.line || d.Position.Column != want.column || !slices.Equal(d.TreePath, want.path) {
					return fmt.Errorf("incorrect source/scenario evidence: got %+v want %+v", d, want)
				}
				found = true
			}
		}
		if !found {
			return fmt.Errorf("missing source/scenario evidence: %+v", want)
		}
	}
	return nil
}

// Faults operate on genuine production diagnostics, not the scripted scaffold.
// The same oracle used for the candidate must reject each damaged observation.
func constructedFaults(t *testing.T, root string, result Result) {
	t.Helper()
	faults := map[string]func(*Diagnostic){
		"ID": func(d *Diagnostic) { d.Rule = "FTA999" },
		"severity": func(d *Diagnostic) {
			if d.Severity == severityWarning {
				d.Severity = severityError
			} else {
				d.Severity = severityWarning
			}
		},
		"position":      func(d *Diagnostic) { d.Position.Column++ },
		"source-owner":  func(d *Diagnostic) { d.SourceOwner = "fault/source" },
		"target-owner":  func(d *Diagnostic) { d.TargetOwner = "fault/target" },
		"path":          func(d *Diagnostic) { d.TreePath = nil },
		"source-symbol": func(d *Diagnostic) { d.Source = "fault:source" },
		"target-symbol": func(d *Diagnostic) { d.Target = "fault:target" },
	}
	// Damage every required representative, including warning and directive
	// evidence. A second call/reference must not hide a lost source anchor.
	for _, want := range constructedExpectations() {
		t.Run(string(want.rule)+"-"+want.file, func(t *testing.T) {
			anchor := -1
			for i, d := range result.Diagnostics {
				if d.Rule == want.rule && d.Position.Filename == filepath.Join(root, want.file) && d.Position.Line == want.line && d.Position.Column == want.column && d.Dependency == want.kind {
					anchor = i
					break
				}
			}
			if anchor < 0 {
				t.Fatalf("missing real diagnostic to fault: %+v", want)
			}
			for name, fault := range faults {
				t.Run("reject-"+name, func(t *testing.T) {
					damaged := slices.Clone(result.Diagnostics)
					fault(&damaged[anchor])
					if err := checkConstructed(root, result.Graph, damaged); err == nil {
						t.Fatalf("accepted damaged %s", name)
					}
				})
			}
			missing := slices.Delete(slices.Clone(result.Diagnostics), anchor, anchor+1)
			if err := checkConstructed(root, result.Graph, missing); err == nil {
				t.Fatal("accepted omitted real diagnostic")
			}
		})
	}
}
