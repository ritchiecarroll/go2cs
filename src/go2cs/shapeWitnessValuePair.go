// shapeWitnessValuePair.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The VALUE type arguments whose C# type cannot implement a method-set constraint, `where S : Stringer` (CS0315, CS0311):
//
//   - a value type of another package (`show[S fmt.Stringer]` called with a time.Duration): a C# struct implements only
//     the interfaces its own assembly names, and time names none of its importers' ones. A type its package declares
//     beside the interface does implement it there (samePackageImplementsByValue), and selects nothing;
//   - a func type with methods (`run[S Server]` called with a HandlerFunc), whichever package declares it: it converts
//     to a C# delegate, which implements no interface.
//
// Such an instantiation selects the generic it names for a shape witness (shapeWitness.go), wherever its signature puts
// the type parameter. T stays the value's own C# type, so `any(x)`, %T, a map key and a []T keep Go's behavior, and the
// call names a value pair witness, whose static members call the type's own methods:
//
//	show<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>(time.Second)
//	internal readonly partial struct timeꓸDurationᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<time_package.Duration> { … }
//
// A pointer type argument alone never selects a direct parameter: the constraint proxy carries it there, as before.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// shapeWitnessTakesValuePair reports whether a type argument is a VALUE whose C# type cannot implement the constraint of
// package pkg's generic nominally (see the file comment); a nil constraint is one the caller does not know. An external
// test package names its production package's types in the assembly that records them, so they are its own here.
func shapeWitnessTakesValuePair(pkg *types.Package, arg, constraint types.Type) bool {
	named, ok := types.Unalias(arg).(*types.Named)

	if !ok || pkg == nil || named.Obj().Pkg() == nil || types.IsInterface(named) {
		return false
	}

	if _, isFunc := named.Underlying().(*types.Signature); isFunc {
		return true
	}

	if iface, ok := types.Unalias(constraint).(*types.Named); ok && samePackageImplementsByValue(named, iface) {
		return false
	}

	declaring := named.Obj().Pkg().Path()

	return declaring != pkg.Path() && declaring+"_test" != pkg.Path()
}

// shapeWitnessValueDemand is each type-parameter position of the package's own generics that an instantiation in files
// binds to a value no C# clause admits (shapeWitnessTakesValuePair), by the generic's origin.
func shapeWitnessValueDemand(pkg *packages.Package, files []*ast.File) map[types.Object]map[int]bool {
	demand := map[types.Object]map[int]bool{}

	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)

			if !ok {
				return true
			}

			instance, ok := pkg.TypesInfo.Instances[ident]

			if !ok || instance.TypeArgs == nil {
				return true
			}

			origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

			if origin == nil || origin.Pkg() == nil || origin.Pkg().Path() != pkg.Types.Path() {
				return true
			}

			typeParams := shapeWitnessTypeParams(origin)

			for i := range min(instance.TypeArgs.Len(), typeParams.Len()) {
				if !shapeWitnessTakesValuePair(pkg.Types, instance.TypeArgs.At(i), shapeWitnessInstantiatedConstraint(typeParams.At(i), instance.TypeArgs)) {
					continue
				}

				if demand[origin] == nil {
					demand[origin] = map[int]bool{}
				}

				demand[origin][i] = true
			}

			return true
		})
	}

	return demand
}

// shapeWitnessTypeParams is the type parameters a generic function or type declares; nil for any other object.
func shapeWitnessTypeParams(origin types.Object) *types.TypeParamList {
	switch declared := origin.Type().(type) {
	case *types.Signature:
		return declared.TypeParams()
	case *types.Named:
		return declared.TypeParams()
	case *types.Alias:
		return declared.TypeParams()
	}

	return nil
}

