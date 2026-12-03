package familytree

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

const (
	interfaceMiddleFile = "app/middle/middle.go"
	interfaceDeep       = "app/middle/deep"
	interfaceConsumer   = "compose/consumer"
	interfaceProducer   = "compose/producer"
	interfaceComposer   = "compose"
)

func TestInterfaceStructuralAndBindings(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile: "module example.com/interfaces\n\ngo 1.25\n",
		"app/app.go": `package app
type Store interface { Save() }
type Alias = Store
type Box struct { S Store }
func Take(Store) {}
`,
		interfaceMiddleFile: "package middle\ntype Local interface { Save() }\n",
		"app/middle/leaf/leaf.go": `package leaf
import "example.com/interfaces/app"
type Value struct{}
func (Value) Save() {}
type Pointer struct{}
func (*Pointer) Save() {}
type Alias = Value
var Bound app.Alias = Value{}
func Bind() app.Store {
 var s app.Store
 s = &Pointer{}
 app.Take(Value{})
 _ = app.Store(Value{})
 _ = app.Box{S: Value{}}
 _ = s
 return Value{}
}
type WrongSignature struct{}
func (WrongSignature) Save(int) {}
`,
		"app/middle/incidental/incidental.go": `package incidental
type DB struct{}
func (*DB) Save() {}
`,
	})
	analysis := dependencyAnalysis(t, root, nil, false, nil)
	structural, err := (SatisfactionRule{}).Check(t.Context(), analysis)
	if err != nil {
		t.Fatal(err)
	}
	if len(structural) != 3 {
		t.Fatalf("structural: got %d want 3: %+v", len(structural), structural)
	}
	symbols := make(map[SymbolID]Symbol)
	for _, s := range analysis.Graph.Symbols {
		symbols[s.ID] = s
	}
	names := make(map[string]int)
	for _, d := range structural {
		names[symbols[d.Source].Name]++
		if d.Rule != ruleSatisfaction || d.Severity != severityError || d.TargetOwner != ownershipApp || d.Dependency != satisfactionEdge || d.Position.Column != 6 || d.Reason == "" || d.Fix == "" {
			t.Fatalf("bad structural evidence: %+v", d)
		}
	}
	if names["Value"] != 1 || names["Pointer"] != 1 || names["DB"] != 1 {
		t.Fatalf("wrong concrete identities: %v", names)
	}
	sets := make(map[string]map[string]bool)
	for _, edge := range analysis.Graph.Edges {
		if edge.Kind != satisfactionEdge || symbols[edge.Target].Owner != ownershipApp {
			continue
		}
		name := symbols[edge.Source].Name
		if sets[name] == nil {
			sets[name] = make(map[string]bool)
		}
		sets[name][edge.MethodSet] = true
	}
	if len(sets["Value"]) != 2 || !sets["Pointer"]["pointer"] || sets["Pointer"]["value"] || !sets["DB"]["pointer"] || sets["DB"]["value"] {
		t.Fatalf("wrong method sets: %v", sets)
	}
	bindings, err := (BindingRule{}).Check(t.Context(), analysis)
	if err != nil {
		t.Fatal(err)
	}
	if len(bindings) != 6 {
		t.Fatalf("bindings: got %d want 6: %+v", len(bindings), bindings)
	}
	sites := make(map[int]int)
	for _, d := range bindings {
		sites[d.Position.Line] = d.Position.Column
		caller, concrete := "Bind", "Value"
		if d.Position.Line == 8 {
			caller = "Bound"
		}
		if d.Position.Line == 11 {
			concrete = "Pointer"
		}
		if symbols[d.Source].Name != caller || symbols[d.Concrete].Name != concrete || d.ConcreteOwner != "app/middle/leaf" {
			t.Fatalf("wrong caller/concrete identity: %+v", d)
		}
		if d.Rule != ruleBinding || d.Severity != severityError || d.SourceOwner != "app/middle/leaf" || d.TargetOwner != ownershipApp || symbols[d.Target].Name != "Store" || filepath.Base(d.Position.Filename) != "leaf.go" {
			t.Fatalf("bad binding evidence: %+v", d)
		}
	}
	// Every binding form has its own physical expression anchor.
	for line, column := range map[int]int{8: 23, 11: 6, 12: 11, 13: 16, 14: 17, 16: 9} {
		if sites[line] != column {
			t.Errorf("binding line %d: column %d want %d", line, sites[line], column)
		}
	}
	for _, rule := range []Rule{SatisfactionRule{}, BindingRule{}} {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := rule.Check(ctx, analysis); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation: %v", err)
		}
		if _, err := rule.Check(t.Context(), Analysis{}); err == nil {
			t.Fatal("accepted absent analysis")
		}
	}
}

func TestInterfaceCompositionRemainsLegal(t *testing.T) {
	root := e2eCopy(t, "testdata/e2e/module")
	analysis := dependencyAnalysis(t, root, nil, false, nil)
	symbols := make(map[SymbolID]Symbol)
	for _, symbol := range analysis.Graph.Symbols {
		symbols[symbol.ID] = symbol
	}
	satisfaction, binding := false, false
	for _, edge := range analysis.Graph.Edges {
		if symbols[edge.Target].Owner != interfaceConsumer {
			continue
		}
		if edge.Kind == satisfactionEdge && symbols[edge.Source].Owner == interfaceProducer {
			satisfaction = true
		}
		if edge.Kind == bindingEdge && symbols[edge.Source].Owner == interfaceComposer && symbols[edge.Concrete].Owner == interfaceProducer && edge.Position.Line == 11 && edge.Position.Column == 16 {
			binding = true
		}
	}
	if !satisfaction || !binding {
		t.Fatalf("missing independent relationship/caller evidence: satisfaction=%v binding=%v", satisfaction, binding)
	}
	graph, err := buildGraphContext(t.Context(), analysis.Source, analysis.Tree)
	if err != nil || !reflect.DeepEqual(graph, analysis.Graph) {
		t.Fatalf("nondeterministic graph: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, cancelErr := buildGraphContext(ctx, analysis.Source, analysis.Tree); !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("graph cancellation lost: %v", cancelErr)
	}
	rules := append(dependencyRules(), SatisfactionRule{}, BindingRule{})
	diagnostics, err := check(t.Context(), analysis, rules)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range diagnostics {
		if d.SourceOwner == interfaceComposer || d.SourceOwner == interfaceProducer || d.SourceOwner == interfaceConsumer || d.SourceOwner == "contracts/direct" {
			t.Fatalf("legal composition rejected: %+v", d)
		}
	}
}
