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
// A package that is not a program names the constraint's own dynamic witness for a value of another package instead: an
// importer of both packages names that one too, so a generic type over the value is one C# type in both.
//
// A pointer type argument alone selects no direct parameter: the constraint proxy carries it there, as before. Under a
// constraint with a type parameter that no method names no one proxy can, and the pointer selects as well
// (shapeWitnessUnsettledPointer).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// shapeWitnessTakesValuePair reports whether a type argument is a VALUE whose C# type cannot implement the constraint of
// package pkg's generic nominally (see the file comment); a nil constraint is one the caller does not know. An external
// test package names its production package's types in the assembly that records them, so they are its own here; where a
// module's suite refers to the package instead (suiteRefersToModule), they are another package's like any other.
func shapeWitnessTakesValuePair(pkg *types.Package, arg, constraint types.Type) bool {
	named, ok := types.Unalias(arg).(*types.Named)

	if !ok || pkg == nil || named.Obj().Pkg() == nil || types.IsInterface(named) {
		return false
	}

	if _, isFunc := named.Underlying().(*types.Signature); isFunc {
		return true
	}

	// A package records its values as implementations of its named interfaces, and of none that only an alias names.
	if iface, ok := types.Unalias(constraint).(*types.Named); ok && !iface.Obj().IsAlias() && samePackageImplementsByValue(named, iface) {
		return false
	}

	declaring := named.Obj().Pkg().Path()

	return declaring != pkg.Path() && (suiteRefersToModule || declaring != testedPackagePath(pkg))
}

// shapeWitnessMeetsByMethods reports whether a type argument is a named interface that has the methods of the constraint without
// being it or embedding it, `errsink.Interface` for `proxysink.Backend[error]`: C# finds no implementation there (CS0311). It
// takes the constraint's dynamic witness (shapeWitnessStructuralInterface).
func shapeWitnessMeetsByMethods(arg, constraint types.Type) bool {
	named, ok := types.Unalias(arg).(*types.Named)

	if !ok || !types.IsInterface(named) {
		return false
	}

	if methods, ok := constraint.Underlying().(*types.Interface); !ok || methods.NumMethods() == 0 {
		return false
	}

	// A constraint written in place, before its lift is registered, is no interface the argument can name.
	iface, ok := types.Unalias(constraint).(*types.Named)

	return !ok || !types.Identical(named, iface) && !shapeWitnessEmbeds(named, iface)
}

// shapeWitnessBeyondFirstChoice reports whether a type argument is a generic value type that meets a generic constraint at other
// type arguments than its C# struct implements it at: with `type Marker[U any] interface{ Name() string }`, a Far[bool] is a
// Marker[bool] and a Marker[string], and `struct Far<E>` can implement one of them (CS0695; takesFirstInterfaceChoice). It takes
// the constraint's dynamic witness. So does a type with no parameters where the constraint is over one of the function that is
// being converted: a `plain` is a Marker[T] for every T, and no struct implements them all.
func shapeWitnessBeyondFirstChoice(arg, constraint types.Type) bool {
	named, ok := types.Unalias(arg).(*types.Named)

	if !ok || types.IsInterface(named) || constraint == nil {
		return false
	}

	if named.TypeArgs().Len() == 0 && named.Obj().Pkg() != nil && named.Obj().Parent() == named.Obj().Pkg().Scope() {
		return typeContainsTypeParams(constraint) && shapeWitnessUnnamedParameter(constraint)
	}

	return !takesFirstInterfaceChoice(named, constraint)
}

// shapeWitnessUnsettledPointer reports whether a type argument is a pointer under a generic constraint with a type parameter
// that none of its methods names: `type Marker[U any] interface{ Name() string }` holds for a *item at every U, and one proxy
// class cannot stand for every instantiation. The pointer takes the constraint's dynamic witness.
func shapeWitnessUnsettledPointer(arg, constraint types.Type) bool {
	pointer, isPointer := types.Unalias(arg).(*types.Pointer)

	if !isPointer || !shapeWitnessUnnamedParameter(constraint) {
		return false
	}

	elem, isNamed := types.Unalias(pointer.Elem()).(*types.Named)

	if !isNamed {
		return false
	}

	open, _ := shapeWitnessOpenConstraint(elem, types.Unalias(constraint).(*types.Named))

	return open == nil
}

