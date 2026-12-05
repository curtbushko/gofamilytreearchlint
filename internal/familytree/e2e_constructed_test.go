package familytree

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// A constructed repository, not an external pilot. Both selections must compile;
// neither compiler failures nor an arbitrary nonzero status prove conformance.
func TestE2EConstructedApplication(t *testing.T) {
	root := e2eCopy(t, "testdata/constructed")
	binary := filepath.Join(t.TempDir(), "familytree")
	repository, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if out, report, err := e2eCommand(t, repository, "go", "build", "-o", binary, "./cmd"); err != nil {
		t.Fatalf("build analyzer: %v %s %s", err, out, report)
	}
	for _, tags := range []string{"", "corrected"} {
		t.Run("selection-"+tags, func(t *testing.T) {
			args := []string{"test", "./..."}
			if tags != "" {
				args = []string{"test", "-tags=" + tags, "./..."}
			}
			if out, report, err := e2eCommand(t, root, "go", args...); err != nil {
				t.Fatalf("fixture must compile: %v %s %s", err, out, report)
			}
			runArgs := []string{"run"}
			wantApplication := "v1 ready"
			if tags != "" {
				runArgs = append(runArgs, "-tags="+tags)
				wantApplication = "record dispatch:ready"
			}
			runArgs = append(runArgs, "./cmd/dispatch")
			appOut, appReport, err := e2eCommand(t, root, "go", runArgs...)
			if err != nil || len(appReport) != 0 || strings.TrimSpace(string(appOut)) != wantApplication {
				t.Fatalf("application: %v %s %s", err, appOut, appReport)
			}
			result, err := Analyze(t.Context(), Options{Root: root, Build: source.Config{Tests: true, BuildTags: []string{tags}, Env: []string{fixtureGoWorkOff}}})
			if err != nil {
				t.Fatal(err)
			}
			constructedRoots(t, result.Graph)
			if tags == "" {
				if checkErr := checkConstructed(root, result.Graph, result.Diagnostics); checkErr != nil {
					t.Fatal(checkErr)
				}
				constructedFaults(t, root, result)
			} else if len(result.Diagnostics) != 0 {
				t.Fatalf("corrected hierarchy rejected: %+v", result.Diagnostics)
			}
			cli := []string{"lint", "--format=" + jsonFormat}
			if tags != "" {
				cli = append(cli, "--tags="+tags)
			}
			out, report, runErr := e2eCommand(t, root, binary, cli...)
			if len(report) != 0 {
				t.Fatalf("operational error: %s", report)
			}
			if tags == "" {
				var exit *exec.ExitError
				if !errors.As(runErr, &exit) || exit.ExitCode() != 1 {
					t.Fatalf("want diagnostic exit 1: %v %s", runErr, out)
				}
			} else if runErr != nil {
				t.Fatalf("corrected exit: %v %s", runErr, out)
			}
			var got []Diagnostic
			if decodeErr := json.Unmarshal(out, &got); decodeErr != nil {
				t.Fatal(decodeErr)
			}
			want := append([]Diagnostic{}, result.Diagnostics...)
			// JSON and in-process output must agree on every actionable field.
			slices.SortFunc(want, compareDiagnostics)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("CLI differs from analyzer: got %+v want %+v", got, want)
			}
			graphArgs := []string{"graph"}
			if tags != "" {
				graphArgs = append(graphArgs, "--tags="+tags)
			}
			graphOut, graphReport, err := e2eCommand(t, root, binary, graphArgs...)
			if err != nil || len(graphReport) != 0 {
				t.Fatalf("graph export: %v %s", err, graphReport)
			}
			var exported Graph
			if decodeErr := json.Unmarshal(graphOut, &exported); decodeErr != nil {
				t.Fatal(decodeErr)
			}
			// JSON normalizes nil/empty slices. Compare its canonical representation.
			wantGraph, err := json.Marshal(result.Graph)
			if err != nil {
				t.Fatal(err)
			}
			gotGraph, err := json.Marshal(exported)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotGraph) != string(wantGraph) {
				t.Fatal("graph export differs from analyzer")
			}
		})
	}
}
