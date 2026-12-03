package familytree

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	e2eDependencyStory   = "FTA-STORY-05"
	e2eHardSuppression   = "hard-suppression"
	e2eIndependent       = "independent-imports-governed"
	e2eGrandchild        = "grandchild"
	e2eBinding           = "binding"
	e2eContracts         = "contracts"
	e2eMiddle            = "contracts/middle"
	e2eUnrelated         = "unrelated"
	e2eIncidentalValue   = "incidental-value"
	e2eIncidentalPointer = "incidental-pointer"
)

// These tests exercise scaffolding, NOT real source analysis or a public output
// schema. Real-analysis cases remain visible skips until their owners activate
// them against Analyze (and ultimately the released CLI), without fake rules.
type e2eScenario struct {
	Name        string
	Owner       string
	Pending     string
	File        string
	Tags        string
	Diagnostics []Diagnostic
}

type e2eObservation struct {
	Diagnostics []Diagnostic
	HardFailure bool
}

// A deterministic script independent of expectations.json. It never examines
// source or reimplements architectural rules. Only this test file can select it.
type e2eRule struct{ scenario string }

func (r e2eRule) ID() RuleID { return "test-script" }
func (r e2eRule) Check(ctx context.Context, _ Analysis) ([]Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch r.scenario {
	case e2eGrandchild:
		return []Diagnostic{e2eDiagnostic("FTA001", "error", "down/root.go", 6, 19, "down.Run", "down/child/leaf.Open", "down", "down/child/leaf", "call", []ResourceID{"down", "down/child", "down/child/leaf"})}, nil
	case "upward":
		return []Diagnostic{e2eDiagnostic("FTA002", "error", "up/child/child.go", 5, 17, "up/child.Run", "up.Open", "up/child", "up", "call", []ResourceID{"up/child", "up"})}, nil
	case "sibling", e2eUnrelated:
		file, target, targetOwner := "branches/left/left.go", SymbolID("branches/right.Open"), ResourceID("branches/right")
		source, column := SymbolID("branches/left.Run"), 20
		path := []ResourceID{"branches/left", "branches", targetOwner}
		if r.scenario == e2eUnrelated {
			file, target, targetOwner = "branches/left/unrelated.go", "other.Open", "other"
			source, column = "branches/left.Outside", 24
			path = []ResourceID{"branches/left", "branches", ".", targetOwner}
		}
		return []Diagnostic{e2eDiagnostic("FTA003", "error", file, 5, column, source, target, "branches/left", targetOwner, "call", path)}, nil
	case e2eIncidentalValue, e2eIncidentalPointer:
		file := "contracts/middle/value/value.go"
		if r.scenario == e2eIncidentalPointer {
			file = "contracts/middle/pointer/pointer.go"
		}
		owner := ResourceID(filepath.ToSlash(filepath.Dir(file)))
		symbol := SymbolID(filepath.Base(filepath.Dir(file)) + ".DB")
		return []Diagnostic{e2eDiagnostic("FTA004", "error", file, 3, 6, symbol, "contracts.Store", owner, e2eContracts, "satisfaction", []ResourceID{e2eContracts, e2eMiddle, owner})}, nil
	case e2eBinding:
		structural, err := (e2eRule{scenario: e2eIncidentalValue}).Check(ctx, Analysis{})
		if err != nil {
			return nil, err
		}
		return append(structural, e2eDiagnostic("FTA005", "error", "contracts/middle/value/binding.go", 7, 5, "value.binding", "contracts.Store", "contracts/middle/value", e2eContracts, e2eBinding, []ResourceID{e2eContracts, e2eMiddle, "contracts/middle/value"})), nil
	case "duplicate-name":
		return []Diagnostic{e2eDiagnostic("FTA007", "warning", "contracts/middle/middle.go", 3, 6, "middle.Store", "contracts.Store", e2eMiddle, e2eContracts, "name", []ResourceID{e2eContracts, e2eMiddle})}, nil
	case "hard-suppression":
		return (e2eRule{scenario: e2eGrandchild}).Check(ctx, Analysis{})
	case "walpb-sibling":
		return []Diagnostic{e2eDiagnostic("FTA003", "error", "storage/sqlite/sqlite.go", 5, 19, "sqlite.Open", "walpb.Record", "storage/sqlite", "storage/postgres/walpb", "reference", []ResourceID{"storage/sqlite", "storage", "storage/postgres", "storage/postgres/walpb"})}, nil
	case "alternate-tags":
		return []Diagnostic{e2eDiagnostic("FTA001", "error", "tagged/alternate.go", 7, 19, "tagged.Run", "tagged/child/leaf.Open", "tagged", "tagged/child/leaf", "call", []ResourceID{"tagged", "tagged/child", "tagged/child/leaf"})}, nil
	case "immediate-child", "parent-callback-composition", "sibling-incidental-satisfaction", "immediate-parent-interface", "sibling-interface-names", "valid-warning-suppression", "walpb-child", "unused-child", "standard-library", "same-package-files", "default-tags":
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown test script %q", r.scenario)
	}
}

