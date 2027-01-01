// nonSelfConstraintProxy.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A POINTER type argument against a NON-self-referential method-set constraint, at a generic FUNCTION call:
// tsc's `convertMapToOptions[O optionParser](m, keys, parser O) O` called with `&compilerOptionsParser{}`. The C#
// constraint `where O : optionParser` is nominal and golib's box implements no user interface (CS0311), so the type
// argument renders as a constraint proxy: the self-referential proxy with no self parameter, a class that holds the
// caller's box, implements the interface by forwarding every method as written, and converts implicitly to and from
// the box. A result of type O is cast back to the box, which is the same pointer (the proxy's own box), not a copy.
//
// The route is deliberately narrow (docs/phase4/DESIGN-constraint-proxy-nonself.md, section 9's rulings):
//
//   - a generic FUNCTION only: a generic named type would carry the proxy in its own identity (ruling 1);
//   - a type parameter that is a DIRECT parameter or result of the callee, or (class B) one reached in []T parameters
//     beside a func-typed parameter that mentions it, whose []T argument then projects to the proxy (sliceWideningRoute):
//     one reached only as a func result keeps funcResultProjection, one reached only inside []N keeps the element-wise
//     widening to the constraint;
//   - a constraint clause the callee actually EMITS (methodSetConstraintNeeded): an elided clause binds the box.
//
// The refusals by name live in nonSelfConstraintProxyRefusals.go.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// nonSelfConstraintProxyKey prefixes a non-self proxy's constraintProxies entry. Its record closes no interface over
// a placeholder (packageInfoWriter), and its class lives in the assembly that records it even when the interface is
// foreign: no other assembly declares a non-self proxy for the pair.
const nonSelfConstraintProxyKey = "nonself|"

// nonSelfClosedConstraintProxyKey prefixes the entry of a non-self proxy whose constraint is a generic interface closed
// over the call's own type arguments (`[T any, M mover[T]]` at `walk[item](&steps{}, …)`). Its record names the closed
// interface and says so (`Closed = true`), since a generic interface otherwise marks the self-referential form.
const nonSelfClosedConstraintProxyKey = nonSelfConstraintProxyKey + "closed|"

// nonSelfSpelledConstraintProxyKey prefixes the entry of such a proxy where golib's placeholders do not meet a constraint of the
// interface's own type parameters (`Acc[T Number]`). C# checks `typeof(Acc<GoTypeParameter0>)`, so its record names the
// interface's definition and writes its arguments beside it (definitionNotation).
const nonSelfSpelledConstraintProxyKey = nonSelfClosedConstraintProxyKey + "spelled|"

// nonSelfConstraint is the constraint a non-self proxy implements at one instantiation. resolved is false while an
// in-place constraint's lift has no name yet: constraint then carries the deferred marker as its name, and the record
// waits for the barrier (deferConstraintRecord). open is the constraint over the element's own type parameters
// (openProxyConstraint), which the record names; it is nil, with unforwardable saying why, where no one proxy class can
// implement the constraint for every instantiation, and the site is refused by name (nonSelfConstraintProxyRefusals.go).
type nonSelfConstraint struct {
	constraint    *types.Named
	resolved      bool
	open          *types.Named
	unforwardable string
}

