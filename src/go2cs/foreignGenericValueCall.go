// foreignGenericValueCall.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A call to ANOTHER package's generic function with a value whose C# type cannot implement the function's method-set
// constraint (shapeWitnessTakesValuePair): `lib.Describe(time.Second)` against `func Describe[S fmt.Stringer](s S)
// string`. The declaration `Describe<S>(S s) where S : fmt.Stringer` is compiled in its own assembly, so no witness
// parameter can be added to it for this caller. An interface satisfies its own constraint in Go and in C#, so the call
// converts as the Go call that names it does, `lib.Describe[fmt.Stringer](time.Second)`:
//
//	lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(time.Second))
//
// golib reads through the value adapter wherever the value's own type is asked for (%T, a type switch, ==, a map key), so
// the body answers as it does in Go while it only passes S values on. A function that can tell the two apart (it takes a
// func(S), makes a zero S, gives a []S to slices.Contains) takes a shape witness in its own package, from its own source
// (foreignValueBodyAgrees, foreignValuePositionConverts; shapeWitness.go), and the call names one.

package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// foreignValuePositions is each type-parameter position of the foreign generic function a call names whose argument
// takes the interface form, with the constraint it converts to; nil when the call has none, or holds one it cannot carry.
func (v *Visitor) foreignValuePositions(fn *types.Func, instance types.Instance) map[int]types.Type {
	return v.foreignValuePositionsIn(fn, instance, v.currentShapeWitnessClauseDropped)
}

// foreignValuePositionsIn is foreignValuePositions in a declaration whose witnessed type parameters clauseDropped names. A
// witnessed S has no C# clause and holds any value, so `lib.Name(s)` takes the interface form as a value type does:
//
//	lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>())
//
// So does a type parameter whose own constraint does not lead to the callee's in C# (typeParamConvertsDynamically): it has a
// pointer term, or writes the method out, which declares an interface of its own. So does an interface with the methods of
// the callee's constraint that is not one of its C# bases:
//
//	hand.Written<hand.Written_S>(fmt_StringerᴠWritten_S.ᐧFrom(s))
func (v *Visitor) foreignValuePositionsIn(fn *types.Func, instance types.Instance, clauseDropped func(*types.TypeParam) bool) map[int]types.Type {
	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil || signature.TypeParams() == nil || fn.Pkg() == nil || v.pkg == nil || fn.Pkg().Path() == v.pkg.Path() {
		return nil
	}

	// The selection of the function's package names its in-place constraints (shapeWitnessNamedConstraint), and a -tests variant
	// reads it again at its first use.
	shapeWitnessForeignLoad(fn.Pkg())

	var positions map[int]types.Type

	for i := range min(signature.TypeParams().Len(), instance.TypeArgs.Len()) {
		typeParam, typeArg := signature.TypeParams().At(i), instance.TypeArgs.At(i)

		instantiated := shapeWitnessInstantiatedConstraint(typeParam, instance.TypeArgs)
		argTypeParam, isTypeParam := types.Unalias(typeArg).(*types.TypeParam)

		// An interface, or a type parameter's constraint, that leads to the callee's by its own C# bases satisfies the clause.
		based := !isTypeParam && types.IsInterface(typeArg) && interfaceHasCSBase(typeArg, instantiated, 0)

		if isTypeParam {
			_, pointerCore := pointerCoreConstraint(argTypeParam)
			based = !pointerCore && interfaceHasCSBase(argTypeParam.Constraint(), instantiated, 0)
		}

		dynamic := isTypeParam && (clauseDropped(argTypeParam) || !based && v.typeParamConvertsDynamically(argTypeParam, instantiated))
		adapted := !isTypeParam && !based && types.IsInterface(typeArg) && v.interfaceElementTakesAdapter(instantiated, typeArg)

		// A type whose own package implements the interface needs no adapter, and satisfies the clause as it is.
		if !dynamic && !adapted && !shapeWitnessTakesValuePair(v.pkg, typeArg, instantiated) && !v.productionValueIsForeign(typeArg) || shapeWitnessed(fn.Origin(), i) {
			continue
		}

		constraint, ok := types.Unalias(instantiated).(*types.Named)

		if !ok || constraint.Obj().Pkg() == nil && !isPredeclaredError(constraint) || shapeWitnessSelfReferential(typeParam) {
			continue
		}

		iface, ok := constraint.Underlying().(*types.Interface)

		if !ok || iface.NumMethods() == 0 || !isMethodSetBeyondComparable(iface) || !v.methodSetConstraintNeeded(fn.Origin(), i) {
			continue
		}

		if !foreignValuePositionConverts(signature, typeParam) || !v.foreignValueBodyAgrees(fn.Origin(), i, constraint, map[methodSetNeedKey]bool{}) {
			continue
		}

		// So does one whose record this package has read.
		if probe := TempVarMarker + "probe"; !dynamic && !isAdapterWrap(v.convertToInterfaceType(constraint, typeArg, probe), probe) {
			continue
		}

		if positions == nil {
			positions = map[int]types.Type{}
		}

		positions[i] = constraint
	}

	return positions
}

