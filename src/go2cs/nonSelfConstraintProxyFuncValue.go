// nonSelfConstraintProxyFuncValue.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A generic FUNCTION used as a VALUE, where a pointer type argument cannot be the C# type argument: the method-set
// constraint is nominal in C#, and the golib box implements no user interface (CS0311). A CALL converts at its call
// site, by one of three routes:
//
//   - the non-self constraint proxy (nonSelfConstraintProxy.go): `lib.One(x)` renders `lib.One<itemжNamerᴾ>(x)`, each
//     box converts to the proxy, and a result of the type parameter casts back;
//   - the element-wise widening to the constraint, for a type parameter reached only in []N parameters (go/ast's
//     walkList): `lib.Walk(builtin.widen<ж<item>, lib.Namer>(items, elemᴛ0 => new itemжNamer(elemᴛ0)))`;
//   - the func-result projection, for one reached only as a func result (crypto/hmac's New, funcResultProjection).
//
// A func value has no call site. Go's `h := lib.One[*item]` is a `func(*item) string`, whose C# delegate is
// `Func<ж<item>, @string>`; the written `lib.One<ж<item>>` does not satisfy the constraint (CS0311), and the proxy's
// method group does not convert to the delegate (CS0123). So the value renders as a lambda with Go's parameter types
// that makes exactly the call the converter makes for `lib.One(x)`:
//
//	h := lib.One[*item]           var h = (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0);
//	p := lib.Pick[*item]          var p = (ж<item> ᴛ0, ж<item> ᴛ1) => ((ж<item>)(lib.Pick<itemжNamerᴾ>(ᴛ0, ᴛ1)));
//	f := lib.Names[*item]         Funcꓸꓸꓸ<ж<item>, @string> f = (variadic<ж<item>> ᴛ0) =>
//	                                  lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ0.slice(), …).ꓸꓸꓸ);
//	w := lib.Walk[*item]          var w = (slice<ж<item>> ᴛ0) => lib.Walk<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(ᴛ0, …));
//
// The parameters are typed, so the lambda is valid where nothing target-types it (`var`). A ...T parameter widens the
// pack's own slice, which is the caller's slice for a spread and nil for no arguments, as at a call. Each widening is
// a copy, so the GO2CS2006 gate examines the callee of a func value as it does for a call (funcValueWideningSites).
// The non-self route's refusals by name apply to a func value already: they read every instantiation, not only calls.
//
// A lambda is a method per SITE, and a func value's identity is its method, where Go has one function per
// instantiation: `reflect.ValueOf(f).Pointer()` is equal for two sites and two packages taking `lib.One[*item]`, and
// differs for `lib.One[*other]`. So each lambda is registered with golib's GoFuncValue under the instantiation's Go
// name, spelled by import path (funcValueKey), and the first one registered is the delegate every site returns. The
// lambda carries Go's name for the function (`[GoWrapper("One[...]", "example/lib")]`), so runtime.FuncForPC reads
// `example/lib.One[...]`, and its frame is elided as Go elides the instantiation wrapper:
//
//	h := lib.One[*item]           var h = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("example/lib.One[*example.item]",
//	                                  [GoWrapper("One[...]", "example/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0));

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"sync"
)

// funcValueRouteKind is how a call converts at one type parameter position.
type funcValueRouteKind int

const (
	// funcValueProxy: the non-self constraint proxy.
	funcValueProxy funcValueRouteKind = iota

	// funcValueSliceWidening: the element-wise widening of []N parameters to the constraint.
	funcValueSliceWidening

	// funcValueFuncResult: the func-result projection through the pointer adapter.
	funcValueFuncResult

	// funcValueSelfProxy: the self-referential constraint proxy (constraintProxyFor), at a direct parameter. A call
	// passes the box, which converts to the proxy, and casts a result back; the value had no wrapper and rendered the
	// method group over the box (`smaller<ж<ranked>>`, CS8917/CS0311).
	funcValueSelfProxy

	// funcValueForeignValue: another package's generic over a value whose C# type cannot implement the constraint, which
	// a call instantiates with the interface (foreignGenericValueCall.go): `lib.Describe[time.Duration]`.
	funcValueForeignValue
)

