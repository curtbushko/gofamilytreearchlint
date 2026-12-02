package source

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// ErrUntypedPackage identifies input without the loader's typed syntax contract.
var ErrUntypedPackage = errors.New("source: package lacks typed syntax")

// Extract replaces derived facts in a snapshot using only selected typed syntax.
// It does not mutate the input, classify packages, or infer runtime call targets.
// Definitions include locals, fields, file initializers and function literals.
// Dynamic calls have no target and a positioned limitation; their statically
// known references are still retained. Results are deterministically ordered.
func Extract(ctx context.Context, snapshot Snapshot) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, fmt.Errorf("extract source: %w", err)
	}
	collector := factCollector{ctx: ctx, objects: make(map[types.Object]ObjectID), packages: make(map[*types.Package]string), containers: make(map[ObjectID]bool)}
	result := Snapshot{Packages: snapshot.Packages}
	collector.result = &result
	for _, pkg := range snapshot.Packages {
		if err := ctx.Err(); err != nil {
			return Snapshot{}, fmt.Errorf("extract source: %w", err)
		}
		if pkg.Info == nil || pkg.FileSet == nil || pkg.Types == nil {
			return Snapshot{}, fmt.Errorf("extract package %s: %w", pkg.ID, ErrUntypedPackage)
		}
		collector.packages[pkg.Types] = pkg.ID
		collector.definitions(pkg)
	}
	for _, pkg := range snapshot.Packages {
		for _, file := range pkg.Files {
			owner := collector.container(pkg, file.Pos(), "file")
			ast.Walk(factVisitor{collector: &collector, pkg: pkg, owner: owner}, file)
			if err := ctx.Err(); err != nil {
				return Snapshot{}, fmt.Errorf("extract source: %w", err)
			}
		}
	}
	sortFacts(&result)
	if err := ctx.Err(); err != nil {
		return Snapshot{}, fmt.Errorf("extract source: %w", err)
	}
	return result, nil
}

type factCollector struct {
	ctx        context.Context
	result     *Snapshot
	objects    map[types.Object]ObjectID
	packages   map[*types.Package]string
	containers map[ObjectID]bool
}

func sourcePosition(pkg Package, pos token.Pos) Position {
	// Physical positions preserve disk ownership even in files with //line directives.
	position := pkg.FileSet.PositionFor(pos, false)
	return Position{File: position.Filename, Line: position.Line, Column: position.Column, Offset: position.Offset}
}

func positionedID(pkgID string, pos Position, name string) ObjectID {
	return ObjectID(strconv.Quote(pkgID) + ":" + strconv.Quote(pos.File) + ":" + strconv.Itoa(pos.Offset) + ":" + name)
}

func (collector *factCollector) definitions(pkg Package) {
	for ident, obj := range pkg.Info.Defs {
		if obj == nil || ident.Name == "_" {
			continue
		}
		collector.define(pkg, ident.Pos(), obj)
	}
	for node, obj := range pkg.Info.Implicits {
		if _, ok := node.(*ast.CaseClause); ok && obj != nil && obj.Name() != "_" {
			// Case-local variables share the guard identifier's Object.Pos.
			// Anchor each distinct Go object at its declaring case instead.
			collector.define(pkg, node.Pos(), obj)
		}
	}
}

func (collector *factCollector) define(pkg Package, pos token.Pos, obj types.Object) {
	position := sourcePosition(pkg, pos)
	id := positionedID(pkg.ID, position, obj.Name())
	collector.objects[obj] = id
	collector.result.Definitions = append(collector.result.Definitions, Definition{ID: id, Name: obj.Name(), PackageID: pkg.ID, File: position.File, Position: position, Object: obj})
}

func (collector *factCollector) container(pkg Package, pos token.Pos, name string) ObjectID {
	position := sourcePosition(pkg, pos)
	id := positionedID(pkg.ID, position, name)
	if !collector.containers[id] {
		collector.result.Definitions = append(collector.result.Definitions, Definition{ID: id, Name: name, PackageID: pkg.ID, File: position.File, Position: position})
		collector.containers[id] = true
	}
	return id
}