// shapeWitnessUnnamedParameter reports whether a constraint is an instance of a generic interface with methods, and with a type
// parameter that none of them names.
func shapeWitnessUnnamedParameter(constraint types.Type) bool {
	iface, isNamed := types.Unalias(constraint).(*types.Named)

	if !isNamed || iface.TypeArgs().Len() == 0 {
		return false
	}

	origin, isInterface := iface.Origin().Underlying().(*types.Interface)

	if !isInterface || !isMethodSetBeyondComparable(origin) || origin.NumMethods() == 0 {
		return false
	}

	for tp := range iface.Origin().TypeParams().TypeParams() {
		named := false

		for method := range origin.Methods() {
			named = named || typeMentionsTypeParam(method.Type(), tp, map[types.Type]bool{})
		}

		if !named {
			return true
		}
	}

	return false
}

// shapeWitnessNoClauseAdmits reports whether a type argument is a value, or an interface, that Go admits under the constraint of
// package pkg's generic origin, at its type parameter typeParam, and no C# clause does. An interface that origin reaches as the
// result of a `func() H` alone has its projection (funcResultProjection) and needs no witness.
func shapeWitnessNoClauseAdmits(pkg *types.Package, origin types.Object, typeParam *types.TypeParam, arg, constraint types.Type) bool {
	// Nothing records that the lift of a struct without a name implements an interface. An interface without one is a C#
	// interface of its own, which a constraint with a name is no base of, but for the alias that is the constraint itself.
	switch types.Unalias(arg).(type) {
	case *types.Struct:
		return true
	case *types.Interface:
		named, ok := types.Unalias(constraint).(*types.Named)
		view := shapeWitnessAliasView(arg)

		return ok && (view == nil || !types.Identical(view, named))
	}

	if shapeWitnessTakesValuePair(pkg, arg, constraint) || shapeWitnessBeyondFirstChoice(arg, constraint) || shapeWitnessUnsettledPointer(arg, constraint) {
		return true
	}

	if fn, ok := origin.(*types.Func); ok && reachedAsFuncResultOnly(fn.Signature(), typeParam) {
		return false
	}

	return shapeWitnessMeetsByMethods(arg, constraint)
}

// shapeWitnessHandoverDemand adds to demand both ends of each hand-over of a type parameter that no C# clause admits, and is
// the generics it added: `list[E Wide](xs []E)` calling `join(xs)`, `join[S Named](xs []S)`, where Wide spells Named's
// method and does not embed Named. Go compares the methods, and C# asks for the interface (CS0314), whatever the type
// argument is. Where one constraint leads to the other by its C# bases, both keep their clauses. A test file demands nothing of
// production, whose C# is compiled already.
func shapeWitnessHandoverDemand(pkg *packages.Package, files []*ast.File, demand map[types.Object]map[int]bool) map[types.Object]bool {
	added := map[types.Object]bool{}

	isTestFile := func(pos token.Pos) bool {
		return pkg.Fset != nil && strings.HasSuffix(pkg.Fset.Position(pos).Filename, "_test.go")
	}

	add := func(origin types.Object, i int) {
		if demand[origin] == nil {
			demand[origin] = map[int]bool{}
		}

		demand[origin][i] = true
		added[origin] = true
	}

	for _, file := range files {
		for _, decl := range file.Decls {
			for _, scope := range shapeWitnessClosureScopes(pkg, decl) {
				ast.Inspect(scope.node, func(n ast.Node) bool {
					ident, ok := n.(*ast.Ident)

					if !ok {
						return true
					}

					instance, ok := pkg.TypesInfo.Instances[ident]
					origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

					if !ok || instance.TypeArgs == nil || origin == nil || origin.Pkg() == nil || origin.Pkg().Path() != pkg.Types.Path() {
						return true
					}

					if isTestFile(ident.Pos()) && !(isTestFile(origin.Pos()) && isTestFile(scope.owner.Pos())) {
						return true
					}

					typeParams := shapeWitnessTypeParams(origin)

					for i := range min(instance.TypeArgs.Len(), typeParams.Len()) {
						tp, isTypeParam := types.Unalias(instance.TypeArgs.At(i)).(*types.TypeParam)

						if !isTypeParam {
							continue
						}

						at := slices.Index(scope.own, tp)

						// A type names itself over its own parameter in each method's receiver, and a function in a call of its own.
						if at < 0 || at == i && origin == scope.owner || !shapeWitnessHandoverUnbased(tp, typeParams.At(i), instance.TypeArgs) {
							continue
						}

						add(origin, i)
						add(scope.owner, at)
					}

					return true
				})
			}
		}
	}

	return added
}