// funcValueRoute is the route at one type parameter position. A widening route carries the constraint it widens to,
// which the wrapper renders as the type argument; the route is also read by the refusal pass, which renders nothing.
type funcValueRoute struct {
	kind       funcValueRouteKind
	constraint types.Type
	typeArg    string
}

// constrainedFuncValue reports the generic function funIdent names and the type parameter positions where its
// instantiation converts by one of the file comment's routes, when there is at least one.
func (v *Visitor) constrainedFuncValue(funIdent *ast.Ident) (*types.Func, types.Instance, map[*types.TypeParam]funcValueRoute, bool) {
	if funIdent == nil {
		return nil, types.Instance{}, nil, false
	}

	fn, ok := v.info.Uses[funIdent].(*types.Func)

	if !ok {
		return nil, types.Instance{}, nil, false
	}

	instance, ok := v.info.Instances[funIdent]

	if !ok || instance.TypeArgs == nil {
		return nil, types.Instance{}, nil, false
	}

	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil || signature.TypeParams() == nil {
		return nil, types.Instance{}, nil, false
	}

	typeParams := signature.TypeParams()
	routes := map[*types.TypeParam]funcValueRoute{}

	for i, constraint := range v.foreignValuePositions(fn, instance) {
		routes[typeParams.At(i)] = funcValueRoute{kind: funcValueForeignValue, constraint: constraint}
	}

	for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
		typeParam := typeParams.At(i)

		if _, foreignValue := routes[typeParam]; foreignValue || shapeWitnessed(fn.Origin(), i) {
			continue
		}

		if _, ok := v.constraintProxyFor(typeParam, instance.TypeArgs.At(i)); ok {
			routes[typeParam] = funcValueRoute{kind: funcValueSelfProxy}
			continue
		}

		if _, _, ok := v.nonSelfConstraintProxyPair(funIdent, typeParams, instance.TypeArgs, i); ok {
			routes[typeParam] = funcValueRoute{kind: funcValueProxy}
			continue
		}

		if _, constraint, ok := v.funcResultProjection(funIdent, instance.TypeArgs, i); ok {
			routes[typeParam] = funcValueRoute{kind: funcValueFuncResult, constraint: constraint}
			continue
		}

		if v.sliceWideningOnly(signature, fn.Origin(), typeParam, instance.TypeArgs.At(i)) {
			routes[typeParam] = funcValueRoute{kind: funcValueSliceWidening, constraint: typeParam.Constraint()}
		}
	}

	if len(routes) == 0 {
		return nil, types.Instance{}, nil, false
	}

	return fn, instance, routes, true
}

// sliceWideningOnly reports whether a call widens every argument of the type parameter to its constraint, as
// sliceWideningRoute decides for a call: the type parameter is reached only in []N parameters, at least one of them,
// under a method-set constraint the pointer type argument implements. An elided clause binds the box, and a variadic
// ...N the non-self proxy carries is that route, not this one.
func (v *Visitor) sliceWideningOnly(signature *types.Signature, fn *types.Func, typeParam *types.TypeParam, typeArg types.Type) bool {
	if typeParamReachedBesideSliceParameters(signature, typeParam) {
		return false
	}

	sliceParameter := false

	for i := range signature.Params().Len() {
		if typeParamIsSliceParameter(signature.Params().At(i).Type(), typeParam) {
			sliceParameter = true
		}
	}

	if !sliceParameter {
		return false
	}

	if !v.methodSetConstraintNeeded(fn, typeParam.Index()) {
		return false
	}

	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return false
	}

	pointer, ok := types.Unalias(typeArg).(*types.Pointer)

	return ok && types.Implements(pointer, iface)
}