func (collector *factCollector) objectID(obj types.Object) ObjectID {
	if obj == nil {
		return ""
	}
	switch objType := obj.(type) {
	case *types.Func:
		obj = objType.Origin()
	case *types.Var:
		obj = objType.Origin()
	}
	if id, ok := collector.objects[obj]; ok {
		return id
	}
	if pkgName, ok := obj.(*types.PkgName); ok {
		return collector.packageID(pkgName.Imported())
	}
	// Builtins and dependencies lacking syntax have no invented source position.
	path := "builtin"
	if obj.Pkg() != nil {
		path = string(collector.packageID(obj.Pkg()))
	}
	return ObjectID(path + ":" + types.ObjectString(obj, func(pkg *types.Package) string { return pkg.Path() }))
}

func (collector *factCollector) packageID(pkg *types.Package) ObjectID {
	if id, ok := collector.packages[pkg]; ok {
		return ObjectID("package:" + id)
	}
	return ObjectID("package:" + pkg.Path())
}

type factVisitor struct {
	collector *factCollector
	pkg       Package
	owner     ObjectID
	signature *types.Signature
}

func (visitor factVisitor) Visit(node ast.Node) ast.Visitor {
	if node == nil || visitor.collector.ctx.Err() != nil {
		return nil
	}
	switch node := node.(type) {
	case *ast.FuncDecl:
		visitor.owner = visitor.collector.objectID(visitor.pkg.Info.Defs[node.Name])
		visitor.signature, _ = visitor.pkg.Info.TypeOf(node.Name).(*types.Signature)
	case *ast.FuncLit:
		visitor.owner = visitor.collector.container(visitor.pkg, node.Pos(), "closure")
		visitor.signature, _ = visitor.pkg.Info.TypeOf(node).(*types.Signature)
	case *ast.TypeSpec:
		visitor.owner = visitor.collector.objectID(visitor.pkg.Info.Defs[node.Name])
	case *ast.ValueSpec:
		if len(node.Names) > 1 {
			// A tuple initializer belongs to the declaration as a whole, not
			// arbitrarily to its first variable.
			visitor.owner = visitor.collector.container(visitor.pkg, node.Pos(), "declaration")
		} else if obj := visitor.pkg.Info.Defs[node.Names[0]]; obj != nil && node.Names[0].Name != "_" {
			visitor.owner = visitor.collector.objectID(obj)
		}
	}
	visitor.record(node)
	return visitor
}

func (visitor factVisitor) add(kind FactKind, pos token.Pos, target ObjectID, resolved bool, detail string) {
	visitor.collector.result.Facts = append(visitor.collector.result.Facts, Fact{Kind: kind, Source: visitor.owner, Target: target, Position: sourcePosition(visitor.pkg, pos), Resolved: resolved, Detail: detail})
}

func (visitor factVisitor) record(node ast.Node) {
	switch node := node.(type) {
	case *ast.Ident:
		visitor.reference(Reference, node)
	case *ast.SelectorExpr:
		visitor.reference(Selector, node.Sel)
	case *ast.ImportSpec:
		obj := visitor.pkg.Info.Implicits[node]
		if node.Name != nil {
			obj = visitor.pkg.Info.Defs[node.Name]
		}
		if pkgName, ok := obj.(*types.PkgName); ok {
			visitor.add(Import, node.Path.Pos(), visitor.collector.packageID(pkgName.Imported()), true, node.Path.Value)
		}
	case *ast.CallExpr:
		visitor.call(node)
	case *ast.ValueSpec:
		visitor.valueSpec(node)
	case *ast.AssignStmt:
		visitor.assignment(node)
	case *ast.RangeStmt:
		visitor.rangeBindings(node)
	case *ast.ReturnStmt:
		if visitor.signature != nil {
			visitor.bindValues(tupleTypes(visitor.signature.Results()), node.Results)
		}
	default:
		visitor.collectionBindings(node)
	}
}

