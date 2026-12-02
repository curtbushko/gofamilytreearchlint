package familytree

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

const (
	dependencyCode RuleID = "FTA001"
	fakeCode       RuleID = "test"
	warningCode    RuleID = "FTA007"
)

func TestUnsupportedOperations(t *testing.T) {
	tests := []struct {
		name string
		run  func() error
	}{
		{"analyze", func() error {
			result, err := Analyze(context.Background(), Options{})
			if !reflect.DeepEqual(result, Result{}) {
				t.Errorf("partial result: %#v", result)
			}
			return err
		}},
		{"load", func() error {
			snapshot, err := load(context.Background(), Options{})
			if !reflect.DeepEqual(snapshot, source.Snapshot{}) {
				t.Errorf("partial snapshot: %#v", snapshot)
			}
			return err
		}},
		{"resources", func() error {
			tree, err := buildResources(source.Snapshot{}, Options{})
			if !reflect.DeepEqual(tree, ResourceTree{}) {
				t.Errorf("partial tree: %#v", tree)
			}
			return err
		}},
		{"graph", func() error {
			graph, err := buildGraph(source.Snapshot{}, ResourceTree{})
			if !reflect.DeepEqual(graph, Graph{}) {
				t.Errorf("partial graph: %#v", graph)
			}
			return err
		}},
		{"relation", func() error {
			rel, path, err := relation(ResourceTree{}, "a", "b")
			if rel != "" || len(path) != 0 {
				t.Errorf("fabricated relationship: %q %v", rel, path)
			}
			return err
		}},
		{"diagnostics", func() error { return writeDiagnostics(io.Discard, "json", nil) }},
		{"graph output", func() error { return writeGraph(io.Discard, Graph{}) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); !errors.Is(err, ErrNotImplemented) {
				t.Fatalf("error = %v, want ErrNotImplemented", err)
			}
		})
	}
}

func TestDefaultRules(t *testing.T) {
	rules := defaultRules()
	want := []RuleID{dependencyCode, "FTA002", "FTA003", "FTA004", "FTA005", "FTA006", warningCode}
	if len(rules) != len(want) {
		t.Fatalf("rules = %d, want %d", len(rules), len(want))
	}
	for i, rule := range rules {
		if rule.ID() != want[i] {
			t.Errorf("rule %d = %q, want %q", i, rule.ID(), want[i])
		}
		diags, err := rule.Check(context.Background(), Analysis{})
		if !errors.Is(err, ErrNotImplemented) || len(diags) != 0 {
			t.Errorf("%s = %v, %v; want no diagnostics and unsupported", rule.ID(), diags, err)
		}
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Analyze(ctx, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Analyze error = %v", err)
	}
	if _, err := load(ctx, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("load error = %v", err)
	}
	for _, rule := range defaultRules() {
		if _, err := rule.Check(ctx, Analysis{}); !errors.Is(err, context.Canceled) {
			t.Errorf("%s error = %v", rule.ID(), err)
		}
	}
	if _, err := check(ctx, Analysis{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("check error = %v", err)
	}
}

func TestRunUnavailable(t *testing.T) {
	for _, args := range [][]string{nil, {"lint", "--root", "."}, {"graph"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), args, &stdout, &stderr); code == 0 {
			t.Fatal("unsupported runner returned success")
		}
		if stdout.Len() != 0 || !strings.Contains(stderr.String(), "not implemented") {
			t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
	}
}

func TestOutputStubsDoNotWrite(t *testing.T) {
	var buf bytes.Buffer
	if err := writeDiagnostics(&buf, "text", []Diagnostic{{Reason: "do not encode"}}); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	if err := writeGraph(&buf, Graph{Symbols: []Symbol{{Name: "do not encode"}}}); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Fatalf("stub published output: %q", buf.String())
	}
}

func TestSuppressionStubs(t *testing.T) {
	directives, diagnostics := parseDirectives(source.Snapshot{})
	if directives != nil || diagnostics != nil {
		t.Fatal("parser stub fabricated results")
	}
	diags := []Diagnostic{{Rule: dependencyCode}, {Rule: warningCode}}
	got := applySuppressions(diags, []Directive{{Rule: dependencyCode}, {Rule: warningCode}})
	if !reflect.DeepEqual(got, diags) {
		t.Fatal("stub suppressed diagnostics")
	}
}

// Rule fakes stay in tests; there is no production bypass or plugin path.
type testRule struct {
	code        RuleID
	diagnostics []Diagnostic
	err         error
	called      *bool
	cancel      context.CancelFunc
	seen        *Analysis
}

func (r testRule) ID() RuleID { return r.code }
func (r testRule) Check(_ context.Context, analysis Analysis) ([]Diagnostic, error) {
	*r.called = true
	if r.cancel != nil {
		r.cancel()
	}
	if r.seen != nil {
		*r.seen = analysis
	}
	return r.diagnostics, r.err
}

func TestCheck(t *testing.T) {
	called := false
	want := []Diagnostic{{Rule: fakeCode, Reason: "preserved"}}
	got, err := check(context.Background(), Analysis{}, []Rule{testRule{code: fakeCode, diagnostics: want, called: &called}})
	if err != nil || !called || !reflect.DeepEqual(got, want) {
		t.Fatalf("check = %v, %v; called=%v", got, err, called)
	}
	failure := errors.New("rule failure")
	called = false
	got, err = check(context.Background(), Analysis{}, []Rule{testRule{code: fakeCode, diagnostics: want, err: failure, called: &called}})
	if !errors.Is(err, failure) || !called || len(got) != 0 {
		t.Fatalf("check failure = %v, %v; called=%v", got, err, called)
	}
	if _, err := check(context.Background(), Analysis{}, defaultRules()); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("real rules returned %v", err)
	}
}