// productionValueIsForeign reports whether typeArg is a value type of the package under test in a test file of that same package,
// converted against the compiled package (suiteRefersToModule): the files are of one Go package, and of two assemblies.
func (v *Visitor) productionValueIsForeign(typeArg types.Type) bool {
	named, ok := types.Unalias(typeArg).(*types.Named)

	return ok && suiteRefersToModule && !currentPackageIsExternalTest && named.Obj().Pkg() == v.pkg && !types.IsInterface(named) && !v.declaredInTestFile(named.Obj())
}

// foreignValueWrapped reports whether converting name, a value of typeArg, to the interface gave the form a call passes:
// the value adapter, or a type parameter's own conversion (`((any)(name).OrTypedNilOf())?._<I>()`).
func foreignValueWrapped(typeArg types.Type, wrapped, name string) bool {
	if _, isTypeParam := types.Unalias(typeArg).(*types.TypeParam); isTypeParam {
		return wrapped != name
	}

	return isAdapterWrap(wrapped, name)
}

// foreignValuePositionConverts reports whether every place the signature names the type parameter is one whose value
// converts by itself: a direct parameter or result, a variadic ...S, or a plain []S parameter, which projects
// element by element. A []S whose S has a method the callee calls took a witness from its own source (shapeWitnessAliasingReach).
func foreignValuePositionConverts(signature *types.Signature, typeParam *types.TypeParam) bool {
	for i := range signature.Params().Len() {
		if t := signature.Params().At(i).Type(); types.Unalias(t) != types.Type(typeParam) && !typeParamIsSliceParameter(t, typeParam) && typeMentionsTypeParam(t, typeParam, map[types.Type]bool{}) {
			return false
		}
	}

	for i := range signature.Results().Len() {
		if t := signature.Results().At(i).Type(); types.Unalias(t) != types.Type(typeParam) && typeMentionsTypeParam(t, typeParam, map[types.Type]bool{}) {
			return false
		}
	}

	for i := range signature.TypeParams().Len() {
		if sibling := signature.TypeParams().At(i); sibling != typeParam && constraintMentionsTypeParam(sibling.Constraint(), typeParam) {
			return false
		}
	}

	return true
}

// foreignValueBodyAgrees reports whether fn's body answers the same for the interface as for the value: it names the type
// parameter only where no zero value and no type identity of it comes from the name (foreignValueNameAgrees), converts no
// container of it to an interface, does not read its memory through package unsafe, and hands it on only to generics that
// agree too.
func (v *Visitor) foreignValueBodyAgrees(fn *types.Func, index int, constraint types.Type, seen map[methodSetNeedKey]bool) bool {
	key := methodSetNeedKey{fn: fn, index: index}

	if seen[key] {
		return true
	}

	seen[key] = true
	decl, info := v.genericFuncSource(fn)

	if decl == nil || decl.Body == nil || info == nil {
		return false
	}

	typeParam := fn.Type().(*types.Signature).TypeParams().At(index)

	if foreignValueNamedResults(fn.Type().(*types.Signature), typeParam) {
		return false
	}

	agrees := true
	var parents []ast.Node

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if n == nil {
			parents = parents[:len(parents)-1]
			return false
		}

		if !agrees {
			return false
		}

		switch node := n.(type) {
		case *ast.FuncLit:
			signature, ok := info.TypeOf(node).(*types.Signature)
			agrees = ok && !foreignValueNamedResults(signature, typeParam)
		case *ast.CallExpr:
			agrees = !foreignValueReadUnsafely(info, node, typeParam)
		case *ast.Ident:
			if typeName, ok := info.Uses[node].(*types.TypeName); ok && typeName.Type() == types.Type(typeParam) {
				agrees = foreignValueNameAgrees(info, node, parents)
			} else if instance, ok := info.Instances[node]; ok && instance.TypeArgs != nil {
				agrees = v.foreignValueInstanceAgrees(info, node, instance, typeParam, constraint, seen)
			}
		}

		if expr, ok := n.(ast.Expr); ok && agrees {
			agrees = foreignValueContainerAgrees(info, expr, typeParam, parents)
		}

		parents = append(parents, n)
		return true
	})

	return agrees
}