func (visitor factVisitor) collectionBindings(node ast.Node) {
	switch node := node.(type) {
	case *ast.IndexExpr:
		// Both map stores and lookups convert the index to the map key type.
		if mapping, ok := structuralUnderlying(visitor.pkg.Info.TypeOf(node.X)).(*types.Map); ok {
			visitor.bind(node.Index.Pos(), visitor.pkg.Info.TypeOf(node.Index), mapping.Key())
		}
	case *ast.CompositeLit:
		visitor.composite(node)
	case *ast.SendStmt:
		if channel, ok := structuralUnderlying(visitor.pkg.Info.TypeOf(node.Chan)).(*types.Chan); ok {
			visitor.bind(node.Value.Pos(), visitor.pkg.Info.TypeOf(node.Value), channel.Elem())
		}
	}
}

func (visitor factVisitor) reference(kind FactKind, ident *ast.Ident) {
	if obj := visitor.pkg.Info.Uses[ident]; obj != nil {
		visitor.add(kind, ident.Pos(), visitor.collector.objectID(obj), true, "")
	}
}

func (visitor factVisitor) assignment(stmt *ast.AssignStmt) {
	targets := make([]types.Type, 0, len(stmt.Lhs))
	for _, lhs := range stmt.Lhs {
		targets = append(targets, visitor.pkg.Info.TypeOf(lhs))
	}
	visitor.bindValues(targets, stmt.Rhs)
}

func (visitor factVisitor) valueSpec(spec *ast.ValueSpec) {
	targets := make([]types.Type, 0, len(spec.Names))
	for _, name := range spec.Names {
		var target types.Type
		if obj := visitor.pkg.Info.Defs[name]; obj != nil {
			target = obj.Type()
		}
		targets = append(targets, target)
	}
	visitor.bindValues(targets, spec.Values)
}

func (visitor factVisitor) call(call *ast.CallExpr) {
	if visitor.pkg.Info.Types[call.Fun].IsType() {
		if len(call.Args) == 1 {
			visitor.bind(call.Args[0].Pos(), visitor.pkg.Info.TypeOf(call.Args[0]), visitor.pkg.Info.TypeOf(call.Fun))
		}
		return
	}
	target, dynamic := visitor.callee(call.Fun)
	if target == "" || dynamic {
		visitor.add(Call, call.Fun.Pos(), "", false, "dynamic target")
		visitor.collector.result.Limitations = append(visitor.collector.result.Limitations, Limitation{Position: sourcePosition(visitor.pkg, call.Fun.Pos()), Reason: "runtime call target is not statically established"})
	} else {
		visitor.add(Call, call.Fun.Pos(), target, true, "")
		if visitor.reflectedInvocation(call.Fun) {
			// The reflect API call is static, but the function invoked by it
			// is not. Keep that API edge without inventing a runtime edge.
			visitor.collector.result.Limitations = append(visitor.collector.result.Limitations, Limitation{Position: sourcePosition(visitor.pkg, call.Fun.Pos()), Reason: "reflected runtime call target is not statically established"})
		}
	}
	signature, ok := visitor.pkg.Info.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return
	}
	targets := tupleTypes(signature.Params())
	if signature.Variadic() && !call.Ellipsis.IsValid() && len(targets) != 0 {
		last := len(targets) - 1
		variadic, ok := targets[last].(*types.Slice)
		if !ok {
			return
		}
		element := variadic.Elem()
		targets = targets[:last]
		for len(targets) < visitor.argumentCount(call.Args) {
			targets = append(targets, element)
		}
	}
	visitor.bindValues(targets, call.Args)
}

