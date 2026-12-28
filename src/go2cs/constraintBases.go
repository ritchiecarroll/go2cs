// constraintBases.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A type parameter handed to a generic function or type whose constraint asks for some of its methods:
//
//	type Num interface { ~int | ~float64; String() string }
//	func show[T fmt.Stringer](t T) string
//	func sum[T Num](xs ...T) string { …; return show(t) }
//
// Go looks at the methods. C# checks `where T : fmt.Stringer` against the interfaces that Num names, and Num names none (CS0314).
// So a constraint of this package inherits each interface that one of its type parameters is handed to:
//
//	partial interface Num<ΔT> : fmt.Stringer { new @string String(); }
//
// It keeps its own members, declared `new`: every lookup on it finds what it found before, and an implementer fills both with the
// one method. A constraint that names the wanted one, or embeds it, needs nothing.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// constraintDemand is one constraint of this package and an interface that a type parameter under it is handed to. Each is a named
// interface, or one written in place at the generic it constrains.
type constraintDemand struct {
	constraint, base types.Type
	foreignName      string     // the C# name of a base written in place in another package
	alias            types.Type // the alias that names an interface written in place, `type Shower = interface{ Show() string }`
}

// liftedConstraint is the constraint whose C# interface stands for one: equal ones written in place have the lift of the
// first (equalInlineConstraints.go).
func liftedConstraint(constraint types.Type) types.Type {
	if iface, inPlace := constraint.(*types.Interface); inPlace {
		if first, equal := equalInlineConstraints[iface]; equal {
			return first
		}
	}

	return constraint
}

// sameConstraint reports whether two constraints, each as liftedConstraint gives it, are one C# interface.
func sameConstraint(a, b types.Type) bool {
	if _, inPlace := a.(*types.Interface); inPlace {
		return a == b
	}

	return types.Identical(a, b)
}

// packageConstraintDemands are the demands of the package being converted (prepareConstraintDemands).
var packageConstraintDemands []constraintDemand

// prepareConstraintDemands collects them from the package's instantiations, once the shape witnesses are chosen. Where two
// constraints are each handed to the other, the first demand alone is kept: C# refuses a cycle of bases.
func prepareConstraintDemands(pkg *packages.Package) {
	packageConstraintDemands = nil

	if pkg == nil || pkg.TypesInfo == nil {
		return
	}

	v := newGenericRouteVisitor(pkg)
	idents := make([]*ast.Ident, 0, len(v.info.Instances))

	for ident := range v.info.Instances {
		idents = append(idents, ident)
	}

	slices.SortFunc(idents, func(a, b *ast.Ident) int {
		if positionLess(pkg.Fset.Position(a.Pos()), pkg.Fset.Position(b.Pos())) {
			return -1
		}

		return 1
	})

	for _, ident := range idents {
		instance, origin := v.info.Instances[ident], shapeWitnessOrigin(v.info, ident)
		typeParams := genericTypeParams(origin, instance.Type)

		if typeParams == nil || instance.TypeArgs == nil {
			continue
		}

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			if demand, ok := v.constraintDemandOf(origin, i, typeParams.At(i), instance.TypeArgs.At(i)); ok {
				addConstraintDemand(demand)
			}
		}
	}
}

// constraintDemandOf is what the i-th type argument of an instantiation of origin asks of its own constraint, if anything.
func (v *Visitor) constraintDemandOf(origin types.Object, i int, param *types.TypeParam, typeArg types.Type) (demand constraintDemand, ok bool) {
	arg, isParam := types.Unalias(typeArg).(*types.TypeParam)
	base := types.Unalias(param.Constraint())
	baseNamed, _ := base.(*types.Named)

	if !isParam || shapeWitnessed(origin, i) || baseNamed != nil && baseNamed.TypeArgs().Len() > 0 {
		return demand, false
	}

	wanted, isInterface := base.Underlying().(*types.Interface)
	constraint, _ := arg.Constraint().Underlying().(*types.Interface)

	if !isInterface || wanted.NumMethods() == 0 || len(liftCapturedTypeParams(base)) > 0 || constraint == nil || constraint.NumMethods() == 0 {
		return demand, false
	}

	// One with types beside its methods is an interface over its implementer in C#, `Ord<ΔT>`, which only another such has.
	if constraintInterfaceTakesImplementer(base) && !constraintInterfaceTakesImplementer(arg.Constraint()) {
		return demand, false
	}

	// A function of another package under a plain method set is called at the interface itself (foreignGenericValueCall.go).
	if fn, isFunc := origin.(*types.Func); isFunc && (!v.methodSetConstraintNeeded(fn, i) || fn.Pkg() != v.pkg && !constraintInterfaceTakesImplementer(base)) {
		return demand, false
	}

	if named, isNamed := types.Unalias(arg.Constraint()).(*types.Named); isNamed {
		if named.Obj().Pkg() != v.pkg || types.Identical(named, base) || baseNamed != nil && shapeWitnessEmbeds(named, baseNamed) {
			return demand, false
		}
	} else if baseNamed != nil && interfaceEmbeds(constraint, baseNamed) {
		return demand, false
	}

	// Under an alias of an interface written in place, the embed names it by the alias too.
	if baseNamed == nil && interfaceEmbedsInPlace(constraint, base) {
		return demand, false
	}

	demand = constraintDemand{constraint: liftedConstraint(types.Unalias(arg.Constraint())), base: liftedConstraint(base)}

	if _, isAlias := param.Constraint().(*types.Alias); isAlias && baseNamed == nil {
		demand.alias = param.Constraint()
	} else if baseNamed == nil && param.Obj().Pkg() != v.pkg {
		if _, demand.foreignName = v.importedInlineConstraintLift(param); demand.foreignName == "" {
			return demand, false
		}
	}

	return demand, types.Implements(arg, wanted)
}