// constrainedFuncValueWrapper renders the func value `valueExpr`, whose function funIdent names, as the lambda the
// file comment describes; callee is the function's rendering without type arguments (`lib.One`). It declines where
// no position converts, and where a parameter carries a converting type parameter in a shape no call converts (the
// refusal gates name those before emission).
func (v *Visitor) constrainedFuncValueWrapper(valueExpr ast.Expr, funIdent *ast.Ident, callee string) (string, bool) {
	fn, instance, routes, ok := v.constrainedFuncValue(funIdent)

	if !ok {
		return "", false
	}

	origin := fn.Origin().Type().(*types.Signature)
	instantiated, ok := instance.Type.(*types.Signature)

	if !ok || instantiated.Params().Len() != origin.Params().Len() {
		return "", false
	}

	// The type arguments: the proxy where the proxy route applies, recorded for package_info by the same call the call
	// site makes, and the constraint where a widening route applies.
	typeArgs := v.renderedTypeArgs(funIdent, instance.TypeArgs)

	for i := range origin.TypeParams().Len() {
		typeParam := origin.TypeParams().At(i)
		route, ok := routes[typeParam]

		if !ok {
			continue
		}

		switch route.kind {
		case funcValueProxy:
			proxyName, ok := v.nonSelfConstraintProxyFor(funIdent, origin.TypeParams(), instance.TypeArgs, i)

			if !ok {
				return "", false
			}

			route.typeArg = proxyName
			routes[typeParam] = route
		case funcValueSelfProxy:
			proxyName, ok := v.constraintProxyFor(typeParam, instance.TypeArgs.At(i))

			if !ok || len(typeArgs) != instance.TypeArgs.Len() {
				return "", false
			}

			// typeArgs holds this proxy already: renderedTypeArgs asks constraintProxyFor the same question first.
			route.typeArg = proxyName
			routes[typeParam] = route
		case funcValueFuncResult, funcValueSliceWidening, funcValueForeignValue:
			route.typeArg = v.getCSharpTypeName(route.constraint)
			routes[typeParam] = route

			// renderedTypeArgs renders this position as the box, which a call leaves to C#'s inference from the widened
			// argument. The value spells it, so the list must be the declared one, position for position.
			if len(typeArgs) != instance.TypeArgs.Len() {
				return "", false
			}

			typeArgs[i] = route.typeArg
		}
	}

	params := instantiated.Params()
	declarations := make([]string, params.Len())
	arguments := make([]string, params.Len())

	for i := range params.Len() {
		name := fmt.Sprintf("%s%d", TempVarMarker, i)
		variadic := instantiated.Variadic() && i == params.Len()-1

		if variadic {
			slice, ok := params.At(i).Type().Underlying().(*types.Slice)

			if !ok {
				return "", false
			}

			declarations[i] = fmt.Sprintf("variadic<%s> %s", v.getCSharpTypeName(slice.Elem()), name)
		} else {
			declarations[i] = fmt.Sprintf("%s %s", v.getCSharpTypeName(params.At(i).Type()), name)
		}

		argument, ok := v.constrainedFuncValueArgument(funIdent, instance, origin, routes, i, name, variadic)

		if !ok {
			return "", false
		}

		arguments[i] = argument
	}

	call := fmt.Sprintf("%s<%s>(%s)", callee, strings.Join(typeArgs, ", "), strings.Join(arguments, ", "))

	// A result of a proxied type parameter casts back to the box, exactly as at a call.
	call = v.proxiedResultCast(&ast.CallExpr{Fun: valueExpr}, call)

	// A result of a type parameter that took the interface is asserted back to the value's own type, as at a call.
	foreignValues := map[int]types.Type{}

	for typeParam, route := range routes {
		if route.kind == funcValueForeignValue {
			foreignValues[typeParam.Index()] = route.constraint
		}
	}

	call = v.foreignValueResultCast(&ast.CallExpr{}, call, origin, instance.TypeArgs, foreignValues)

	lambda := fmt.Sprintf("%s(%s) => %s", v.funcValueWrapperAttribute(fn), strings.Join(declarations, ", "), call)

	// One delegate per instantiation, shared by every site and package (golib GoFuncValue), so its identity is Go's.
	return fmt.Sprintf("global::go.golib.GoFuncValue.Of<%s>(%q, %s)", v.getCSharpTypeName(instantiated), v.funcValueKey(fn, instance), lambda), true
}