// nonSelfConstraintShape reports whether position i of an instantiation has the non-self proxy's SHAPE: a pointer to a
// named type, against a method-set interface with at least one method that does not mention the type parameter itself.
// The interface is a named one (`[O optionParser]`), a generic one closed over the instantiation's own arguments
// (`[T any, M mover[T]]`), or one written in place, read through its lift (`[T interface{ Len() int }]`,
// `[T any, M interface{ Move(T) T }]`). It returns the element and the constraint. The callee-dependent gates (direct
// position, emitted clause) are separate.
func (v *Visitor) nonSelfConstraintShape(typeParams *types.TypeParamList, typeArgs *types.TypeList, i int) (*types.Named, nonSelfConstraint, bool) {
	none := nonSelfConstraint{}

	if typeParams == nil || typeArgs == nil || i >= typeParams.Len() || i >= typeArgs.Len() {
		return nil, none, false
	}

	ptr, ok := types.Unalias(typeArgs.At(i)).(*types.Pointer)

	if !ok {
		return nil, none, false
	}

	elemNamed, ok := types.Unalias(ptr.Elem()).(*types.Named)

	if !ok {
		return nil, none, false
	}

	typeParam := typeParams.At(i)
	constraintNamed, resolved, ok := v.namedMethodConstraint(typeParam)

	if !ok || constraintNamed.Obj().Pkg() == nil && !isPredeclaredError(constraintNamed) {
		return nil, none, false
	}

	iface, ok := constraintNamed.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || !(iface.IsMethodSet() || isMethodSetWithPointerNamedUnion(iface)) {
		return nil, none, false
	}

	if constraintNamed.TypeArgs().Len() > 0 {
		// A constraint that names the parameter it constrains is the self-referential proxy's (constraintProxyFor).
		if typeMentionsTypeParam(constraintNamed, typeParam, map[types.Type]bool{}) {
			return nil, none, false
		}

		mapping := make(map[*types.TypeParam]types.Type, typeParams.Len())

		for j := range min(typeParams.Len(), typeArgs.Len()) {
			mapping[typeParams.At(j)] = typeArgs.At(j)
		}

		if constraintNamed, ok = substituteTypeParams(constraintNamed, mapping).(*types.Named); !ok {
			return nil, none, false
		}
	}

	open, unforwardable := openProxyConstraint(elemNamed, constraintNamed)

	return elemNamed, nonSelfConstraint{constraintNamed, resolved, open, unforwardable}, true
}

// namedMethodConstraint is a type parameter's constraint as a named interface: the declared one, or the lift of one
// written in place or behind an alias (`type Messager = interface{ Message() string }`), whether or not it captures a
// type parameter (inlineConstraintNamed reads the capturing form).
func (v *Visitor) namedMethodConstraint(typeParam *types.TypeParam) (constraint *types.Named, resolved bool, ok bool) {
	if named, isNamed := types.Unalias(typeParam.Constraint()).(*types.Named); isNamed {
		return named, true, true
	}

	if named, resolved, ok := v.inlineConstraintNamed(typeParam); ok {
		return named, resolved, true
	}

	iface, isInterface := types.Unalias(typeParam.Constraint()).(*types.Interface)

	if !isInterface || iface.NumMethods() == 0 || len(liftCapturedTypeParams(iface)) > 0 {
		return nil, false, false
	}

	foreignName := ""

	if typeParam.Obj().Pkg() != v.pkg {
		if _, foreignName = v.importedInlineConstraintLift(typeParam); foreignName == "" {
			return nil, false, false
		}
	}

	named, resolved := v.inlineConstraintOrigin(typeParam.Obj().Pkg(), iface, nil, foreignName)

	return named, resolved, true
}

// typeParamIsDirectPosition reports whether the type parameter is, by itself, a parameter or result of the signature.
func typeParamIsDirectPosition(signature *types.Signature, typeParam *types.TypeParam) bool {
	for i := range signature.Params().Len() {
		if signature.Params().At(i).Type() == types.Type(typeParam) {
			return true
		}
	}

	for i := range signature.Results().Len() {
		if signature.Results().At(i).Type() == types.Type(typeParam) {
			return true
		}
	}

	return false
}

// typeParamIsSliceParameter reports whether t is exactly []T (a variadic ...T included): the position convCallExpr's
// element-wise widening projects (elementWiseSliceWidening).
func typeParamIsSliceParameter(t types.Type, typeParam *types.TypeParam) bool {
	slice, ok := types.Unalias(t).(*types.Slice)

	if !ok {
		return false
	}

	elem, ok := types.Unalias(slice.Elem()).(*types.TypeParam)

	return ok && elem == typeParam
}

// typeParamIsVariadicParameter reports whether the signature's variadic parameter is exactly ...T.
func typeParamIsVariadicParameter(signature *types.Signature, typeParam *types.TypeParam) bool {
	return signature.Variadic() && typeParamIsSliceParameter(signature.Params().At(signature.Params().Len()-1).Type(), typeParam)
}

