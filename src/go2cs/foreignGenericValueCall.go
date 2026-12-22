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
// golib reads through the value adapter wherever the value's own type is asked for (%T, a type switch, ==), so the body
// answers as it does in Go while it only passes S values on. A body that names S itself can tell the two apart (a zero
// value `var s S`, `make([]S, n)`, an assertion to S), so such a call is left as it was (foreignValueBodyAgrees).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// foreignValuePositions is each type-parameter position of the foreign generic function a call names whose argument
// takes the interface form, with the constraint it converts to; nil when the call has none, or holds one it cannot carry.
func (v *Visitor) foreignValuePositions(fn *types.Func, instance types.Instance) map[int]types.Type {
	signature, ok := fn.Origin().Type().(*types.Signature)

	if !ok || signature.Recv() != nil || signature.TypeParams() == nil || fn.Pkg() == nil || v.pkg == nil || fn.Pkg().Path() == v.pkg.Path() {
		return nil
	}

	var positions map[int]types.Type

	for i := range min(signature.TypeParams().Len(), instance.TypeArgs.Len()) {
		typeParam, typeArg := signature.TypeParams().At(i), instance.TypeArgs.At(i)

		instantiated := shapeWitnessInstantiatedConstraint(typeParam, instance.TypeArgs)

		// A type whose own package implements the interface needs no adapter, and satisfies the clause as it is.
		if !shapeWitnessTakesValuePair(v.pkg, typeArg, instantiated) || shapeWitnessed(fn.Origin(), i) {
			continue
		}

		constraint, ok := types.Unalias(instantiated).(*types.Named)

		if !ok || constraint.Obj().Pkg() == nil || shapeWitnessSelfReferential(typeParam) {
			continue
		}

		iface, ok := constraint.Underlying().(*types.Interface)

		if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() || !v.methodSetConstraintNeeded(fn.Origin(), i) {
			continue
		}

		if !foreignValuePositionConverts(signature, typeParam) || !v.foreignValueBodyAgrees(fn.Origin(), i, constraint, map[methodSetNeedKey]bool{}) {
			continue
		}

		// So does one whose record this package has read.
		if probe := TempVarMarker + "probe"; !isAdapterWrap(v.convertToInterfaceType(constraint, typeArg, probe), probe) {
			continue
		}

		if positions == nil {
			positions = map[int]types.Type{}
		}

		positions[i] = constraint
	}

	return positions
}

// foreignValuePositionConverts reports whether every place the signature names the type parameter is one whose value
// converts by itself: a direct parameter or result, a variadic ...S, or a plain []S parameter, which projects
// element by element. A []S the callee may write or keep already took a witness from its own source (shapeWitnessSliceKept).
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

// foreignValueBodyAgrees reports whether fn's body answers the same for the interface as for the value: it never names
// the type parameter itself, has no zero value of it (a named result), and hands it on only to generics that agree too.
func (v *Visitor) foreignValueBodyAgrees(fn *types.Func, index int, constraint *types.Named, seen map[methodSetNeedKey]bool) bool {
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

	if results := fn.Type().(*types.Signature).Results(); results.Len() > 0 && results.At(0).Name() != "" {
		for i := range results.Len() {
			if typeMentionsTypeParam(results.At(i).Type(), typeParam, map[types.Type]bool{}) {
				return false
			}
		}
	}

	agrees := true

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)

		if !ok || !agrees {
			return agrees
		}

		if typeName, ok := info.Uses[ident].(*types.TypeName); ok && typeName.Type() == types.Type(typeParam) {
			agrees = false
			return false
		}

		instance, ok := info.Instances[ident]

		if !ok || instance.TypeArgs == nil {
			return true
		}

		for i := range instance.TypeArgs.Len() {
			arg := instance.TypeArgs.At(i)

			if !typeMentionsTypeParam(arg, typeParam, map[types.Type]bool{}) {
				continue
			}

			callee, isFunc := info.Uses[ident].(*types.Func)

			if !isFunc || types.Unalias(arg) != types.Type(typeParam) || shapeWitnessed(callee.Origin(), i) || !v.foreignValueBodyAgrees(callee.Origin(), i, constraint, seen) {
				agrees = false
				return false
			}

			inner, ok := callee.Origin().Type().(*types.Signature).TypeParams().At(i).Constraint().Underlying().(*types.Interface)

			if !ok || !types.Implements(constraint, inner) {
				agrees = false
				return false
			}
		}

		return true
	})

	return agrees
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

// foreignValueResultCast asserts each result of a proxied type parameter back to the value's own type. A discarded call
// is left alone.
func (v *Visitor) foreignValueResultCast(callExpr *ast.CallExpr, rendered string, signature *types.Signature, typeArgs *types.TypeList, positions map[int]types.Type) string {
	if callExpr == v.resultDiscardedExpr {
		return rendered
	}

	casts := map[int]string{}

	for r := range signature.Results().Len() {
		if typeParam, ok := types.Unalias(signature.Results().At(r).Type()).(*types.TypeParam); ok && positions[typeParam.Index()] != nil {
			casts[r] = fmt.Sprintf("._<%s>()", v.getCSharpTypeName(typeArgs.At(typeParam.Index())))
		}
	}

	if len(casts) == 0 {
		return rendered
	}

	if signature.Results().Len() == 1 {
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
