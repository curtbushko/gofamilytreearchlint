package familytree

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// Severity describes the frozen rule registry's error and warning levels.
type Severity string

// Diagnostic retains actionable source evidence. JSON uses lower-camel field
// names and preserves token.Position's Filename, Offset, Line and Column fields.
// Suppression validation uses a physical directive identity as Source, the next
// named graph declaration as Target (or the directive itself if none), and a
// self-owner path. Dependency "suppression" is an association, not a runtime edge.
// Concrete fields apply only to interface diagnostics. No field is omitted.
type Diagnostic struct {
	Rule        RuleID         `json:"rule"`
	Severity    Severity       `json:"severity"`
	Position    token.Position `json:"position"`
	Source      SymbolID       `json:"source"`
	Target      SymbolID       `json:"target"`
	SourceOwner ResourceID     `json:"sourceOwner"`
	TargetOwner ResourceID     `json:"targetOwner"`
	Dependency  EdgeKind       `json:"dependency"`
	// Concrete is distinct from Source, which is the caller for explicit bindings.
	Concrete      SymbolID     `json:"concrete"`
	ConcreteOwner ResourceID   `json:"concreteOwner"`
	TreePath      []ResourceID `json:"treePath"`
	Reason        string       `json:"reason"`
	Fix           string       `json:"fix"`
}

// writeDiagnostics renders text or a JSON array, without filtering any rules or
// rewriting source. Output is ordered by physical position, then rule and evidence.
// The caller owns the stream; a failure may leave partial output and is returned.
func writeDiagnostics(w io.Writer, format string, diagnostics []Diagnostic) error {
	if w == nil {
		return errors.New("write diagnostics: nil writer")
	}
	if format != textFormat && format != jsonFormat {
		return fmt.Errorf("write diagnostics: unsupported format %q (want text or json)", format)
	}
	ordered := append([]Diagnostic{}, diagnostics...)
	slices.SortFunc(ordered, compareDiagnostics)
	var output bytes.Buffer
	if format == jsonFormat {
		if err := json.NewEncoder(&output).Encode(ordered); err != nil {
			return fmt.Errorf("encode diagnostics: %w", err)
		}
	} else {
		for _, d := range ordered {
			path := make([]string, len(d.TreePath))
			for i, owner := range d.TreePath {
				path[i] = string(owner)
			}
			// Quote source-derived strings so one diagnostic remains one physical line,
			// even when an explanation or a filename contains terminal control characters.
			location := strconv.Quote(d.Position.String())
			fmt.Fprintf(&output, "%s: %s %s: %q; %s %q [%q] -> %q [%q]; concrete %q [%q]; path %q; fix: %q\n",
				location[1:len(location)-1], d.Severity, d.Rule, d.Reason, d.Dependency, d.Source, d.SourceOwner, d.Target, d.TargetOwner,
				d.Concrete, d.ConcreteOwner, strings.Join(path, " -> "), d.Fix)
		}
	}
	return publishOutput(w, output.Bytes(), "diagnostics")
}

func compareDiagnostics(a, b Diagnostic) int {
	order := cmp.Or(
		cmp.Compare(a.Position.Filename, b.Position.Filename), cmp.Compare(a.Position.Line, b.Position.Line),
		cmp.Compare(a.Position.Column, b.Position.Column), cmp.Compare(a.Position.Offset, b.Position.Offset),
		cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Severity, b.Severity), cmp.Compare(a.Source, b.Source),
		cmp.Compare(a.Target, b.Target), cmp.Compare(a.SourceOwner, b.SourceOwner), cmp.Compare(a.TargetOwner, b.TargetOwner),
		cmp.Compare(a.Dependency, b.Dependency), cmp.Compare(a.Concrete, b.Concrete), cmp.Compare(a.ConcreteOwner, b.ConcreteOwner),
		slices.Compare(a.TreePath, b.TreePath), cmp.Compare(a.Reason, b.Reason), cmp.Compare(a.Fix, b.Fix))
	if order != 0 {
		return order
	}
	// JSON distinguishes null from []; do not let equal empty paths make the
	// resulting array depend on the input traversal order.
	if a.TreePath == nil && b.TreePath != nil {
		return -1
	}
	if a.TreePath != nil && b.TreePath == nil {
		return 1
	}
	return 0
}

// writeGraph exports Graph's named fields as JSON, including all source evidence,
// unresolved edges and limitations. Array order is the deterministic order supplied
// by graph construction; no edge is filtered or inferred by the exporter. Empty
// top-level collections are arrays, not null. The caller owns and closes w.
func writeGraph(w io.Writer, graph Graph) error {
	if w == nil {
		return errors.New("write graph: nil writer")
	}
	// Only the local slice headers change. Neither the graph nor nested evidence is
	// modified, and the exporter retains no source-tooling handles or stream state.
	if graph.Resources == nil {
		graph.Resources = []Resource{}
	}
	if graph.Symbols == nil {
		graph.Symbols = []Symbol{}
	}
	if graph.Edges == nil {
		graph.Edges = []Edge{}
	}
	if graph.ResourceEdges == nil {
		graph.ResourceEdges = []ResourceEdge{}
	}
	if graph.Limitations == nil {
		graph.Limitations = []source.Limitation{}
	}
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(graph); err != nil {
		return fmt.Errorf("encode graph: %w", err)
	}
	return publishOutput(w, output.Bytes(), "graph")
}

func publishOutput(w io.Writer, output []byte, kind string) error {
	if len(output) == 0 {
		return nil
	}
	written, err := w.Write(output)
	if err != nil {
		return fmt.Errorf("write %s: %w", kind, err)
	}
	if written != len(output) {
		return fmt.Errorf("write %s: %w", kind, io.ErrShortWrite)
	}
	return nil
}