// typeParamTakesProxyRoute reports whether the type parameter's reach in the signature is one the non-self proxy
// carries: a direct parameter or result, a variadic ...T, or (TS readiness class B, tsc's tsbaseline.GetErrorBaseline) []T parameters
// beside a func-typed parameter whose signature mentions T. The second needs the proxy as much as the first: the []T
// argument projects element-wise either way, and only a type argument the callback's delegate can also name binds
// both, so `join[T Named](xs []T, cmp func(a, b T) int)` called with []*item renders T as the proxy, never as the
// constraint (the callback takes *item) or the box (the widened slice is not a slice of boxes). A variadic ...T is a
// direct parameter at a call that lists its arguments, `names(a, b)` rendering `names<itemжNamedᴾ>(Ꮡa, Ꮡb)` where each
// box converts to the proxy; a call that spreads a slice, `names(xs...)`, widens it element-wise to the proxy, the
// same projection class B takes.
func typeParamTakesProxyRoute(signature *types.Signature, typeParam *types.TypeParam) bool {
	if typeParamIsDirectPosition(signature, typeParam) || typeParamIsVariadicParameter(signature, typeParam) {
		return true
	}

	if typeParamUnreached(signature, typeParam) {
		return true
	}

	sliceParameter, funcParameter := false, false

	for i := range signature.Params().Len() {
		paramType := signature.Params().At(i).Type()

		if typeParamIsSliceParameter(paramType, typeParam) {
			sliceParameter = true
			continue
		}

		if callback, ok := paramType.Underlying().(*types.Signature); ok && typeMentionsTypeParam(callback, typeParam, map[types.Type]bool{}) {
			funcParameter = true
		}
	}

	return sliceParameter && funcParameter
}

// typeParamUnreached reports whether neither the signature nor another type parameter's constraint mentions the type
// parameter: `viaGeneric[T Namer]() string`, which only a call that writes its type argument can instantiate. The proxy
// is the one rendering that compiles and keeps T's identity inside the callee (a proxy reflects as the pointer it
// stands for); the box fails the nominal clause (CS0311) and the constraint would make T an interface.
func typeParamUnreached(signature *types.Signature, typeParam *types.TypeParam) bool {
	if typeMentionsTypeParam(signature, typeParam, map[types.Type]bool{}) {
		return false
	}

	typeParams := signature.TypeParams()

	for i := range typeParams.Len() {
		if other := typeParams.At(i); other != typeParam && typeMentionsTypeParam(other.Constraint(), typeParam, map[types.Type]bool{}) {
			return false
		}
	}

	return true
}