// foreignValueReadUnsafely reports whether a call asks package unsafe about a value of the type parameter:
// `unsafe.Sizeof(s)`, `unsafe.Pointer(&s)` of any pointer to one, or `(*S)(p)` of an unsafe pointer. The interface has
// its own size and its own memory.
func foreignValueReadUnsafely(info *types.Info, call *ast.CallExpr, typeParam *types.TypeParam) bool {
	if len(call.Args) == 0 {
		return false
	}

	arg := info.TypeOf(call.Args[0])

	if info.Types[call.Fun].IsType() {
		target := info.TypeOf(call.Fun)

		return isUnsafePointer(target) && typeMentionsTypeParam(arg, typeParam, map[types.Type]bool{}) ||
			isUnsafePointer(arg) && typeMentionsTypeParam(target, typeParam, map[types.Type]bool{})
	}

	// Sizeof, Alignof, Offsetof: the rest of package unsafe takes a pointer, a slice or a string.
	return types.Unalias(arg) == types.Type(typeParam) && unsafeBuiltin(info, call) != nil
}

// foreignValueNamedResults reports whether a signature names a result whose type holds the type parameter: such a result
// starts as its zero value, which is nil for the interface.
func foreignValueNamedResults(signature *types.Signature, typeParam *types.TypeParam) bool {
	for i := range signature.Results().Len() {
		if result := signature.Results().At(i); result.Name() != "" && typeMentionsTypeParam(result.Type(), typeParam, map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// foreignValueInstanceAgrees reports whether a generic the body names at the type parameter answers the same for the
// interface: a function whose own body agrees, and whose constraint the interface meets.
func (v *Visitor) foreignValueInstanceAgrees(info *types.Info, ident *ast.Ident, instance types.Instance, typeParam *types.TypeParam, constraint types.Type, seen map[methodSetNeedKey]bool) bool {
	for i := range instance.TypeArgs.Len() {
		arg := instance.TypeArgs.At(i)

		if !typeMentionsTypeParam(arg, typeParam, map[types.Type]bool{}) {
			continue
		}

		callee, isFunc := info.Uses[ident].(*types.Func)

		if !isFunc || types.Unalias(arg) != types.Type(typeParam) || shapeWitnessed(callee.Origin(), i) || !v.foreignValueBodyAgrees(callee.Origin(), i, constraint, seen) {
			return false
		}

		inner, ok := callee.Origin().Type().(*types.Signature).TypeParams().At(i).Constraint().Underlying().(*types.Interface)

		if !ok || !types.Implements(constraint, inner) {
			return false
		}
	}

	return true
}

// foreignValueNameAgrees reports whether one place a body names the type parameter S reads the same with the interface
// there. It is the type of a func literal's parameter or result (`func(v S) string`), the key of a map
// (`map[S]bool{}`, which golib compares through the value adapter), the element of a slice that starts empty
// (`make([]S, 0, n)`, `var out []S`), or a type argument. Every other place can make a zero S or ask for S's identity.
func foreignValueNameAgrees(info *types.Info, ident *ast.Ident, parents []ast.Node) bool {
	parent := func(depth int) ast.Node {
		if len(parents) < depth {
			return nil
		}

		return parents[len(parents)-depth]
	}

	var container ast.Expr

	switch holder := parent(1).(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		// `show[S](v)`, `f := show[S]`: foreignValueInstanceAgrees answers for the generic the list belongs to.
		return true
	case *ast.Field:
		_, inFuncType := parent(3).(*ast.FuncType)
		_, inFuncLit := parent(4).(*ast.FuncLit)

		return inFuncType && inFuncLit
	case *ast.MapType:
		if holder.Key != ident || typeNamesTypeParam(info, holder.Value, info.Uses[ident]) {
			return false
		}

		container = holder
	case *ast.ArrayType:
		if holder.Len != nil {
			return false
		}

		container = holder
	default:
		return false
	}

	switch user := parent(2).(type) {
	case *ast.CompositeLit:
		return user.Type == container && len(user.Elts) == 0
	case *ast.ValueSpec:
		return user.Type == container
	case *ast.CallExpr:
		builtin, ok := info.Uses[getCallFunIdent(user.Fun)].(*types.Builtin)

		if !ok || builtin.Name() != "make" || len(user.Args) == 0 || user.Args[0] != container {
			return false
		}

		if _, isMap := container.(*ast.MapType); isMap {
			return true
		}

		length := info.Types[user.Args[1]].Value

		return length != nil && constant.Sign(length) == 0
	}

	return false
}

// typeNamesTypeParam reports whether a type expression names the type parameter object declares.
func typeNamesTypeParam(info *types.Info, expr ast.Expr, object types.Object) bool {
	named := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && info.Uses[ident] == object {
			named = true
		}

		return !named
	})

	return named
}

// foreignValueContainerAgrees reports whether an expression whose type holds the type parameter S without being S (a
// []S, a map[S]bool, a func(S) string) stays that type where it is used. Converted to an interface, `any(xs)` or an
// argument of Printf's, it shows S's name. cap reaches the zero elements behind a []S, and clear makes them.
func foreignValueContainerAgrees(info *types.Info, expr ast.Expr, typeParam *types.TypeParam, parents []ast.Node) bool {
	holds := func(expr ast.Expr) bool {
		value, ok := info.Types[expr]
		return ok && value.IsValue() && types.Unalias(value.Type) != types.Type(typeParam) && typeMentionsTypeParam(value.Type, typeParam, map[types.Type]bool{})
	}

	if len(parents) == 0 || !holds(expr) {
		return true
	}

	stays := func(target types.Type) bool {
		return target != nil && !types.IsInterface(target)
	}

	switch user := parents[len(parents)-1].(type) {
	case *ast.CallExpr:
		if user.Fun == expr {
			return true
		}

		if info.Types[user.Fun].IsType() {
			return stays(info.TypeOf(user.Fun))
		}

		if info.Types[user.Fun].IsBuiltin() {
			ident := getCallFunIdent(user.Fun)

			return ident != nil && ident.Name != "cap" && ident.Name != "clear" && ident.Name != "panic" && ident.Name != "print" && ident.Name != "println"
		}

		signature, ok := info.TypeOf(user.Fun).Underlying().(*types.Signature)

		if !ok {
			return false
		}

		for i, arg := range user.Args {
			if arg == expr && !stays(argumentParameterType(signature, i, user.Ellipsis.IsValid())) {
				return false
			}
		}
	case *ast.AssignStmt:
		for i, right := range user.Rhs {
			if right == expr && len(user.Lhs) == len(user.Rhs) && info.TypeOf(user.Lhs[i]) != nil && !stays(info.TypeOf(user.Lhs[i])) {
				return false
			}
		}
	case *ast.ValueSpec:
		return user.Type == nil || stays(info.TypeOf(user.Type))
	case *ast.CompositeLit, *ast.KeyValueExpr, *ast.SendStmt, *ast.ReturnStmt, *ast.TypeAssertExpr:
		return false
	case *ast.BinaryExpr:
		return stays(info.TypeOf(user.X)) && stays(info.TypeOf(user.Y))
	}

	return true
}

// convForeignGenericValueCall converts such a call with the interface as the type argument (see the file comment). A
// result of the type parameter's type is asserted back to the value's own type, which the adapter holds.
func (v *Visitor) convForeignGenericValueCall(callExpr *ast.CallExpr, context LambdaContext) (string, bool) {
	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return "", false
	}

	instance, ok := v.info.Instances[funIdent]

	if !ok || instance.TypeArgs == nil {
		return "", false
	}

	fn, ok := v.info.Uses[funIdent].(*types.Func)

	if !ok {
		return "", false
	}

	positions := v.foreignValuePositions(fn, instance)

	if len(positions) == 0 {
		return "", false
	}

	signature := fn.Origin().Type().(*types.Signature)
	typeArgs := make([]types.Type, instance.TypeArgs.Len())

	for i := range typeArgs {
		if typeArgs[i] = instance.TypeArgs.At(i); positions[i] != nil {
			typeArgs[i] = positions[i]
		}
	}

	instantiated, err := types.Instantiate(types.NewContext(), signature, typeArgs, false)

	if err != nil {
		return "", false
	}

	target := instantiated.(*types.Signature)

	// The call converts in place, over the instantiation the interface gives it; everything is put back afterwards.
	savedFun, savedArgs := callExpr.Fun, callExpr.Args
	savedTypes := map[ast.Expr]types.TypeAndValue{}

	setType := func(expr ast.Expr, t types.Type) {
		saved := v.info.Types[expr]

		if _, held := savedTypes[expr]; !held {
			savedTypes[expr] = saved
		}

		saved.Type = t
		v.info.Types[expr] = saved
	}

	defer func() {
		callExpr.Fun, callExpr.Args = savedFun, savedArgs
		v.info.Instances[funIdent] = instance

		for expr, saved := range savedTypes {
			if saved.Type == nil {
				delete(v.info.Types, expr)
			} else {
				v.info.Types[expr] = saved
			}
		}
	}()

	v.info.Instances[funIdent] = types.Instance{TypeArgs: typeListOf(typeArgs), Type: target}

	// C# infers a type argument from the arguments' own types, so the call names all of them. The list the source may
	// hold (`lib.Describe[time.Duration]`) is replaced.
	fun := ast.Unparen(callExpr.Fun)

	switch e := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(e.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(e.X)
	}

	explicit := &ast.IndexListExpr{X: fun, Lbrack: fun.End(), Rbrack: fun.End()}
	savedTypeArgs := v.instantiationTypeArgs
	v.instantiationTypeArgs = map[ast.Expr]string{}

	defer func() { v.instantiationTypeArgs = savedTypeArgs }()

	for i, typeArg := range typeArgs {
		index := ast.NewIdent(fmt.Sprintf("typeArg%s%d", TempVarMarker, i))
		explicit.Indices = append(explicit.Indices, index)
		v.instantiationTypeArgs[index] = v.getCSharpTypeName(typeArg)
	}

	callExpr.Fun = explicit

	for _, expr := range []ast.Expr{explicit, fun, funIdent} {
		setType(expr, target)
	}

	switch results := target.Results(); results.Len() {
	case 0:
	case 1:
		setType(callExpr, results.At(0).Type())
	default:
		setType(callExpr, results)
	}

	// A []S argument is a slice of the value's own type; a new slice of adapters over its elements stands for it.
	projections := map[string]string{}

	for i := range callExpr.Args {
		spread := callExpr.Ellipsis.IsValid()
		paramType := argumentParameterType(signature, i, spread)

		if paramType == nil {
			continue
		}

		// `lib.Run[lib.HandlerFunc](func(v int) int { return v })`: the argument has the underlying type alone, so it
		// converts to the value type first, `lib.HandlerFunc(func...)`, and the adapter holds that.
		if typeParam, ok := types.Unalias(paramType).(*types.TypeParam); ok && positions[typeParam.Index()] != nil {
			elem, named := types.Unalias(instance.TypeArgs.At(typeParam.Index())).(*types.Named)

			if argType := v.info.TypeOf(callExpr.Args[i]); named && argType != nil && !types.Identical(argType, elem) {
				conversion, restore := v.conversionTo(elem, callExpr.Args[i])
				args := append([]ast.Expr(nil), callExpr.Args...)
				args[i] = conversion
				callExpr.Args = args

				defer restore()
			}

			continue
		}

		slice, ok := types.Unalias(paramType).(*types.Slice)

		if !ok {
			continue
		}

		typeParam, ok := types.Unalias(slice.Elem()).(*types.TypeParam)

		if !ok || positions[typeParam.Index()] == nil {
			continue
		}

		elem, constraint := instance.TypeArgs.At(typeParam.Index()), positions[typeParam.Index()]
		elemVar := fmt.Sprintf("elem%s%d", TempVarMarker, i)
		placeholder := ast.NewIdent(fmt.Sprintf("widened%s%d", TempVarMarker, i))
		projections[placeholder.Name] = fmt.Sprintf("builtin.widen<%s, %s>(%s, %s => %s)", v.getCSharpTypeName(elem), v.getCSharpTypeName(constraint),
			v.convExpr(callExpr.Args[i], nil), elemVar, v.convertToInterfaceType(constraint, elem, elemVar))

		sliceType := types.NewSlice(constraint)
		object := types.NewVar(token.NoPos, v.pkg, placeholder.Name, sliceType)
		v.info.Uses[placeholder] = object
		v.info.Types[placeholder] = types.TypeAndValue{Type: sliceType}
		args := append([]ast.Expr(nil), callExpr.Args...)
		args[i] = placeholder
		callExpr.Args = args

		defer func() {
			delete(v.info.Uses, placeholder)
			delete(v.info.Types, placeholder)
		}()
	}

	rendered := v.convCallExpr(callExpr, context)

	for name, projection := range projections {
		rendered = strings.Replace(rendered, name, projection, 1)
	}

	return v.foreignValueResultCast(callExpr, rendered, signature, instance.TypeArgs, positions), true
}