func (visitor factVisitor) argumentCount(args []ast.Expr) int {
	if len(args) == 1 {
		if tuple, ok := visitor.pkg.Info.TypeOf(args[0]).(*types.Tuple); ok {
			return tuple.Len()
		}
	}
	return len(args)
}

func (visitor factVisitor) callee(expr ast.Expr) (ObjectID, bool) {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return visitor.callee(expr.X)
	case *ast.IndexExpr:
		return visitor.callee(expr.X)
	case *ast.IndexListExpr:
		return visitor.callee(expr.X)
	case *ast.FuncLit:
		return visitor.collector.container(visitor.pkg, expr.Pos(), "closure"), false
	case *ast.Ident:
		obj := visitor.pkg.Info.Uses[expr]
		switch obj.(type) {
		case *types.Func, *types.Builtin:
			return visitor.collector.objectID(obj), false
		}
	case *ast.SelectorExpr:
		if selection := visitor.pkg.Info.Selections[expr]; selection != nil {
			_, dynamic := selection.Recv().Underlying().(*types.Interface)
			if method, ok := selection.Obj().(*types.Func); ok {
				// Recv is the outer receiver for promoted selections. The
				// declaration receiver still identifies embedded interface dispatch.
				signature, _ := method.Type().(*types.Signature)
				if receiver := signature.Recv(); receiver != nil {
					_, interfaceMethod := receiver.Type().Underlying().(*types.Interface)
					dynamic = dynamic || interfaceMethod
				}
			}
			return visitor.collector.objectID(selection.Obj()), dynamic || selection.Kind() == types.FieldVal
		}
		obj := visitor.pkg.Info.Uses[expr.Sel]
		_, function := obj.(*types.Func)
		return visitor.collector.objectID(obj), !function
	}
	return "", true
}

