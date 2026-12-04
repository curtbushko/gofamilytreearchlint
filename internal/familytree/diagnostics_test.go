package familytree

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/token"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const renderJSON = "json"

func TestDiagnosticRendering(t *testing.T) {
	want := Diagnostic{Rule: ruleBinding, Severity: severityError, Position: token.Position{Filename: "app/api.go", Offset: 12, Line: 3, Column: 4}, Source: "caller", Target: "contract", SourceOwner: ownershipAPI, TargetOwner: ownershipApp, Dependency: bindingEdge, Concrete: "implementation", ConcreteOwner: ownershipServer, TreePath: []ResourceID{ownershipAPI, ownershipApp}, Reason: "forbidden interface binding", Fix: "compose in parent"}
	var output bytes.Buffer
	if err := writeDiagnostics(&output, renderJSON, []Diagnostic{want}); err != nil {
		t.Fatal(err)
	}
	var got []Diagnostic
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Diagnostic{want}) {
		t.Fatalf("lost diagnostic evidence: %+v", got)
	}
	const sourceKey = "source"
	const targetKey = "target"
	for _, key := range []string{"rule", "severity", "position", sourceKey, targetKey, "sourceOwner", "targetOwner", "dependency", "concrete", "concreteOwner", "treePath", "reason", "fix"} {
		if !strings.Contains(output.String(), `"`+key+`":`) {
			t.Errorf("missing schema key %q: %s", key, &output)
		}
	}
	output.Reset()
	if err := writeDiagnostics(&output, "text", []Diagnostic{want}); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"app/api.go:3:4", ruleBinding, severityError, string(want.Source), string(want.Target), string(want.SourceOwner), string(want.TargetOwner), string(want.Concrete), string(want.ConcreteOwner), bindingEdge, "app/api -> app", want.Reason, want.Fix} {
		if !strings.Contains(output.String(), part) {
			t.Errorf("missing actionable field %q: %s", part, &output)
		}
	}
}

func TestRenderEmptyAndInvalid(t *testing.T) {
	var output bytes.Buffer
	if err := writeDiagnostics(&output, renderJSON, nil); err != nil || output.String() != "[]\n" {
		t.Fatalf("empty JSON = %q, %v", &output, err)
	}
	output.Reset()
	if err := writeDiagnostics(&output, "text", nil); err != nil || output.Len() != 0 {
		t.Fatalf("empty text = %q, %v", &output, err)
	}
	if err := writeDiagnostics(&output, "yaml", nil); err == nil || output.Len() != 0 {
		t.Fatal("unsupported format accepted or wrote output")
	}
	if err := writeDiagnostics(nil, "text", nil); err == nil {
		t.Fatal("nil diagnostic writer accepted")
	}
	if err := writeGraph(nil, Graph{}); err == nil {
		t.Fatal("nil graph writer accepted")
	}
	if err := writeGraph(&output, Graph{}); err != nil {
		t.Fatal(err)
	}
	var graph Graph
	if err := json.Unmarshal(output.Bytes(), &graph); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"Resources", "Symbols", "Edges", "ResourceEdges", "Limitations"} {
		if !strings.Contains(output.String(), `"`+key+`": []`) {
			t.Errorf("empty graph collection %s: %s", key, &output)
		}
	}
}

func TestRenderTextEscapesSource(t *testing.T) {
	var output bytes.Buffer
	diagnostic := Diagnostic{Rule: ruleMalformed, Severity: severityError, Position: token.Position{Filename: "bad\n\x1b.go", Line: 1}, Reason: "reason\n\x1b[31m", Fix: "fix\r\n"}
	if err := writeDiagnostics(&output, "text", []Diagnostic{diagnostic}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(output.String(), "\n") != 1 || strings.ContainsAny(output.String(), "\x1b\r") {
		t.Fatalf("unsafe text output: %q", &output)
	}
}

func TestGraphExportEvidenceAndNoMutation(t *testing.T) {
	position := token.Position{Filename: "app/main.go", Line: 2, Column: 3, Offset: 10}
	edge := Edge{Kind: bindingEdge, Source: "caller", Target: "contract", Position: position, Resolved: true, Concrete: "implementation", MethodSet: "pointer"}
	want := Graph{
		Resources:     []Resource{{ID: ownershipAPI, Parent: ownershipApp, Dir: "/repo/app/api", Class: GovernedPackage}},
		Symbols:       []Symbol{{ID: edge.Source, Name: "Call", PackageID: "example/app", Owner: ownershipApp, Class: GovernedPackage, Position: position}},
		Edges:         []Edge{edge, {Kind: "call", Source: edge.Source, Position: position}},
		ResourceEdges: []ResourceEdge{{Source: ownershipApp, Target: ownershipAPI, Kind: bindingEdge, Evidence: []Edge{edge}}},
		Limitations:   []source.Limitation{{Position: source.Position{File: "app/main.go", Line: 2, Column: 3}, Reason: "dynamic target unresolved"}},
	}
	before, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var first, second bytes.Buffer
	if err = writeGraph(&first, want); err != nil {
		t.Fatal(err)
	}
	if err = writeGraph(&second, want); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatal("unstable graph output")
	}
	var got Graph
	if err = json.Unmarshal(first.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lost graph evidence: %+v", got)
	}
	after, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("export mutated graph")
	}
}

