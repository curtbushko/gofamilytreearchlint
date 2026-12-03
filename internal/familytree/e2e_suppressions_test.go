package familytree

import (
	"path/filepath"
	"reflect"
	"testing"
)

const (
	suppressionStory = "FTA-STORY-07"
	e2eValidIgnore   = "valid-warning-suppression"
)

func e2eSuppressionScenario(t *testing.T, scenario e2eScenario) {
	t.Helper()
	root := e2eCopy(t, "testdata/e2e/module")
	analysis := dependencyAnalysis(t, root, nil, false, []string{e2eBinding})
	original, err := check(t.Context(), analysis, defaultRules())
	if err != nil {
		t.Fatal(err)
	}
	directives, validation := parseDirectives(analysis.Source)
	filtered := append(applySuppressions(original, directives), validation...)
	// Independently preserve each underlying hard diagnostic, including its evidence.
	var before, after []Diagnostic
	hardIDs := make(map[RuleID]bool)
	for _, d := range original {
		if d.Severity == severityError {
			before = append(before, d)
			hardIDs[d.Rule] = true
		}
	}
	for _, id := range []RuleID{ruleSkipped, ruleUpward, ruleBranch, ruleSatisfaction, ruleBinding, ruleGlobal} {
		if !hardIDs[id] {
			t.Fatalf("corpus lacks real hard diagnostic %s", id)
		}
	}
	for _, d := range filtered {
		if d.Rule >= "FTA001" && d.Rule <= "FTA006" {
			after = append(after, d)
		}
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("hard diagnostics changed: %+v; want %+v", after, before)
	}
	line, rule := 0, RuleID("")
	switch scenario.Name {
	case e2eValidIgnore:
		line = 4
	case "unknown-suppression":
		line, rule = 6, ruleUnknown
	case "malformed-suppression":
		line, rule = 9, ruleMalformed
	case "unused-suppression":
		line, rule = 12, ruleUnused
	case e2eHardSuppression:
		line, rule = 5, ruleForbidden
	default:
		t.Fatalf("unrecognized scenario %s", scenario.Name)
	}
	var got []Diagnostic
	for _, d := range filtered {
		relative, err := filepath.Rel(root, d.Position.Filename)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.ToSlash(relative) == scenario.File && d.Position.Line == line {
			got = append(got, d)
		}
	}
	if rule == "" {
		if len(got) != 0 {
			t.Fatalf("warning was not suppressed: %+v", got)
		}
	} else if len(got) != 1 || got[0].Rule != rule || got[0].Severity != severityError || got[0].Position.Column != 1 || got[0].Reason == "" || got[0].Fix == "" {
		t.Fatalf("bad directive diagnostic: %+v; want %s at line %d", got, rule, line)
	}
	if scenario.Name == e2eHardSuppression {
		found := false
		for _, d := range after {
			if d.Rule == ruleSkipped && d.Position.Line == 6 && d.SourceOwner == ResourceID(filepath.Dir(scenario.File)) {
				found = true
			}
		}
		if !found {
			t.Fatal("lost underlying FTA001 hard violation")
		}
	}
}
