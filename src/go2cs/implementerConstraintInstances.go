// implementerConstraintInstances.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"sort"
)

// recordImplementerConstraintInstances records, for every instantiation written in this file, each type argument that
// meets a constraint listing both methods and a type term (`interface{ ~int; String() string }`). Such a constraint
// lifts to a generic C# interface over its implementer (`numStringer<ΔT>`, constraintInterfaceTakesImplementer), and
// its clause `where T : numStringer<T>` is emitted unconditionally, so every type argument needs the GoImplement record
// go2cs-gen implements it from.
//
// The record used to be written only where an argument converted to a parameter of type T itself (convExprList's
// interface arm reaching convertToInterfaceType), so `one(kInt(10))` compiled while `sumAndJoin([]aInt{1, 2})`, an
// explicit `ret[gInt]()`, a field of type T, and a generic TYPE `Box[jInt]` were CS0315. go/types already holds every
// instantiation with its type arguments, whatever shape bound them, so the record is driven from that and not from any
// argument's shape. A type argument that is itself a type parameter (a generic caller forwarding its own T) is
// skipped: the caller's own instantiation names the concrete type, and is recorded where it is written.
func (v *Visitor) recordImplementerConstraintInstances(file *ast.File) {
	if v.info == nil || file == nil {
		return
	}

	var idents []*ast.Ident

	for ident := range v.info.Instances {
		if ident.Pos() >= file.Pos() && ident.Pos() < file.End() {
			idents = append(idents, ident)
		}
	}

	// Records are a set, but the order they are first added in is kept stable all the same.
	sort.Slice(idents, func(i, j int) bool { return idents[i].Pos() < idents[j].Pos() })

	for _, ident := range idents {
		instance := v.info.Instances[ident]
		typeParams := genericTypeParams(v.info.Uses[ident], instance.Type)

		if typeParams == nil || instance.TypeArgs == nil {
			continue
		}

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			typeArg, constraint := instance.TypeArgs.At(i), typeParams.At(i).Constraint()

			if !constraintInterfaceTakesImplementer(constraint) {
				continue
			}

			named, ok := types.Unalias(typeArg).(*types.Named)

			if !ok || typeContainsTypeParams(typeArg) || types.IsInterface(named) {
				continue
			}

			if iface, ok := constraint.Underlying().(*types.Interface); !ok || !types.Satisfies(typeArg, iface) {
				continue
			}

			// Its witness calls the type's methods (constraintTermsNeedWitness).
			if constraintTermsNeedWitness(typeParams.At(i)) && valueNeedsWitness(named, typeParams.At(i)) {
				continue
			}

			// A constraint whose clause names the interfaces it embeds asks for each of them.
			embeds, ok := v.typeParamConstraintEmbeds(typeParams.At(i))

			if !ok {
				embeds = []types.Type{constraint}
			}

			for _, embed := range embeds {
				v.convertToInterfaceType(embed, typeArg, "")
			}
		}
	}
}

// recordSamePackageImplementerConstraints records each of the package's own types that satisfies a constraint the package
// declares with methods beside a type term, whether or not this package instantiates anything with it.
// recordImplementerConstraintInstances records where an instantiation is written, and an importer's instantiation
// with ITS type records there; but an importer binding THIS package's type (`lib.Join([]lib.L{1, 2})`) cannot
// implement `Shower<L>` on a type of another assembly, so without this record the clause `where T : Shower<T>` went
// unmet. The importer finds the record and writes none of its own (the keyed lookup convertToInterfaceType makes).
// Only the value form: a pointer type cannot meet a type term, and only a defined type can satisfy one. The
// generator must be able to forward each method, the gate the method-set records take.
func recordSamePackageImplementerConstraints(visitor *Visitor, targets, constraints []*types.Named, pkg *types.Package) {
	for _, target := range targets {
		for _, constraint := range constraints {
			iface, ok := constraint.Underlying().(*types.Interface)

			if !ok || !types.Satisfies(target, iface) || !generatorCanForwardMethodSet(target, iface, pkg) {
				continue
			}

			visitor.convertToInterfaceType(constraint, target, "")
		}
	}
}

// recordSamePackageInlineConstraints is recordSamePackageImplementerConstraints for the constraints the package's exported
// generic declarations write in place, with methods beside type terms (`func Total[T interface{ Types; Add(T) T }]`): an
// importer calling `lib.Total(lib.D32(1), 2)` binds this package's type, and only this assembly can implement on it the
// interface the constraint lifts to, or those its clause names (constraintEmbeds).
func recordSamePackageInlineConstraints(visitor *Visitor, targets []*types.Named, typeParams []*types.TypeParam, pkg *types.Package) {
	for _, typeParam := range typeParams {
		embeds, ok := visitor.typeParamConstraintEmbeds(typeParam)

		if !ok {
			embeds = []types.Type{typeParam.Constraint()}
		}

		for _, target := range targets {
			// The set of type arguments Go admits: the constraint closed over the target where it names the parameter.
			closed := substituteTypeParams(typeParam.Constraint(), map[*types.TypeParam]types.Type{typeParam: target})
			iface, ok := closed.Underlying().(*types.Interface)

			if !ok || typeContainsTypeParams(closed) || !types.Satisfies(target, iface) || !generatorCanForwardMethodSet(target, iface, pkg) {
				continue
			}

			if len(liftCapturedTypeParams(typeParam.Constraint())) > 0 {
				visitor.recordClosedConstraint(typeParam, target, nil)
				continue
			}

			for _, embed := range embeds {
				visitor.convertToInterfaceType(embed, target, "")
			}
		}
	}
}