// reflectedInvocation recognizes invocation APIs by their Go object, not spelling
// at the use site (imports may be renamed and Value methods may be promoted).
func (visitor factVisitor) reflectedInvocation(expr ast.Expr) bool {
	if paren, ok := expr.(*ast.ParenExpr); ok {
		return visitor.reflectedInvocation(paren.X)
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	selection := visitor.pkg.Info.Selections[selector]
	if selection == nil {
		return false
	}
	method, ok := selection.Obj().(*types.Func)
	if !ok || method.Pkg() == nil || method.Pkg().Path() != "reflect" || (method.Name() != "Call" && method.Name() != "CallSlice") {
		return false
	}
	signature, _ := method.Type().(*types.Signature)
	receiver := signature.Recv()
	if receiver == nil {
		return false
	}
	named, ok := receiver.Type().(*types.Named)
	return ok && named.Obj().Name() == "Value"
}

func (visitor factVisitor) rangeBindings(stmt *ast.RangeStmt) {
	if stmt.Tok != token.ASSIGN {
		return
	}
	key, value := rangeTypes(visitor.pkg.Info.TypeOf(stmt.X))
	// Ranges have no initializer expressions: position implicit assignments at
	// their actual destinations, retaining yielded types rather than X's type.
	if stmt.Key != nil {
		visitor.bind(stmt.Key.Pos(), key, visitor.pkg.Info.TypeOf(stmt.Key))
	}
	if stmt.Value != nil {
		visitor.bind(stmt.Value.Pos(), value, visitor.pkg.Info.TypeOf(stmt.Value))
	}
}

func rangeTypes(original types.Type) (types.Type, types.Type) {
	underlying := structuralUnderlying(original)
	if pointer, ok := underlying.(*types.Pointer); ok {
		underlying = pointer.Elem().Underlying()
	}
	switch typ := underlying.(type) {
	case *types.Array:
		return types.Typ[types.Int], typ.Elem()
	case *types.Slice:
		return types.Typ[types.Int], typ.Elem()
	case *types.Map:
		return typ.Key(), typ.Elem()
	case *types.Chan:
		return typ.Elem(), nil
	case *types.Basic:
		if typ.Info()&types.IsString != 0 {
			return types.Typ[types.Int], types.Typ[types.Rune]
		}
		return types.Default(original), nil
	case *types.Signature:
		if typ.Params().Len() == 1 {
			if yield, ok := structuralUnderlying(typ.Params().At(0).Type()).(*types.Signature); ok {
				params := tupleTypes(yield.Params())
				switch len(params) {
				case 1:
					return params[0], nil
				case 2:
					return params[0], params[1]
				}
			}
		}
	}
	return nil, nil
}

// structuralUnderlying selects a representative of a type parameter's structural
// constraint for type-checked ranges, sends, map indices and composite literals.
// These operations require common underlying types (apart from channel direction),
// so every surviving term yields the same element/field types. Keep original in rangeTypes for integer
// ranges, which yield the type parameter itself, not its underlying integer type.
func structuralUnderlying(typ types.Type) types.Type {
	if parameter, ok := types.Unalias(typ).(*types.TypeParam); ok {
		terms := rangeTerms(parameter.Constraint(), make(map[types.Type][]*types.Term))
		if len(terms) == 0 || terms[0] == nil {
			return nil
		}
		return terms[0].Type().Underlying()
	}
	return typ.Underlying()
}

// rangeTerms intersects embedded constraints and expands unions. A nil term
// denotes the unrestricted set; an empty slice denotes the empty set. Choosing
// the first syntactic term without intersection can pick an excluded type.
func rangeTerms(typ types.Type, cache map[types.Type][]*types.Term) (result []*types.Term) {
	if terms, ok := cache[typ]; ok {
		return terms
	}
	defer func() { cache[typ] = result }()
	switch underlying := typ.Underlying().(type) {
	case *types.Union:
		var terms []*types.Term
		for i := 0; i < underlying.Len(); i++ {
			term := underlying.Term(i)
			if _, ok := term.Type().Underlying().(*types.Interface); ok {
				for _, nested := range rangeTerms(term.Type(), cache) {
					terms = appendRangeTerm(terms, nested)
				}
			} else {
				terms = appendRangeTerm(terms, term)
			}
		}
		return terms
	case *types.Interface:
		terms := []*types.Term{nil}
		for embedded := range underlying.EmbeddedTypes() {
			var intersection []*types.Term
			for _, other := range rangeTerms(embedded, cache) {
				for _, term := range terms {
					if common, ok := intersectRangeTerm(term, other); ok {
						intersection = appendRangeTerm(intersection, common)
					}
				}
			}
			terms = intersection
		}
		if underlying.IsComparable() {
			terms = slices.DeleteFunc(terms, func(term *types.Term) bool {
				return term != nil && !types.Comparable(term.Type())
			})
		}
		return terms
	default:
		return []*types.Term{types.NewTerm(false, typ)}
	}
}

// Embedded interface unions may repeat terms. Deduplicate them so shared
// constraints do not multiply work at each subsequent intersection.
func appendRangeTerm(terms []*types.Term, term *types.Term) []*types.Term {
	for _, existing := range terms {
		if existing == term || (existing != nil && term != nil && existing.Tilde() == term.Tilde() && types.Identical(existing.Type(), term.Type())) {
			return terms
		}
	}
	return append(terms, term)
}

func intersectRangeTerm(left, right *types.Term) (*types.Term, bool) {
	if left == nil {
		return right, true
	}
	if right == nil {
		return left, true
	}
	leftType, rightType := left.Type(), right.Type()
	if right.Tilde() {
		leftType = leftType.Underlying()
	}
	if left.Tilde() {
		rightType = rightType.Underlying()
	}
	if !types.Identical(leftType, rightType) {
		return nil, false
	}
	if left.Tilde() {
		return right, true
	}
	return left, true
}

func tupleTypes(tuple *types.Tuple) []types.Type {
	result := make([]types.Type, 0, tuple.Len())
	for i := 0; i < tuple.Len(); i++ {
		result = append(result, tuple.At(i).Type())
	}
	return result
}

func (visitor factVisitor) bindValues(targets []types.Type, values []ast.Expr) {
	if len(values) == 1 {
		if tuple, ok := visitor.pkg.Info.TypeOf(values[0]).(*types.Tuple); ok {
			for i, target := range targets {
				if i < tuple.Len() {
					visitor.bind(values[0].Pos(), tuple.At(i).Type(), target)
				}
			}
			return
		}
	}
	for i, value := range values {
		if i < len(targets) {
			visitor.bind(value.Pos(), visitor.pkg.Info.TypeOf(value), targets[i])
		}
	}
}

func (visitor factVisitor) bind(pos token.Pos, from, to types.Type) {
	if from == nil || to == nil {
		return
	}
	// A type parameter's underlying interface describes its constraint, not
	// a runtime interface conversion (even when the constraint embeds one).
	if _, parameter := types.Unalias(to).(*types.TypeParam); parameter {
		return
	}
	if _, ok := to.Underlying().(*types.Interface); !ok {
		return
	}
	var target ObjectID
	switch named := to.(type) {
	case *types.Named:
		target = visitor.collector.objectID(named.Obj())
	case *types.Alias:
		target = visitor.collector.objectID(named.Obj())
	}
	visitor.collector.result.Facts = append(visitor.collector.result.Facts, Fact{Kind: Binding, Source: visitor.owner, Target: target, Position: sourcePosition(visitor.pkg, pos), Resolved: target != "", FromType: from, ToType: to})
}

func (visitor factVisitor) composite(literal *ast.CompositeLit) {
	underlying := structuralUnderlying(visitor.pkg.Info.TypeOf(literal))
	// In []*Struct{{Field: value}}, go/types gives the elided inner
	// composite literal a pointer type even though its fields are struct fields.
	if pointer, ok := underlying.(*types.Pointer); ok {
		underlying = pointer.Elem().Underlying()
	}
	for index, element := range literal.Elts {
		value := element
		key, keyed := element.(*ast.KeyValueExpr)
		if keyed {
			value = key.Value
		}
		var target types.Type
		switch typ := underlying.(type) {
		case *types.Struct:
			fieldIndex := index
			if keyed {
				ident, ok := key.Key.(*ast.Ident)
				if !ok {
					continue
				}
				fieldIndex = -1
				for i := 0; i < typ.NumFields(); i++ {
					if typ.Field(i).Name() == ident.Name {
						fieldIndex = i
						break
					}
				}
			}
			if fieldIndex >= 0 && fieldIndex < typ.NumFields() {
				target = typ.Field(fieldIndex).Type()
			}
		case *types.Slice:
			target = typ.Elem()
		case *types.Array:
			target = typ.Elem()
		case *types.Map:
			if keyed {
				visitor.bind(key.Key.Pos(), visitor.pkg.Info.TypeOf(key.Key), typ.Key())
			}
			target = typ.Elem()
		}
		visitor.bind(value.Pos(), visitor.pkg.Info.TypeOf(value), target)
	}
}

func sortFacts(snapshot *Snapshot) {
	slices.SortFunc(snapshot.Definitions, func(a, b Definition) int { return strings.Compare(string(a.ID), string(b.ID)) })
	slices.SortStableFunc(snapshot.Facts, func(a, b Fact) int {
		if order := strings.Compare(a.Position.File, b.Position.File); order != 0 {
			return order
		}
		if a.Position.Offset != b.Position.Offset {
			return a.Position.Offset - b.Position.Offset
		}
		if order := strings.Compare(string(a.Kind), string(b.Kind)); order != 0 {
			return order
		}
		return strings.Compare(string(a.Target), string(b.Target))
	})
	slices.SortFunc(snapshot.Limitations, func(a, b Limitation) int {
		if order := strings.Compare(a.Position.File, b.Position.File); order != 0 {
			return order
		}
		return a.Position.Offset - b.Position.Offset
	})
}
