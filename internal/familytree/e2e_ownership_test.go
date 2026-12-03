package familytree

import "testing"

// Ownership follows the Story acceptance contracts, not the prerequisite that
// supplies facts/classification: S03-AC1/2 (source facts), S04-AC1 (file owners),
// S05-AC2/4 (dependency rules), S06-AC1–4 (interfaces), S07-AC1–3
// (suppressions). CLI/output belongs to Story 08 and final conformance to 09;
// neither is delivered by this still-scripted catalog.
func TestE2EScenarioOwnership(t *testing.T) {
	byStory := map[string][]string{
		"FTA-STORY-03": {"default-tags"},
		"FTA-STORY-04": {"same-package-files"},
		"FTA-STORY-05": {
			"immediate-child", "grandchild", "upward", "sibling", e2eUnrelated,
			"parent-callback-composition", "shared-protobuf", "independent-imports-governed",
			"walpb-child", "walpb-sibling", "unused-child", "standard-library", "alternate-tags",
		},
		"FTA-STORY-06": {
			"sibling-incidental-satisfaction", "immediate-parent-interface", e2eIncidentalValue,
			e2eIncidentalPointer, "binding", "duplicate-name", "sibling-interface-names",
		},
		"FTA-STORY-07": {
			"valid-warning-suppression", "unknown-suppression", "malformed-suppression",
			"unused-suppression", "hard-suppression",
		},
	}
	owners := make(map[string]string)
	for story, names := range byStory {
		for _, name := range names {
			if owners[name] != "" {
				t.Fatalf("duplicate ownership assertion for %s", name)
			}
			owners[name] = story
		}
	}
	for _, scenario := range e2eScenarios(t) {
		want, ok := owners[scenario.Name]
		if !ok || scenario.Owner != want {
			t.Errorf("%s: owner = %q, want enforcing Story %q", scenario.Name, scenario.Owner, want)
		}
		delete(owners, scenario.Name)
	}
	for name := range owners {
		t.Errorf("missing scenario %s", name)
	}
}