// reportFuncValueAnonymousStructTypeArgs warns (GO2CS2028) at each generic function in file taken as a value, not
// called, whose type arguments mention an anonymous struct: a value through golib's GoFuncValue (this file's wrapper)
// and a plain instantiation (`id<main_type>`) alike, since either way each package declares the struct as a C# type of
// its own.
func (v *Visitor) reportFuncValueAnonymousStructTypeArgs(file *ast.File) {
	called := map[*ast.Ident]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if ident := calleeFuncIdent(call.Fun); ident != nil {
				called[ident] = true
			}
		}

		return true
	})

	var sites []*ast.Ident

	for ident, instance := range v.info.Instances {
		if ident.Pos() < file.Pos() || ident.Pos() > file.End() || instance.TypeArgs == nil || called[ident] {
			continue
		}

		if _, ok := v.info.Uses[ident].(*types.Func); !ok {
			continue
		}

		for i := range instance.TypeArgs.Len() {
			if typeMentionsAnonymousStruct(instance.TypeArgs.At(i)) {
				sites = append(sites, ident)
				break
			}
		}
	}

	slices.SortFunc(sites, func(a, b *ast.Ident) int { return int(a.Pos() - b.Pos()) })

	for _, ident := range sites {
		v.warnFuncValueIdentityAcrossPackages(ident, v.funcValueKey(v.info.Uses[ident].(*types.Func), v.info.Instances[ident]))
	}
}

// calleeFuncIdent is the identifier naming the function a call's callee spells, through parentheses, an explicit
// instantiation and a package qualifier: `f`, `lib.F[T]`, `(lib.F[T])`. Nil for any other callee.
func calleeFuncIdent(fun ast.Expr) *ast.Ident {
	for {
		switch callee := ast.Unparen(fun).(type) {
		case *ast.IndexExpr:
			fun = callee.X
		case *ast.IndexListExpr:
			fun = callee.X
		case *ast.SelectorExpr:
			return callee.Sel
		case *ast.Ident:
			return callee
		default:
			return nil
		}
	}
}

// funcValueIdentityWarned holds the positions warned GO2CS2028, so a site rendered twice warns once.
var funcValueIdentityWarned sync.Map

// warnFuncValueIdentityAcrossPackages warns (GO2CS2028) at a func value whose type argument mentions an anonymous
// struct, key naming the instantiation. Each function that holds such a struct in a variable lifts it to a C# type of its
// own, and two packages share a lift only where one imports the other (unnamedTypeHomes.go), so the value taken in two
// functions can be two functions, where Go reads one. Within one function the identity holds (KnownIssues).
func (v *Visitor) warnFuncValueIdentityAcrossPackages(funIdent *ast.Ident, key string) {
	position := v.fset.Position(funIdent.Pos()).String()

	if _, warned := funcValueIdentityWarned.LoadOrStore(position, true); !warned {
		reportWarningDiagnostic(position, diagnosticFuncValueIdentityAnonymousStruct, fmt.Sprintf(
			"the func value %s has a type argument that mentions an anonymous struct: within one function every value "+
				"of it is one function, as in Go, but func-value identity across functions is not preserved for this type "+
				"argument (a function can declare its own C# type for the struct, so the values' reflect Pointer "+
				"and a map keyed by it see two functions); give the struct a name to keep one identity", key))
	}
}

// funcValueWrapperAttribute names the lambda as Go names the function a value of the instantiation calls, in the
// package that declares it: `[GoWrapper("One[...]", "example/lib")]`, so runtime.FuncForPC reads `example/lib.One[...]`.
// Go's value is an instantiation wrapper, which a traceback elides, as runtime.Callers does a marked frame.
func (v *Visitor) funcValueWrapperAttribute(fn *types.Func) string {
	goName := fn.Name() + "[...]"

	if pkg := fn.Pkg(); pkg != nil && pkg != v.pkg && !v.whiteboxProductionObject(fn.Origin()) {
		return fmt.Sprintf("[GoWrapper(%q, %q)] ", goName, pkg.Path())
	}

	return fmt.Sprintf("[GoWrapper(%q)] ", goName)
}

// funcValueKey is the name golib's GoFuncValue shares a value's delegate under: the instantiation with every package
// spelled by import path, which every package taking the value spells alike (`example/lib.One[*example/other.Item]`).
// A type declared inside a function is spelled the same in two functions, so where a type argument mentions one, its
// C# rendering is appended, which is unique to the declaration; such a type never leaves its package.
func (v *Visitor) funcValueKey(fn *types.Func, instance types.Instance) string {
	qualifier := func(pkg *types.Package) string { return pkg.Path() }
	args := make([]string, instance.TypeArgs.Len())
	local := []string{}

	for i := range args {
		arg := instance.TypeArgs.At(i)
		args[i] = types.TypeString(arg, qualifier)

		if typeMentionsFunctionLocalType(arg, map[types.Type]bool{}) {
			local = append(local, v.getCSharpTypeName(arg))
		}
	}

	key := fmt.Sprintf("%s.%s[%s]", fn.Pkg().Path(), fn.Name(), strings.Join(args, ","))

	if len(local) > 0 {
		key += " " + strings.Join(local, ",")
	}

	return key
}