func TestCheckSequenceAndInput(t *testing.T) {
	first, second := false, false
	analysis := Analysis{Tree: ResourceTree{Root: "root"}}
	var seen Analysis
	rules := []Rule{
		testRule{code: fakeCode, diagnostics: []Diagnostic{{Reason: "first"}}, called: &first, seen: &seen},
		testRule{code: fakeCode, diagnostics: []Diagnostic{{Reason: "second"}}, called: &second},
	}
	got, err := check(context.Background(), analysis, rules)
	if err != nil || !first || !second || !reflect.DeepEqual(seen, analysis) {
		t.Fatalf("check = %v; calls=%v,%v; input=%#v", err, first, second, seen)
	}
	if len(got) != 2 || got[0].Reason != "first" || got[1].Reason != "second" {
		t.Fatalf("order lost: %v", got)
	}
	failure := errors.New("stop here")
	rules[0] = testRule{code: fakeCode, err: failure, called: &first}
	second = false
	if got, err = check(context.Background(), analysis, rules); !errors.Is(err, failure) || second || len(got) != 0 {
		t.Fatalf("did not stop on failure: %v %v %v", got, err, second)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rules[0] = testRule{code: fakeCode, cancel: cancel, called: &first}
	if got, err = check(ctx, analysis, rules); !errors.Is(err, context.Canceled) || second || len(got) != 0 {
		t.Fatalf("did not stop on cancellation: %v %v %v", got, err, second)
	}
}

func TestSourceErrorRemainsInspectable(t *testing.T) {
	_, err := Analyze(context.Background(), Options{})
	if !errors.Is(err, ErrNotImplemented) || !errors.Is(err, source.ErrNotImplemented) {
		t.Fatalf("lost source error: %v", err)
	}
}

type failingWriter struct{ calls *int }

func (w failingWriter) Write([]byte) (int, error) { *w.calls++; return 0, io.ErrClosedPipe }

func TestRunFailureAndCancellation(t *testing.T) {
	calls := 0
	if code := Run(context.Background(), nil, io.Discard, failingWriter{calls: &calls}); code == 0 || calls != 1 {
		t.Fatalf("write failure returned %d; writes=%d", code, calls)
	}
	if code := Run(context.Background(), nil, nil, nil); code == 0 {
		t.Fatal("nil streams returned success")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	if code := Run(ctx, nil, io.Discard, &stderr); code == 0 || !strings.Contains(stderr.String(), context.Canceled.Error()) {
		t.Fatalf("canceled Run = %d, %q", code, stderr.String())
	}
	// No retained cancellation or process-global state poisons a subsequent call.
	stderr.Reset()
	if code := Run(context.Background(), nil, io.Discard, &stderr); code == 0 || !strings.Contains(stderr.String(), "not implemented") {
		t.Fatalf("subsequent Run = %d, %q", code, stderr.String())
	}
}