func TestRenderOrderAndNoMutation(t *testing.T) {
	diagnostics := []Diagnostic{
		{Rule: ruleMalformed, Reason: "later", Position: token.Position{Filename: "b.go", Line: 2}},
		{Rule: ruleSkipped, Reason: "earlier", Position: token.Position{Filename: "a.go", Line: 1}},
		{},
	}
	// Equal empty paths still have distinct JSON representations (null and []).
	diagnostics[2] = diagnostics[1]
	diagnostics[2].TreePath = []ResourceID{}
	original := slices.Clone(diagnostics)
	for _, format := range []string{"text", renderJSON} {
		var first, second bytes.Buffer
		if err := writeDiagnostics(&first, format, diagnostics); err != nil {
			t.Fatal(err)
		}
		reversed := slices.Clone(diagnostics)
		slices.Reverse(reversed)
		if err := writeDiagnostics(&second, format, reversed); err != nil {
			t.Fatal(err)
		}
		if first.String() != second.String() {
			t.Fatal("diagnostic output depends on input order")
		}
	}
	if !reflect.DeepEqual(diagnostics, original) {
		t.Fatal("rendering mutated diagnostics")
	}
}

type shortOutput struct{}

func (shortOutput) Write(p []byte) (int, error) { return len(p) / 2, nil }

func TestRenderWriteFailureAndRecovery(t *testing.T) {
	const graphFormat = "graph"
	for _, format := range []string{"text", renderJSON, graphFormat} {
		t.Run(format, func(t *testing.T) {
			render := func(w io.Writer) error {
				if format == graphFormat {
					return writeGraph(w, Graph{})
				}
				return writeDiagnostics(w, format, []Diagnostic{{Rule: ruleSkipped, Reason: "cannot skip child"}})
			}
			calls := 0
			if err := render(failingWriter{calls: &calls}); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("lost writer error: %v", err)
			}
			if err := render(shortOutput{}); !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("lost short write: %v", err)
			}
			var recovered bytes.Buffer
			if err := render(&recovered); err != nil || recovered.Len() == 0 {
				t.Fatalf("recovery: %v, %q", err, &recovered)
			}
		})
	}
}

func TestRenderRealRuleResults(t *testing.T) {
	root := e2eCopy(t, "testdata/e2e/module")
	analysis := dependencyAnalysis(t, root, nil, false, []string{e2eBinding})
	diagnostics, err := check(t.Context(), analysis, defaultRules())
	if err != nil {
		t.Fatal(err)
	}
	directives, validation := parseDirectives(analysis.Source)
	diagnostics = append(applySuppressions(diagnostics, directives), validation...)
	if err := contextualizeSuppressions(analysis, diagnostics); err != nil {
		t.Fatal(err)
	}
	seen := make(map[RuleID]bool)
	for _, d := range diagnostics {
		seen[d.Rule] = true
		if d.Rule >= ruleSkipped && d.Rule <= ruleGlobal {
			steps := []string{"Follow the current hierarchy", "intermediate operations", "Recheck affected edges", "last resort", "ownership is wrong"}
			previous := -1
			for _, step := range steps {
				index := strings.Index(d.Fix, step)
				if index <= previous {
					t.Errorf("%s fix omits or misorders %q: %s", d.Rule, step, d.Fix)
				}
				previous = index
			}
		}
	}
	for _, id := range []RuleID{ruleSkipped, ruleUpward, ruleBranch, ruleSatisfaction, ruleBinding, ruleGlobal, warningRule, ruleUnknown, ruleMalformed, ruleUnused, ruleForbidden} {
		if !seen[id] {
			t.Fatalf("real corpus did not exercise %s", id)
		}
	}
	var output bytes.Buffer
	if err := writeDiagnostics(&output, renderJSON, diagnostics); err != nil {
		t.Fatal(err)
	}
	var decoded []Diagnostic
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	for _, want := range diagnostics {
		if !slices.ContainsFunc(decoded, func(got Diagnostic) bool { return reflect.DeepEqual(got, want) }) {
			t.Fatalf("lost real diagnostic: %+v", want)
		}
	}
	if len(decoded) != len(diagnostics) {
		t.Fatal("diagnostic count changed")
	}
	assertGraphExport(t, analysis.Graph)
}

func assertGraphExport(t *testing.T, original Graph) {
	t.Helper()
	var output bytes.Buffer
	if err := writeGraph(&output, original); err != nil {
		t.Fatal(err)
	}
	var graph Graph
	if err := json.Unmarshal(output.Bytes(), &graph); err != nil {
		t.Fatal(err)
	}
	// Nil and empty top-level arrays have the same meaning; no facts may change.
	if !slices.Equal(graph.Resources, original.Resources) || !slices.Equal(graph.Symbols, original.Symbols) || !slices.Equal(graph.Edges, original.Edges) || !reflect.DeepEqual(graph.ResourceEdges, original.ResourceEdges) || !slices.Equal(graph.Limitations, original.Limitations) {
		t.Fatal("graph export lost or reordered source facts")
	}
}