// typeParamReachedBesideSliceParameters reports whether the signature mentions the type parameter anywhere but in a
// []T parameter. Where it does not, the element-wise widening renders T as the constraint itself (go/ast's walkList).
func typeParamReachedBesideSliceParameters(signature *types.Signature, typeParam *types.TypeParam) bool {
	for i := range signature.Params().Len() {
		if paramType := signature.Params().At(i).Type(); !typeParamIsSliceParameter(paramType, typeParam) && typeMentionsTypeParam(paramType, typeParam, map[types.Type]bool{}) {
			return true
		}
	}

	for i := range signature.Results().Len() {
		if typeMentionsTypeParam(signature.Results().At(i).Type(), typeParam, map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// sliceWidening is what convCallExpr's element-wise []N widening projects one argument to.
type sliceWidening int

const (
	// wideningToConstraint: `widen<ж<E>, I>(xs, e => new EжI(e))`, T rendered as the constraint (walkList).
	wideningToConstraint sliceWidening = iota

	// wideningToProxy: `widen<ж<E>, EжIᴾ>(xs, e => new EжIᴾ(e))`, T rendered as the non-self proxy.
	wideningToProxy

	// wideningNone: T renders as the box (its clause is elided), so the caller's slice binds as it is, shared.
	wideningNone
)

// sliceWideningRoute decides what an argument elementWiseSliceWidening names projects to, from how the call renders the
// type parameter. convCallExpr's emission and the GO2CS2006 gate both ask it, so the gate examines exactly the
// arguments that are copied. A type parameter reached only in []T parameters widens to the constraint.
func (v *Visitor) sliceWideningRoute(callExpr *ast.CallExpr, typeParam *types.TypeParam) sliceWidening {
	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return wideningToConstraint
	}

	instance, ok := v.info.Instances[funIdent]

	if !ok || instance.TypeArgs == nil {
		return wideningToConstraint
	}

	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return wideningToConstraint
	}

	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil || signature.TypeParams() == nil {
		return wideningToConstraint
	}

	index := typeParam.Index()

	if index < 0 || index >= signature.TypeParams().Len() || signature.TypeParams().At(index) != typeParam || index >= instance.TypeArgs.Len() {
		return wideningToConstraint
	}

	// A shape-witness position binds the caller's slice as it is: T is the element itself (shapeWitness.go).
	if shapeWitnessed(fn.Origin(), index) {
		return wideningNone
	}

	// Where the clause is elided T binds the box, and the slice binds as it is, shared as in Go, with T's own zero value and
	// type inside the callee.
	if !v.methodSetConstraintNeeded(fn.Origin(), index) {
		return wideningNone
	}

	// A variadic ...T takes the non-self proxy at every call (typeParamTakesProxyRoute), so a spread slice widens to it.
	if !typeParamReachedBesideSliceParameters(signature, typeParam) {
		if typeParamIsVariadicParameter(signature, typeParam) {
			if _, self := v.constraintProxyFor(typeParam, instance.TypeArgs.At(index)); !self {
				if _, _, ok := v.nonSelfConstraintProxyPair(funIdent, signature.TypeParams(), instance.TypeArgs, index); ok {
					return wideningToProxy
				}
			}
		}

		return wideningToConstraint
	}

	// The self-referential proxy keeps today's emission: no site reaches it (the class B census: std x4, the
	// behavioral corpus and the tsc closure).
	if _, ok := v.constraintProxyFor(typeParam, instance.TypeArgs.At(index)); ok {
		return wideningToConstraint
	}

	if _, _, ok := v.nonSelfConstraintProxyPair(funIdent, signature.TypeParams(), instance.TypeArgs, index); ok {
		return wideningToProxy
	}

	// A kept clause the proxy does not carry keeps today's widening: no census site reaches it, and the shapes the tsc
	// closure holds are refused by name (GO2CS2005 ruling 1, GO2CS2006).
	return wideningToConstraint
}

// nonSelfConstraintProxyPair is the element and the constraint of the non-self proxy for position `i` of the generic
// function `funIdent` names, when the route applies there. It records nothing, so the GO2CS2006 gate can ask it before
// any emission.
func (v *Visitor) nonSelfConstraintProxyPair(funIdent *ast.Ident, typeParams *types.TypeParamList, typeArgs *types.TypeList, i int) (*types.Named, nonSelfConstraint, bool) {
	none := nonSelfConstraint{}
	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil, none, false
	}

	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil {
		return nil, none, false
	}

	typeParam := typeParams.At(i)
	elemNamed, constraint, ok := v.nonSelfConstraintShape(typeParams, typeArgs, i)

	if !ok || !typeParamTakesProxyRoute(signature, typeParam) {
		return nil, none, false
	}

	// The existing routes keep their sites: a func-result projection, and an elided clause (the box binds).
	if _, _, projected := v.funcResultProjection(funIdent, typeArgs, i); projected {
		return nil, none, false
	}

	if constraint.open == nil || !v.methodSetConstraintNeeded(fn.Origin(), i) {
		return nil, none, false
	}

	return elemNamed, constraint, true
}