// typeMentionsFunctionLocalType reports whether typ mentions a named type declared inside a function.
func typeMentionsFunctionLocalType(typ types.Type, seen map[types.Type]bool) bool {
	return typeMentions(typ, seen, func(t types.Type) bool {
		named, ok := t.(*types.Named)

		if !ok {
			return false
		}

		obj := named.Obj()

		return obj != nil && obj.Pkg() != nil && obj.Parent() != nil && obj.Parent() != obj.Pkg().Scope()
	})
}

// typeMentionsAnonymousStruct reports whether typ mentions a struct type that no declaration names (`struct{ A int }`).
func typeMentionsAnonymousStruct(typ types.Type) bool {
	return typeMentions(typ, map[types.Type]bool{}, func(t types.Type) bool {
		_, ok := t.(*types.Struct)
		return ok
	})
}

// typeMentions reports whether match holds for typ or for a type typ is spelled from: an element, key, parameter,
// result, field or type argument. A named type's own declaration is not read.
func typeMentions(typ types.Type, seen map[types.Type]bool, match func(types.Type) bool) bool {
	if typ == nil || seen[typ] {
		return false
	}

	seen[typ] = true
	typ = types.Unalias(typ)

	if match(typ) {
		return true
	}

	switch t := typ.(type) {
	case *types.Pointer:
		return typeMentions(t.Elem(), seen, match)
	case *types.Slice:
		return typeMentions(t.Elem(), seen, match)
	case *types.Array:
		return typeMentions(t.Elem(), seen, match)
	case *types.Chan:
		return typeMentions(t.Elem(), seen, match)
	case *types.Map:
		return typeMentions(t.Key(), seen, match) || typeMentions(t.Elem(), seen, match)
	case *types.Tuple:
		for i := range t.Len() {
			if typeMentions(t.At(i).Type(), seen, match) {
				return true
			}
		}
	case *types.Signature:
		return typeMentions(t.Params(), seen, match) || typeMentions(t.Results(), seen, match)
	case *types.Struct:
		for i := range t.NumFields() {
			if typeMentions(t.Field(i).Type(), seen, match) {
				return true
			}
		}
	case *types.Named:
		if args := t.TypeArgs(); args != nil {
			for i := range args.Len() {
				if typeMentions(args.At(i), seen, match) {
					return true
				}
			}
		}
	}

	return false
}