// interfaceEmbeds reports whether an interface embeds base, directly or through another one.
func interfaceEmbeds(iface *types.Interface, base *types.Named) bool {
	for embedded := range iface.EmbeddedTypes() {
		if named, isNamed := types.Unalias(embedded).(*types.Named); isNamed && (types.Identical(named, base) || shapeWitnessEmbeds(named, base)) {
			return true
		}
	}

	return false
}

// interfaceEmbedsInPlace reports whether an interface embeds one that is written in place and has a name by an alias, directly or
// through another interface. Two aliases of equal interfaces are one C# interface.
func interfaceEmbedsInPlace(iface *types.Interface, base types.Type) bool {
	for embedded := range iface.EmbeddedTypes() {
		_, isAlias := embedded.(*types.Alias)
		under, isInterface := embedded.Underlying().(*types.Interface)

		if isAlias && types.Identical(embedded, base) || isInterface && interfaceEmbedsInPlace(under, base) {
			return true
		}
	}

	return false
}

// addConstraintDemand keeps a demand unless it is known, or would close a cycle of bases.
func addConstraintDemand(demand constraintDemand) {
	var reaches func(from types.Type) bool

	reaches = func(from types.Type) bool {
		if sameConstraint(from, demand.constraint) {
			return true
		}

		for _, known := range packageConstraintDemands {
			if sameConstraint(known.constraint, from) && reaches(known.base) {
				return true
			}
		}

		return false
	}

	for _, known := range packageConstraintDemands {
		if sameConstraint(known.base, demand.base) && sameConstraint(known.constraint, demand.constraint) {
			return
		}
	}

	if !reaches(demand.base) {
		packageConstraintDemands = append(packageConstraintDemands, demand)
	}
}

// collectConstraintDemandTypes makes such a base public where the constraint that inherits it is: C# refuses a base less
// accessible than its interface (CS0061).
func collectConstraintDemandTypes() {
	for _, demand := range packageConstraintDemands {
		public := packagePublicizedLiftedTypes[demand.constraint]

		if named, isNamed := demand.constraint.(*types.Named); isNamed {
			public = shapeWitnessAccess(named.Obj()) == "public"
		}

		if !public {
			continue
		}

		if named, isNamed := demand.base.(*types.Named); !isNamed {
			packagePublicizedLiftedTypes[demand.base] = true
		} else if !named.Obj().Exported() {
			packagePublicizedTypes[named.Obj()] = true
		}
	}
}

// demandedConstraintBases are the interfaces that the declaration of interfaceType inherits because its type parameters are
// handed to them. identType is the named type that it declares, if any.
func (v *Visitor) demandedConstraintBases(interfaceType *ast.InterfaceType, identType types.Type) []constraintDemand {
	var declared types.Type = v.info.TypeOf(interfaceType)

	if named, isNamed := types.Unalias(identType).(*types.Named); isNamed && types.Identical(named.Underlying(), declared) {
		declared = named
	} else if declared != nil {
		declared = liftedConstraint(declared)
	}

	var bases []constraintDemand

	for _, demand := range packageConstraintDemands {
		if declared != nil && sameConstraint(demand.constraint, declared) {
			bases = append(bases, demand)
		}
	}

	return bases
}

// demandedBaseNames are the names of such a base as the declaration writes it, and in full.
func (v *Visitor) demandedBaseNames(demand constraintDemand) (name, canonical string) {
	implementer, base := "", demand.base

	if constraintInterfaceTakesImplementer(base) {
		implementer = "<" + TypeT + ">"
	}

	if demand.alias != nil {
		base = demand.alias
	} else if iface, inPlace := base.(*types.Interface); inPlace {
		key := inlineConstraintKey(iface)

		if name = demand.foreignName; name == "" {
			name = lookupConstraintLift(key)
		}

		if name == "" {
			name = dynamicTypeMarker(key)
		}

		return name + implementer, name + implementer
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(base, false)) + implementer, convertToCSTypeName(v.getFullyQualifiedTypeName(base, false)) + implementer
}

// writeDemandedMethods redeclares each method of a demanded base that the interface has from an embed only: it would find both.
func (v *Visitor) writeDemandedMethods(result *strings.Builder, interfaceType *ast.InterfaceType, bases []constraintDemand, split map[string][2]types.Type, indent string) {
	iface, isInterface := v.info.TypeOf(interfaceType).(*types.Interface)

	if !isInterface || len(bases) == 0 {
		return
	}

	for method := range iface.Methods() {
		_, isSplit := split[method.Name()]
		explicit := func(declared *types.Func) bool { return declared.Name() == method.Name() }

		if isSplit || len(interfaceMethodDeclarers(iface, iface, method.Name())) > 1 || slices.ContainsFunc(slices.Collect(iface.ExplicitMethods()), explicit) {
			continue
		}

		for _, base := range bases {
			if object, _, _ := types.LookupFieldOrMethod(base.base, false, method.Pkg(), method.Name()); object == nil {
				continue
			}

			signature := method.Signature()
			parameterSignature, _ := v.generateParametersSignature(signature, false)
			name := getSanitizedFunctionName(method.Name())
			result.WriteString(fmt.Sprintf("%s%s%snew %s %s(%s);%s", indent, goNameAttr(method.Name(), name), returnSigDimsAttribute(signature), v.generateResultSignature(signature), name, parameterSignature, v.newline))

			break
		}
	}
}