// sliceOnlyConstraintTypeArg is the constraint a written or spelled type argument renders as at position `i` of the
// generic function `funIdent` names, when the pointer has the non-self proxy's shape and the callee reaches the type
// parameter only inside []T parameters: the element-wise widening binds T to the constraint there
// (sliceWideningRoute's wideningToConstraint), so the box would fail the emitted clause (CS0311). An elided clause,
// a shape witness and a variadic ...T keep their own renderings.
func (v *Visitor) sliceOnlyConstraintTypeArg(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (*types.Named, bool) {
	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok || typeArgs == nil || i >= typeArgs.Len() {
		return nil, false
	}

	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil || signature.TypeParams() == nil || i >= signature.TypeParams().Len() {
		return nil, false
	}

	typeParam := signature.TypeParams().At(i)
	_, constraint, ok := v.nonSelfConstraintShape(signature.TypeParams(), typeArgs, i)

	if !ok || shapeWitnessed(fn.Origin(), i) || typeParamIsVariadicParameter(signature, typeParam) || typeParamReachedBesideSliceParameters(signature, typeParam) {
		return nil, false
	}

	sliceParameter := false

	for p := range signature.Params().Len() {
		if typeParamIsSliceParameter(signature.Params().At(p).Type(), typeParam) {
			sliceParameter = true
			break
		}
	}

	if !sliceParameter || !v.methodSetConstraintNeeded(fn.Origin(), i) {
		return nil, false
	}

	return constraint.constraint, true
}

// nonSelfConstraintProxyFor is constraintProxySigArg's fallback when constraintProxyFor gives no (self-referential)
// proxy: the non-self proxy's name for position `i` of the generic function `funIdent` names, recorded for
// package_info, or false when the route does not apply.
func (v *Visitor) nonSelfConstraintProxyFor(funIdent *ast.Ident, typeParams *types.TypeParamList, typeArgs *types.TypeList, i int) (string, bool) {
	elemNamed, constraint, ok := v.nonSelfConstraintProxyPair(funIdent, typeParams, typeArgs, i)

	if !ok {
		return "", false
	}

	// Proxy name element-simple + ж + interface-simple + ᴾ — MUST match ImplementGenerator.EmitConstraintProxy, or be told to
	// it by the record, where two pairs would share it (proxyNameCollisions.go). The suffix keeps it distinct from the
	// same-package pointer adapter, element + ж + interface. A generic element's proxy is generic over its parameters
	// (genericElementProxy.go).
	proxyName, recordedName := v.proxyElementName(elemNamed)+PointerPrefix+v.declaredSimpleName(constraint.constraint)+NonSelfConstraintProxySuffix, ""

	if name, collides := collidingProxyName(elemNamed.Origin().Obj(), constraint.constraint.Origin().Obj(), v.proxyElementName(elemNamed), v.pkg); collides {
		proxyName = name + NonSelfConstraintProxySuffix
		recordedName = proxyName
	}

	if constraint.resolved {
		v.recordNonSelfConstraintProxy(elemNamed, constraint.open, recordedName)
	} else if !v.routeProbe {
		v.deferConstraintRecord(typeParams.At(i), func() {
			if elemNamed, constraint, ok := v.nonSelfConstraintShape(typeParams, typeArgs, i); ok && constraint.resolved && constraint.open != nil {
				v.recordNonSelfConstraintProxy(elemNamed, constraint.open, recordedName)
			}
		})
	}

	_, elementArgs := v.proxyElementRecord(elemNamed)

	return proxyName + elementArgs, true
}

// recordNonSelfConstraintProxy records the pair for package_info, with its proxy's name where that is not the plain one.
func (v *Visitor) recordNonSelfConstraintProxy(elemNamed *types.Named, open *types.Named, proxyName string) {
	elementRecord, _ := v.proxyElementRecord(elemNamed)
	key, interfaceFullName := nonSelfConstraintProxyKey, ""

	if open.TypeArgs().Len() > 0 {
		key = nonSelfClosedConstraintProxyKey

		if !placeholderMeetsConstraints(open, map[types.Type]bool{}) {
			key = nonSelfSpelledConstraintProxyKey
		}

		interfaceFullName = convertToCSTypeName(v.getFullyQualifiedTypeName(v.placeholderProxyConstraint(elemNamed, open), false))
		interfaceFullName = strings.ReplaceAll(interfaceFullName, proxyTypeParameterStandIn, proxyTypeParameterPlaceholder)
	} else if interfaceFullName = v.getFullyQualifiedTypeName(open, false); open.Obj().Pkg() != v.pkg {
		interfaceFullName = convertToCSFullTypeName(interfaceFullName)
	}

	packageLock.Lock()
	constraintProxies[key+elementRecord+"|"+interfaceFullName] = [3]string{elementRecord, interfaceFullName, proxyName}
	packageLock.Unlock()
	v.recordProxyPromotions(elementRecord, elemNamed, open)
}

// genericInterfaceReceiver is the instantiated generic interface whose method fun selects from an interface value, or nil.
func (v *Visitor) genericInterfaceReceiver(fun ast.Expr) *types.Named {
	selector, ok := ast.Unparen(fun).(*ast.SelectorExpr)

	if !ok {
		return nil
	}

	selection, ok := v.info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 {
		return nil
	}

	named, ok := types.Unalias(selection.Recv()).(*types.Named)

	if !ok || !types.IsInterface(named) {
		return nil
	}

	return genericInterfaceDeclaring(named, selection.Obj().(*types.Func).Origin())
}

// genericInterfaceDeclaring is the instantiated generic interface that writes method out: named itself, or one it embeds, whose
// type parameters are the ones the method's results name. It is nil where none does.
func genericInterfaceDeclaring(named *types.Named, method *types.Func) *types.Named {
	iface, ok := named.Origin().Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	for explicit := range iface.ExplicitMethods() {
		if explicit == method {
			if named.TypeArgs().Len() == 0 {
				return nil
			}

			return named
		}
	}

	for embedded := range named.Underlying().(*types.Interface).EmbeddedTypes() {
		if embed, ok := types.Unalias(embedded).(*types.Named); ok {
			if declaring := genericInterfaceDeclaring(embed, method); declaring != nil {
				return declaring
			}
		}
	}

	return nil
}

// proxiedResultCast casts a generic call's result back to the box wherever the callee returns a type parameter
// whose type argument rendered as a constraint proxy (self-referential or not): Go's static type of the call is the
// pointer, and the proxy's implicit conversion yields its own box, the same pointer. A single result is cast; a
// multi-value result is rebuilt element-wise through a switch expression, since C# lifts no user-defined conversion
// through a tuple-typed value. A discarded call is left alone: a cast is not a C# statement.
func (v *Visitor) proxiedResultCast(callExpr *ast.CallExpr, rendered string) string {
	if callExpr == v.resultDiscardedExpr {
		return rendered
	}

	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return rendered
	}

	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return rendered
	}

	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Results().Len() == 0 {
		return rendered
	}

	typeArgs := v.info.Instances[funIdent].TypeArgs
	proxiedAt := func(i int) (string, bool) { return v.constraintProxySigArg(funIdent, typeArgs, i) }

	// A method of a generic interface returns its T as the interface's type argument renders: `p.Double()` on a Keyed[*S],
	// with `type Keyed[T Keyed[T]] interface{ Double() T }`, is the proxy too.
	if iface := v.genericInterfaceReceiver(callExpr.Fun); iface != nil {
		typeArgs = iface.TypeArgs()
		proxiedAt = func(i int) (string, bool) { return v.constraintProxyArg(iface, i) }
	} else if signature.TypeParams() == nil {
		return rendered
	}

	if typeArgs == nil {
		return rendered
	}

	// The box type each proxied result position converts back to, by result index.
	casts := map[int]string{}

	for r := range signature.Results().Len() {
		typeParam, ok := signature.Results().At(r).Type().(*types.TypeParam)

		if !ok || typeParam.Index() >= typeArgs.Len() {
			continue
		}

		if _, proxied := proxiedAt(typeParam.Index()); proxied {
			casts[r] = v.getCSharpTypeName(typeArgs.At(typeParam.Index()))
		}
	}

	if len(casts) == 0 {
		return rendered
	}

	if signature.Results().Len() == 1 {
		return fmt.Sprintf("((%s)(%s))", casts[0], rendered)
	}

	value := TempVarMarker + "r"
	elements := make([]string, signature.Results().Len())

	for r := range elements {
		element := fmt.Sprintf("%s.Item%d", value, r+1)

		if cast, ok := casts[r]; ok {
			element = fmt.Sprintf("(%s)%s", cast, element)
		}

		elements[r] = element
	}

	return fmt.Sprintf("(%s switch { var %s => (%s) })", rendered, value, strings.Join(elements, ", "))
}