// shapeWitnessHandoverUnbased reports whether from's constraint does not lead to to's by its C# bases, to's in the
// instantiation's type arguments. Both are plain method sets, and each has a name for its witness.
func shapeWitnessHandoverUnbased(from, to *types.TypeParam, typeArgs *types.TypeList) bool {
	// Read before a constraint written in place has its lift registered, so by its methods alone. The selection asks the rest.
	for _, tp := range []*types.TypeParam{from, to} {
		if iface, ok := tp.Constraint().Underlying().(*types.Interface); !ok || iface.NumMethods() == 0 || !isMethodSetBeyondComparable(iface) {
			return false
		}
	}

	target := shapeWitnessInstantiatedConstraint(to, typeArgs)

	// One written in place is a C# interface of its own, also where another is spelled the same.
	if _, inPlace := to.Constraint().(*types.Interface); inPlace {
		return true
	}

	// The C# interface behind an alias of one without a name can be another package's, which Go calls the same type, and which
	// has other bases (importedIdenticalInterfaceLift). So only the alias itself is known to lead to it.
	if view := shapeWitnessAliasView(from.Constraint()); view != nil {
		required, isNamed := target.(*types.Named)

		return !isNamed || !types.Identical(view, required)
	}

	if view, ok := target.(*types.Named); ok && view.Obj().IsAlias() {
		target = to.Constraint()
	}

	return !interfaceHasCSBase(from.Constraint(), target, 0)
}

