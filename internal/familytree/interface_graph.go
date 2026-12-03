package familytree

import (
	"context"
	"fmt"
	"go/types"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// namedDefinition follows Go aliases and pointer/instantiation identity back to
// the declaring named type. An alias is not a new architectural owner.
func namedDefinition(typ types.Type) *types.TypeName {
	if typ == nil {
		return nil
	}
	typ = types.Unalias(typ)
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(pointer.Elem())
	}
	if named, ok := typ.(*types.Named); ok {
		return named.Origin().Obj()
	}
	return nil
}

func typeDefinitions(snapshot source.Snapshot) map[*types.TypeName]source.Definition {
	definitions := make(map[*types.TypeName]source.Definition)
	for _, definition := range snapshot.Definitions {
		if obj, ok := definition.Object.(*types.TypeName); ok && !obj.IsAlias() {
			definitions[obj] = definition
		}
	}
	return definitions
}

// interfaceEdges enriches observed bindings with concrete identity and adds
// structural relationships independently of uses. Neither is a source dependency.
func interfaceEdges(ctx context.Context, snapshot source.Snapshot, symbols map[SymbolID]Symbol, edges []Edge) ([]Edge, []source.Limitation, error) {
	definitions := typeDefinitions(snapshot)
	for i, fact := range snapshot.Facts {
		if err := ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("interface graph: %w", err)
		}
		if fact.Kind != source.Binding {
			continue
		}
		if definition, ok := definitions[namedDefinition(fact.FromType)]; ok {
			edges[i].Concrete = SymbolID(definition.ID)
		}
		if definition, ok := definitions[namedDefinition(fact.ToType)]; ok {
			edges[i].Target = SymbolID(definition.ID)
			edges[i].Resolved = true
		}
	}
	concrete, interfaces, limitations := structuralTypes(snapshot, symbols)
	for _, from := range concrete {
		for _, to := range interfaces {
			if err := ctx.Err(); err != nil {
				return nil, nil, fmt.Errorf("interface graph: %w", err)
			}
			for _, methodSet := range []string{"value", "pointer"} {
				typ := from.Object.Type()
				if methodSet == "pointer" {
					typ = types.NewPointer(typ)
				}
				if types.Implements(typ, to.typ) {
					edges = append(edges, Edge{Kind: satisfactionEdge, Source: SymbolID(from.ID), Target: SymbolID(to.definition.ID), Concrete: SymbolID(from.ID), Position: graphPosition(from.Position), Resolved: true, MethodSet: methodSet})
				}
			}
		}
	}
	return edges, limitations, nil
}

type namedInterface struct {
	definition source.Definition
	typ        *types.Interface
}

func structuralTypes(snapshot source.Snapshot, symbols map[SymbolID]Symbol) ([]source.Definition, []namedInterface, []source.Limitation) {
	var concrete []source.Definition
	var interfaces []namedInterface
	var limitations []source.Limitation
	// Iterate sorted definitions, never a map, for stable limitations and edges.
	// Aliases do not duplicate satisfaction; constraints are not runtime interfaces.
	for _, definition := range snapshot.Definitions {
		obj, ok := definition.Object.(*types.TypeName)
		if !ok || obj.IsAlias() || symbols[SymbolID(definition.ID)].Class == ExternalPackage {
			continue
		}
		named, ok := obj.Type().(*types.Named)
		if !ok {
			continue
		}
		iface, isInterface := named.Underlying().(*types.Interface)
		if isInterface && !iface.IsMethodSet() {
			continue
		}
		if named.TypeParams().Len() != 0 {
			limitations = append(limitations, source.Limitation{Position: definition.Position, Reason: "structural satisfaction of uninstantiated generic types is not enumerated; explicit instantiated bindings are checked"})
			continue
		}
		if isInterface {
			interfaces = append(interfaces, namedInterface{definition: definition, typ: iface})
		} else {
			concrete = append(concrete, definition)
		}
	}
	return concrete, interfaces, limitations
}