// shapeWitnessValueConstraint reports whether the constraint is one a value pair witness carries: a method set, of this
// package or another, inline (`interface{ String() string }`) or naming the type parameter itself (`Equaler[T]`). The
// self-referential shapes shapeWitnessConstraint leaves to the self proxy are a pointer's; a value has no proxy.
func shapeWitnessValueConstraint(tp *types.TypeParam) bool {
	named := shapeWitnessNamedConstraint(tp)

	if named == nil || named.Obj().Pkg() == nil {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	return ok && iface.NumMethods() > 0 && isMethodSetBeyondComparable(iface)
}

// registerShapeWitnessValueConstraint names an inline method-set constraint by the lift it will take, as
// registerShapeWitnessInlineConstraint names the pointer-method idiom's.
func (v *Visitor) registerShapeWitnessValueConstraint(tp *types.TypeParam, predicted string) {
	iface, isInterface := tp.Constraint().(*types.Interface)

	if !isInterface || iface.NumMethods() == 0 || predicted == "" || shapeWitnessInlineConstraints[tp] != nil {
		return
	}

	if len(liftCapturedTypeParams(iface)) > 0 {
		v.registerShapeWitnessInlineLift(tp, iface, predicted)
		return
	}

	shapeWitnessInlineConstraints[tp] = types.NewNamed(types.NewTypeName(token.NoPos, tp.Obj().Pkg(), predicted, nil), iface, nil)
	shapeWitnessPredictedLifts[iface] = predicted
}

// shapeWitnessValuePairArg is shapeWitnessArg for a value that takes a pair witness this package declares: the pair's
// name, or "" with the reason it cannot be placed. The pair calls E's value methods as extensions, so E needs no nominal
// C# implementation. A generic E's pair is generic over E's own type parameters, one declaration for every instance:
// `PipeᴠdoesΔshape<nint>` serves Pipe[int] under does[int].
func (v *Visitor) shapeWitnessValuePairArg(x, iface *types.Named, ifaceType *types.Interface, render bool, form shapeWitnessForm) (string, string) {
	if x.Obj().Pkg() == nil || !shapeWitnessNameable(x.Obj(), v.pkg) {
		return "", fmt.Sprintf("the value type %s is not a named type this package can name", x)
	}

	if !types.Implements(x, ifaceType) {
		return "", fmt.Sprintf("only *%s implements %s, so its value has no witness", x.Obj().Name(), iface.Obj().Name())
	}

	elem, constraint, ok := shapeWitnessValuePairOrigin(x, iface)

	if !ok {
		return "", fmt.Sprintf("the methods of the value type %s do not determine the type arguments of the constraint %s, so no one pair witness serves it", x.Obj().Name(), iface.Obj().Name())
	}

	if elem.TypeArgs().Len() > 0 {
		if decl := shapeWitnessDeclFor(elem.Origin().Obj()); decl != nil && decl.carrier {
			return "", fmt.Sprintf("the generic value type %s carries a witness of its own, which a pair witness over it does not name", x.Obj().Name())
		}
	}

	key := shapeWitnessPairKey{elem: ValueAdapterInfix + shapeWitnessElemName(x.Obj(), v.pkg), iface: iface.Origin().Obj()}

	if owner, claimed := shapeWitnessPairOwners[key]; claimed && owner != x.Origin().Obj() {
		return "", fmt.Sprintf("the value type %s would share its pair witness with %s.%s", x, owner.Pkg().Path(), owner.Name())
	}

	shapeWitnessPairOwners[key] = x.Origin().Obj()

	if !render {
		return ValueAdapterInfix, ""
	}

	name := fmt.Sprintf("%s%s%s%s", shapeWitnessElemName(x.Obj(), v.pkg), ValueAdapterInfix, strings.TrimPrefix(v.shapeWitnessBaseName(iface), "Δ"), ShapeWitnessSuffix)
	v.recordShapeWitnessInterface(iface)

	// Files convert sequentially (processConversion), and this may run inside a type rendering a caller does under
	// packageLock, so the record takes no lock of its own.
	if _, recorded := shapeWitnessPairs[name]; !recorded {
		pair := shapeWitnessPair{name: name, elem: elem, pointer: false, iface: constraint}

		if elem.TypeArgs().Len() > 0 {
			typeParams, clauses := v.getGenericDefinition(elem.Origin())
			pair.name += typeParams
			pair.clauses = strings.Join(strings.Fields(clauses), " ")
		}

		shapeWitnessPairs[name] = v.shapeWitnessPairDecl(pair)
	}

	if x.TypeArgs().Len() == 0 {
		return name, ""
	}

	args := make([]string, x.TypeArgs().Len())

	for i := range args {
		args[i] = v.shapeWitnessValuePairTypeArg(x.TypeArgs().At(i), form)
	}

	if form != shapeWitnessCSharp {
		return name + "[" + strings.Join(args, ", ") + "]", ""
	}

	return name + "<" + strings.Join(args, ", ") + ">", ""
}

// shapeWitnessValuePairTypeArg spells one type argument of a generic value pair in the form its site renders.
func (v *Visitor) shapeWitnessValuePairTypeArg(arg types.Type, form shapeWitnessForm) string {
	if form == shapeWitnessCSharp {
		return v.getCSharpTypeName(arg)
	}

	return v.shapeWitnessFormType(arg, form)
}

// shapeWitnessValuePairOrigin is what one value pair declares: E at its own type parameters (E itself, when it is not
// generic) and the constraint instance E's methods satisfy there, so the declaration serves every instance of E. A
// generic constraint's type arguments are read from E's own method signatures (`func (Pipe[T]) Do(T) T` satisfies
// does[T]); ok is false where a type argument appears in none, or the reading does not give back iface at x.
func shapeWitnessValuePairOrigin(x, iface *types.Named) (*types.Named, *types.Named, bool) {
	elem := x

	if x.TypeArgs().Len() > 0 {
		origin := x.Origin()
		args := make([]types.Type, origin.TypeParams().Len())

		for i := range args {
			args[i] = origin.TypeParams().At(i)
		}

		instance, err := types.Instantiate(nil, origin, args, false)

		if err != nil {
			return nil, nil, false
		}

		elem = instance.(*types.Named)
	}

	if iface.TypeArgs().Len() == 0 {
		return elem, iface, true
	}

	origin := iface.Origin()
	bound := make([]types.Type, origin.TypeParams().Len())
	methods := origin.Underlying().(*types.Interface)

	for i := range methods.NumMethods() {
		method := methods.Method(i)
		object, _, _ := types.LookupFieldOrMethod(elem, false, method.Pkg(), method.Name())
		implementation, isMethod := object.(*types.Func)

		if !isMethod || !bindInterfaceTypeArgs(method.Type(), implementation.Type(), origin.TypeParams(), bound) {
			return nil, nil, false
		}
	}

	for _, arg := range bound {
		if arg == nil {
			return nil, nil, false
		}
	}

	instance, err := types.Instantiate(nil, origin, bound, false)

	if err != nil {
		return nil, nil, false
	}

	constraint := instance.(*types.Named)

	if x.TypeArgs().Len() == 0 {
		return elem, constraint, types.Identical(constraint, iface)
	}

	return elem, constraint, types.Identical(shapeWitnessSubstituted(constraint, x.TypeArgs()), iface)
}

// bindInterfaceTypeArgs matches an interface's own spelling of a method signature against its implementation's, and
// records what each of the interface's type parameters stands for there. A mismatch is false: the caller has already
// checked the implementation, so the two differ only at those parameters.
func bindInterfaceTypeArgs(pattern, actual types.Type, params *types.TypeParamList, bound []types.Type) bool {
	pattern, actual = types.Unalias(pattern), types.Unalias(actual)

	if param, ok := pattern.(*types.TypeParam); ok {
		for i := range params.Len() {
			if params.At(i) != param {
				continue
			}

			if bound[i] == nil {
				bound[i] = actual
				return true
			}

			return types.Identical(bound[i], actual)
		}
	}

	switch pattern := pattern.(type) {
	case *types.Signature:
		other, ok := actual.(*types.Signature)

		return ok && pattern.Variadic() == other.Variadic() && bindInterfaceTypeArgs(pattern.Params(), other.Params(), params, bound) &&
			bindInterfaceTypeArgs(pattern.Results(), other.Results(), params, bound)
	case *types.Tuple:
		other, ok := actual.(*types.Tuple)

		if !ok || pattern.Len() != other.Len() {
			return false
		}

		for i := range pattern.Len() {
			if !bindInterfaceTypeArgs(pattern.At(i).Type(), other.At(i).Type(), params, bound) {
				return false
			}
		}

		return true
	case *types.Pointer:
		other, ok := actual.(*types.Pointer)
		return ok && bindInterfaceTypeArgs(pattern.Elem(), other.Elem(), params, bound)
	case *types.Slice:
		other, ok := actual.(*types.Slice)
		return ok && bindInterfaceTypeArgs(pattern.Elem(), other.Elem(), params, bound)
	case *types.Array:
		other, ok := actual.(*types.Array)
		return ok && pattern.Len() == other.Len() && bindInterfaceTypeArgs(pattern.Elem(), other.Elem(), params, bound)
	case *types.Chan:
		other, ok := actual.(*types.Chan)
		return ok && pattern.Dir() == other.Dir() && bindInterfaceTypeArgs(pattern.Elem(), other.Elem(), params, bound)
	case *types.Map:
		other, ok := actual.(*types.Map)
		return ok && bindInterfaceTypeArgs(pattern.Key(), other.Key(), params, bound) && bindInterfaceTypeArgs(pattern.Elem(), other.Elem(), params, bound)
	case *types.Named:
		other, ok := actual.(*types.Named)

		if !ok || pattern.Origin() != other.Origin() || pattern.TypeArgs().Len() != other.TypeArgs().Len() {
			return false
		}

		for i := range pattern.TypeArgs().Len() {
			if !bindInterfaceTypeArgs(pattern.TypeArgs().At(i), other.TypeArgs().At(i), params, bound) {
				return false
			}
		}

		return true
	}

	return types.Identical(pattern, actual)
}