// shapeWitnessValueDemand is each type-parameter position of the package's own generics that an instantiation in files
// binds to a value no C# clause admits (shapeWitnessNoClauseAdmits), by the generic's origin.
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
				if !shapeWitnessNoClauseAdmits(pkg.Types, origin, typeParams.At(i), instance.TypeArgs.At(i), shapeWitnessInstantiatedConstraint(typeParams.At(i), instance.TypeArgs)) {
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

// shapeWitnessValuePairArg is shapeWitnessArg for a value that takes a pair witness this package declares: the pair's
// name, or "" with the reason it cannot be placed. The pair calls E's value methods as extensions, so E needs no nominal
// C# implementation. A generic E's pair is generic over E's own type parameters, one declaration for every instance:
// `PipeᴠdoesΔshape<nint>` serves Pipe[int] under does[int]. home is the package whose witness interface it implements where
// that is neither this one nor the constraint's own (`HandlerFuncᴠlibꓸapiꓸServerΔshape`), else nil.
func (v *Visitor) shapeWitnessValuePairArg(x, iface *types.Named, ifaceType *types.Interface, home *types.Package, render bool, form shapeWitnessForm) (string, string) {
	if x.Obj().Pkg() == nil || !shapeWitnessNameable(x.Obj(), v.pkg) {
		return "", fmt.Sprintf("the value type %s is not a named type this package can name", x)
	}

	if !shapeWitnessImplements(x, ifaceType) {
		return "", fmt.Sprintf("only *%s implements %s, so its value has no witness", x.Obj().Name(), iface.Obj().Name())
	}

	elem, constraint, open, ok := shapeWitnessValuePairOrigin(x, iface)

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

	ifaceName := strings.TrimPrefix(v.shapeWitnessBaseName(iface), "Δ")

	if (iface.Obj().Pkg() == nil || iface.Obj().Pkg().Path() != v.pkg.Path()) && !v.shapeWitnessMintsInterface(iface) || home != nil {
		ifaceName = shapeWitnessElemName(iface.Origin().Obj(), v.pkg)
	}

	if home != nil {
		ifaceName = getSanitizedIdentifier(home.Name()) + TypeAliasDot + ifaceName
	}

	name := fmt.Sprintf("%s%s%s%s", shapeWitnessElemName(x.Obj(), v.pkg), ValueAdapterInfix, removeLeadingSanitizationMarker(ifaceName), ShapeWitnessSuffix)
	v.recordShapeWitnessInterface(iface)

	// Files convert sequentially (processConversion), and this may run inside a type rendering a caller does under
	// packageLock, so the record takes no lock of its own.
	if _, recorded := shapeWitnessPairs[name]; !recorded && !v.shapeWitnessProductionDeclares(name, x.Obj(), iface.Obj()) {
		shapeWitnessPairs[name] = v.shapeWitnessPairDecl(shapeWitnessPair{name: name, elem: elem, pointer: false, iface: constraint, home: home, open: open})
	}

	var own []types.Type

	for i := range iface.TypeArgs().Len() {
		if tp, isTypeParam := constraint.TypeArgs().At(i).(*types.TypeParam); isTypeParam && slices.Contains(open, tp) {
			own = append(own, iface.TypeArgs().At(i))
		}
	}

	return v.shapeWitnessOwnQualifier(name, form) + name + v.shapeWitnessPairArgs(x, form, own...), ""
}

// shapeWitnessValuePairOrigin is what one value pair declares: E at its own type parameters (E itself, when it is not
// generic) and the constraint instance E's methods satisfy there, so the declaration serves every instance of E. A
// generic constraint's type arguments are read from E's own method signatures (`func (Pipe[T]) Do(T) T` satisfies
// does[T]). One that no method of the constraint names (`type Marker[U any] interface{ Name() string }`) holds at every type:
// the pair takes a type parameter of its own for it, in open. ok is false where the reading does not give back iface at x.
func shapeWitnessValuePairOrigin(x, iface *types.Named) (elem, constraint *types.Named, open []*types.TypeParam, ok bool) {
	elem = overOwnTypeParams(x)

	if iface.TypeArgs().Len() == 0 {
		return elem, iface, nil, true
	}

	origin := iface.Origin()
	bound := make([]types.Type, origin.TypeParams().Len())
	methods := origin.Underlying().(*types.Interface)

	for i := range methods.NumMethods() {
		method := methods.Method(i)
		object, _, _ := types.LookupFieldOrMethod(elem, false, method.Pkg(), method.Name())
		implementation, isMethod := object.(*types.Func)

		if !isMethod || !unifyTypeParams(method.Type(), implementation.Type(), origin.TypeParams(), bound) {
			return nil, nil, nil, false
		}
	}

	for i, arg := range bound {
		if arg != nil {
			continue
		}

		param := origin.TypeParams().At(i)

		// Two type parameters of one name would be one in C#.
		for own := range elem.Origin().TypeParams().TypeParams() {
			if own.Obj().Name() == param.Obj().Name() {
				param = types.NewTypeParam(types.NewTypeName(param.Obj().Pos(), param.Obj().Pkg(), param.Obj().Name()+"Δ"+iface.Obj().Name(), nil), param.Constraint())
				break
			}
		}

		bound[i] = param
		open = append(open, param)
	}

	instance, err := types.Instantiate(nil, origin, bound, false)

	if err != nil {
		return nil, nil, nil, false
	}

	constraint = instance.(*types.Named)
	settled := constraint

	if x.TypeArgs().Len() > 0 {
		settled = shapeWitnessSubstituted(constraint, x.TypeArgs())
	}

	for i, arg := range bound {
		if tp, isTypeParam := arg.(*types.TypeParam); isTypeParam && slices.Contains(open, tp) {
			continue
		}

		if !types.Identical(settled.TypeArgs().At(i), iface.TypeArgs().At(i)) {
			return nil, nil, nil, false
		}
	}

	return elem, constraint, open, true
}