// conversionTo is the conversion `T(arg)` to a defined type that the source leaves implicit, and what forgets it again.
func (v *Visitor) conversionTo(target *types.Named, arg ast.Expr) (*ast.CallExpr, func()) {
	name := ast.NewIdent(target.Obj().Name())
	conversion := &ast.CallExpr{Fun: name, Lparen: arg.Pos(), Args: []ast.Expr{arg}, Rparen: arg.End()}

	// Only go/types makes a TypeAndValue that is a type.
	if typeName, err := types.Eval(token.NewFileSet(), nil, token.NoPos, "int"); err == nil {
		typeName.Type = target
		v.info.Types[name] = typeName
	}

	v.info.Uses[name] = target.Obj()
	v.info.Types[conversion] = types.TypeAndValue{Type: target}

	return conversion, func() {
		delete(v.info.Uses, name)
		delete(v.info.Types, name)
		delete(v.info.Types, conversion)
	}
}

// foreignValueResultCast asserts each result of a proxied type parameter back to the value's own type. A discarded call
// is left alone.
func (v *Visitor) foreignValueResultCast(callExpr *ast.CallExpr, rendered string, signature *types.Signature, typeArgs *types.TypeList, positions map[int]types.Type) string {
	if callExpr == v.resultDiscardedExpr {
		return rendered
	}

	casts := map[int]string{}

	for r := range signature.Results().Len() {
		if typeParam, ok := types.Unalias(signature.Results().At(r).Type()).(*types.TypeParam); ok && positions[typeParam.Index()] != nil {
			typeArg := typeArgs.At(typeParam.Index())
			casts[r] = fmt.Sprintf("._<%s>()", v.getCSharpTypeName(typeArg))

			// A type parameter can stand for an interface, and a nil one stays nil.
			if _, isTypeParam := types.Unalias(typeArg).(*types.TypeParam); isTypeParam {
				casts[r] = fmt.Sprintf(" switch { { } %[1]sv => %[1]sv%[2]s, _ => default! }", TempVarMarker, casts[r])
			}
		}
	}

	if len(casts) == 0 {
		return rendered
	}

	if signature.Results().Len() == 1 {
		if strings.HasPrefix(casts[0], " ") {
			return fmt.Sprintf("(%s%s)", rendered, casts[0])
		}

		return rendered + casts[0]
	}

	value := TempVarMarker + "r"
	elements := make([]string, signature.Results().Len())

	for r := range elements {
		elements[r] = fmt.Sprintf("%s.Item%d%s", value, r+1, casts[r])
	}

	return fmt.Sprintf("(%s switch { var %s => (%s) })", rendered, value, strings.Join(elements, ", "))
}

// typeListOf is a type-argument list over args, which go/types builds only for an instantiation it makes.
func typeListOf(args []types.Type) *types.TypeList {
	params := make([]*types.TypeParam, len(args))

	for i := range params {
		params[i] = types.NewTypeParam(types.NewTypeName(token.NoPos, nil, fmt.Sprintf("T%d", i), nil), types.NewInterfaceType(nil, nil).Complete())
	}

	origin := types.NewNamed(types.NewTypeName(token.NoPos, nil, "typeList", nil), types.NewStruct(nil, nil), nil)
	origin.SetTypeParams(params)
	instance, err := types.Instantiate(nil, origin, args, false)

	if err != nil {
		return nil
	}

	return instance.(*types.Named).TypeArgs()
}

// convInstantiationTypeArgs is the C# type-argument list convForeignGenericValueCall prepared for indices, or "" where
// the list is the source's own.
func (v *Visitor) convInstantiationTypeArgs(indices []ast.Expr) string {
	names := make([]string, len(indices))

	for i, index := range indices {
		name, ok := v.instantiationTypeArgs[index]

		if !ok {
			return ""
		}

		names[i] = name
	}

	return strings.Join(names, ", ")
}