func e2eDiagnostic(rule RuleID, severity Severity, file string, line, column int, source, target SymbolID, sourceOwner, targetOwner ResourceID, dependency EdgeKind, path []ResourceID) Diagnostic {
	return Diagnostic{Rule: rule, Severity: severity, Position: token.Position{Filename: file, Line: line, Column: column}, Source: source, Target: target, SourceOwner: sourceOwner, TargetOwner: targetOwner, Dependency: dependency, TreePath: path, Reason: "scripted relationship violation", Fix: "Follow the existing parent-child path; coordinate branches in their parent."}
}

// Test-private JSON transport checks the whole check -> output -> assertion path.
// The production writers deliberately remain unsupported pending public contracts.
func e2eRun(ctx context.Context, scenario string) ([]byte, error) {
	diagnostics, err := check(ctx, Analysis{}, []Rule{e2eRule{scenario: scenario}})
	if err != nil {
		return nil, err
	}
	observed := e2eObservation{Diagnostics: diagnostics}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == "error" {
			observed.HardFailure = true
		}
	}
	return json.Marshal(observed)
}

func e2eCompare(data []byte, want []Diagnostic) error {
	var got e2eObservation
	if err := json.Unmarshal(data, &got); err != nil {
		return fmt.Errorf("decode observation: %w", err)
	}
	if len(got.Diagnostics) != len(want) {
		return fmt.Errorf("diagnostic count: got %d want %d", len(got.Diagnostics), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(got.Diagnostics[i], want[i]) {
			return fmt.Errorf("diagnostic %d: got %#v want %#v", i, got.Diagnostics[i], want[i])
		}
	}
	hard := false
	for _, diagnostic := range want {
		if diagnostic.Severity == "error" {
			hard = true
		}
	}
	if got.HardFailure != hard {
		return fmt.Errorf("hard failure: got %v want %v", got.HardFailure, hard)
	}
	return nil
}

func e2eScenarios(t *testing.T) []e2eScenario {
	t.Helper()
	data, err := os.ReadFile("testdata/e2e/expectations.json")
	if err != nil {
		t.Fatal(err)
	}
	var scenarios []e2eScenario
	if err := json.Unmarshal(data, &scenarios); err != nil {
		t.Fatal(err)
	}
	if len(scenarios) == 0 {
		t.Fatal("empty scenario catalog")
	}
	names := make(map[string]bool)
	for _, scenario := range scenarios {
		if scenario.Name == "" || scenario.Owner == "" || scenario.File == "" || names[scenario.Name] {
			t.Fatalf("incomplete or duplicate scenario: %#v", scenario)
		}
		names[scenario.Name] = true
	}
	return scenarios
}

func TestE2EScaffold(t *testing.T) {
	for _, scenario := range e2eScenarios(t) {
		t.Run(scenario.Name, func(t *testing.T) {
			work := e2eCopy(t, "testdata/e2e/module")
			if err := e2eFixtureFile(work, scenario.File); err != nil {
				t.Fatal(err)
			}
			e2ePositions(t, work, scenario.Diagnostics)
			if scenario.Owner == e2eDependencyStory || scenario.Owner == suppressionStory || e2eInterfaceOwned(scenario.Name) || e2eDuplicateNameOwned(scenario.Name) {
				t.Skip("activated against real rule analysis")
			}
			if scenario.Pending != "" {
				t.Skip("policy pending " + scenario.Pending + "; owner " + scenario.Owner)
			}
			data, err := e2eRun(t.Context(), scenario.Name)
			if err != nil {
				t.Fatal(err)
			}
			if err := e2eCompare(data, scenario.Diagnostics); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestE2ERealAnalysisPending(t *testing.T) {
	for _, scenario := range e2eScenarios(t) {
		t.Run(scenario.Name, func(t *testing.T) {
			if scenario.Owner == suppressionStory {
				e2eSuppressionScenario(t, scenario)
				return
			}
			if scenario.Owner == e2eDependencyStory {
				e2eDependencyScenario(t, scenario)
				return
			}
			if e2eDuplicateNameOwned(scenario.Name) {
				e2eDuplicateNameScenario(t, scenario)
				return
			}
			if e2eInterfaceOwned(scenario.Name) {
				e2eInterfaceScenario(t, scenario)
				return
			}
			t.Skip("NOT real-analysis coverage; activate with real analyzer in " + scenario.Owner + "; open: " + scenario.Pending)
		})
	}
}

func TestE2EDeliberateFaults(t *testing.T) {
	var want []Diagnostic
	for _, scenario := range e2eScenarios(t) {
		if scenario.Name == e2eGrandchild {
			want = scenario.Diagnostics
		}
	}
	if len(want) != 1 {
		t.Fatal("missing grandchild expectation")
	}
	for _, fault := range []string{"wrong-ID", "omitted", "wrong-position", "false-clean", "wrong-owner", "wrong-repair", "wrong-severity"} {
		t.Run(fault, func(t *testing.T) {
			data, err := e2eRun(t.Context(), e2eGrandchild)
			if err != nil {
				t.Fatal(err)
			}
			var observed e2eObservation
			if decodeErr := json.Unmarshal(data, &observed); decodeErr != nil {
				t.Fatal(decodeErr)
			}
			switch fault {
			case "wrong-ID":
				observed.Diagnostics[0].Rule = "wrong"
			case "omitted":
				observed.Diagnostics = nil
			case "wrong-position":
				observed.Diagnostics[0].Position.Column++
			case "false-clean":
				observed.HardFailure = false
			case "wrong-owner":
				observed.Diagnostics[0].TargetOwner = "wrong"
			case "wrong-repair":
				observed.Diagnostics[0].TreePath = nil
			case "wrong-severity":
				observed.Diagnostics[0].Severity = "warning"
			}
			broken, err := json.Marshal(observed)
			if err != nil {
				t.Fatal(err)
			}
			if err := e2eCompare(broken, want); err == nil {
				t.Fatalf("harness accepted %s", fault)
			}
		})
	}
	// A legal fixture must reject unexpected diagnostics, not merely return zero.
	data, err := e2eRun(t.Context(), e2eGrandchild)
	if err != nil {
		t.Fatal(err)
	}
	if err := e2eCompare(data, nil); err == nil {
		t.Fatal("legal expectation accepted unexpected error")
	}
	if err := e2eCompare([]byte("broken transport"), nil); err == nil {
		t.Fatal("accepted broken output")
	}
}

func TestE2ECancellationAndRecovery(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := e2eRun(ctx, e2eGrandchild); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
	data, err := e2eRun(t.Context(), "immediate-child")
	if err != nil {
		t.Fatal(err)
	}
	if err := e2eCompare(data, nil); err != nil {
		t.Fatal(err)
	}
}

// Copy only regular files from the checked-in fixture tree; never follow links.
// Each caller owns a temporary working directory, automatically cleaned by testing.
func e2eCopy(t *testing.T, source string) string {
	t.Helper()
	destination := t.TempDir()
	if err := e2eCopyTree(destination, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	return destination
}

func e2eCommand(t *testing.T, directory, program string, args ...string) ([]byte, []byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	return e2eExec(ctx, directory, program, args...)
}

func e2eExec(ctx context.Context, directory, program string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = directory
	// No go.work, ambient GOFLAGS, proxy, toolchain downloads, or user Go config.
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local", "GOENV=off", "GOFLAGS=", "GO111MODULE=on")
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), errors.Join(err, ctx.Err())
}

func TestE2EFixtureBuilds(t *testing.T) {
	work := e2eCopy(t, "testdata/e2e/module")
	seen := make(map[string]bool)
	for _, scenario := range e2eScenarios(t) {
		if seen[scenario.Tags] {
			continue
		}
		seen[scenario.Tags] = true
		stdout, stderr, err := e2eCommand(t, work, "go", "test", "-tags="+scenario.Tags, "./...")
		if err != nil {
			t.Fatalf("fixture tags=%q: %v\n%s\n%s", scenario.Tags, err, stdout, stderr)
		}
	}
}

func TestE2EProcessSmoke(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "familytree")
	stdout, stderr, err := e2eCommand(t, root, "go", "build", "-o", binary, "./cmd")
	if err != nil {
		t.Fatalf("build: %v\n%s\n%s", err, stdout, stderr)
	}
	work := e2eCopy(t, "testdata/e2e/module")
	stdout, stderr, err = e2eCommand(t, work, binary)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() == 0 {
		t.Fatalf("skeleton must report non-success, got %v", err)
	}
	if len(stdout) != 0 || !strings.Contains(string(stderr), "not implemented") {
		t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
	}
}