// constrainedFuncValueArgument is what the wrapper passes for parameter `index`, named `name` in the lambda: the
// conversion a call makes of an argument there. Declines a position no call converts.
func (v *Visitor) constrainedFuncValueArgument(funIdent *ast.Ident, instance types.Instance, origin *types.Signature, routes map[*types.TypeParam]funcValueRoute, index int, name string, variadic bool) (string, bool) {
	originType := origin.Params().At(index).Type()

	// The first converting type parameter the position mentions, in declared order, so the emission is deterministic.
	var reached *types.TypeParam

	for i := range origin.TypeParams().Len() {
		typeParam := origin.TypeParams().At(i)

		if _, ok := routes[typeParam]; ok && typeMentionsTypeParam(originType, typeParam, map[types.Type]bool{}) {
			reached = typeParam
			break
		}
	}

	if reached == nil {
		if variadic {
			return name + ".ꓸꓸꓸ", true
		}

		return name, true
	}

	route := routes[reached]

	if typeParam, ok := types.Unalias(originType).(*types.TypeParam); ok && typeParam == reached {
		if route.kind == funcValueForeignValue {
			wrapped := v.convertToInterfaceType(route.constraint, instance.TypeArgs.At(reached.Index()), name)

			return wrapped, foreignValueWrapped(instance.TypeArgs.At(reached.Index()), wrapped, name)
		}

		// A direct parameter: the box converts to the proxy as an argument. The widening routes never reach one.
		return name, route.kind == funcValueProxy || route.kind == funcValueSelfProxy
	}

	// The self-referential proxy is wrapped at a direct parameter only; a slice or callback shape declines.
	if route.kind == funcValueSelfProxy {
		return "", false
	}

	// A []T parameter, the variadic ...T among them: widened element-wise, from the pack's own slice for ...T.
	if typeParamIsSliceParameter(originType, reached) && route.kind != funcValueFuncResult {
		slice, ok := instance.Type.(*types.Signature).Params().At(index).Type().Underlying().(*types.Slice)

		if !ok {
			return "", false
		}

		elem := types.Unalias(slice.Elem())

		if _, pointer := elem.(*types.Pointer); !pointer && route.kind != funcValueForeignValue {
			return "", false
		}

		elemVar := fmt.Sprintf("elem%s%d", TempVarMarker, index)
		wrapped := fmt.Sprintf("new %s(%s)", route.typeArg, elemVar)

		if route.kind == funcValueSliceWidening || route.kind == funcValueForeignValue {
			wrapped = v.convertToInterfaceType(route.constraint, elem, elemVar)

			if !foreignValueWrapped(elem, wrapped, elemVar) {
				return "", false
			}
		}

		source := name

		if variadic {
			source = name + ".slice()"
		}

		widened := fmt.Sprintf("builtin.widen<%s, %s>(%s, %s => %s)", v.getCSharpTypeName(elem), route.typeArg, source, elemVar, wrapped)

		if variadic {
			return widened + ".ꓸꓸꓸ", true
		}

		return widened, true
	}

	// A func-typed parameter whose result projects through the adapter: the caller's delegate widens per invocation.
	if route.kind == funcValueFuncResult {
		return v.funcResultWidening(funIdent, instance.TypeArgs, index, originType, name)
	}

	// A func-typed parameter that mentions a proxied T: its delegate is over the proxy, so the caller's delegate is
	// re-wrapped as a lambda whose body converts, as the call site does (constraintProxyLambdaParams).
	if callback, ok := originType.Underlying().(*types.Signature); ok && !callback.Variadic() && route.kind == funcValueProxy {
		parameters := make([]string, callback.Params().Len())

		for p := range parameters {
			parameters[p] = fmt.Sprintf("%sp%d", ShadowVarMarker, p)
		}

		list := strings.Join(parameters, ", ")

		return fmt.Sprintf("(%s) => %s(%s)", list, name, list), true
	}

	return "", false
}

// constrainedFuncValueInstantiation is the wrapper for an explicit instantiation written as a value
// (`lib.One[*item]`), x its base. A call's callee (convCallExpr's calleeExpr) is not a value and declines.
func (v *Visitor) constrainedFuncValueInstantiation(instantiation ast.Expr, x ast.Expr) (string, bool) {
	if instantiation == v.calleeExpr {
		return "", false
	}

	var funIdent *ast.Ident

	switch base := ast.Unparen(x).(type) {
	case *ast.Ident:
		funIdent = base
	case *ast.SelectorExpr:
		funIdent = base.Sel
	default:
		return "", false
	}

	if _, _, _, ok := v.constrainedFuncValue(funIdent); !ok {
		return "", false
	}

	// The written type arguments convert as the plain instantiation's do, so an anonymous struct among them is lifted
	// to its declared C# type before the wrapper names it (convStructType); the rendering itself is the wrapper's.
	callExprContext := DefaultCallExprContext()
	callExprContext.sourceIsTypeParams = true

	switch written := instantiation.(type) {
	case *ast.IndexExpr:
		v.convExprList([]ast.Expr{written.Index}, written.Lbrack, callExprContext)
	case *ast.IndexListExpr:
		v.convExprList(written.Indices, written.Lbrack, callExprContext)
	}

	xContext := DefaultLambdaContext()
	xContext.suppressGenericTypeArgs = true

	xIdentContext := DefaultIdentContext()
	xIdentContext.suppressGenericTypeArgs = true

	return v.constrainedFuncValueWrapper(instantiation, funIdent, v.convExpr(x, []ExprContext{xContext, xIdentContext}))
}
