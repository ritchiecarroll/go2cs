// sealedThroughEmbed.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The interfaces a type meets only through an UNEXPORTED method it promotes from another package, recorded where the type
// is declared, so that a type assertion or a type switch finds them.
//
//	package lib
//	type Sealed interface{ seal() string }
//	type V struct{}                                 // has seal
//	func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }
//
//	package main
//	type W struct{ lib.V }                          // lib.IsSealed(W{}) is true in Go
//
// A conversion of W to lib.Sealed records the pair (foreignPromotionRecord.go). An assertion asks golib at run time, which
// looks for W's methods, and lib's seal is none it can find: the method is internal to lib's assembly and the generator
// writes no forwarder it cannot compile. So the pair is recorded at the declaration of W, whether or not the package ever
// converts one, and W implements the interface in C#.
//
// The interface has to be one this package can name: one of its own, or an exported one of the package that declares the
// method or of any package it imports, directly or through another, that imports that one (`trace.Span`, which embeds
// `embedded.Span`). An assertion to an unexported interface of another package, to an interface literal, or to one a package
// declares that this one does not import still reads false (docs/KnownIssues.md).

package main

import (
	"go/types"
	"slices"
	"strings"
)

// sealedPair is a type of the package being converted, or a pointer to it, and an interface it meets that way.
type sealedPair struct {
	source types.Type
	target *types.Named
}

// sealedPairsThroughEmbed is each such pair of declared, a type current declares: the interfaces of current, of the packages
// whose unexported methods declared promotes and of the packages between them, in the order of the packages' paths and the
// interfaces' own names.
func sealedPairsThroughEmbed(declared *types.Named, current *types.Package) []sealedPair {
	if _, ok := declared.Underlying().(*types.Struct); !ok {
		return nil
	}

	// A generic type is asked about, and recorded, over its own parameters.
	var source types.Type = declared

	if parameters := declared.TypeParams(); parameters.Len() > 0 {
		arguments := make([]types.Type, parameters.Len())

		for i := range arguments {
			arguments[i] = parameters.At(i)
		}

		instance, err := types.Instantiate(nil, declared, arguments, false)

		if err != nil {
			return nil
		}

		source = instance
	}

	pointer := types.NewPointer(source)
	methods := types.NewMethodSet(pointer)
	scopes := map[*types.Package]bool{}

	for i := range methods.Len() {
		method := methods.At(i).Obj()

		if pkg := method.Pkg(); !method.Exported() && pkg != nil && pkg != current && !sameAssembly(pkg, current) {
			scopes[pkg] = true
		}
	}

	if len(scopes) == 0 {
		return nil
	}

	for _, pkg := range importersOf(scopes, current) {
		scopes[pkg] = true
	}

	scopes[current] = true
	packages := make([]*types.Package, 0, len(scopes))

	for pkg := range scopes {
		packages = append(packages, pkg)
	}

	slices.SortFunc(packages, func(a, b *types.Package) int { return strings.Compare(a.Path(), b.Path()) })

	var pairs []sealedPair

	for _, pkg := range packages {
		for _, name := range pkg.Scope().Names() {
			typeName, ok := pkg.Scope().Lookup(name).(*types.TypeName)

			if !ok || typeName.IsAlias() || pkg != current && !typeName.Exported() {
				continue
			}

			target, ok := typeName.Type().(*types.Named)

			if !ok || target.TypeParams().Len() > 0 {
				continue
			}

			iface, ok := target.Underlying().(*types.Interface)

			if !ok || !iface.IsMethodSet() || !interfaceHasUnexportedMethod(iface) {
				continue
			}

			for _, form := range []types.Type{source, pointer} {
				if types.Implements(form, iface) && sealedPairIsCallable(form, target, current) {
					pairs = append(pairs, sealedPair{form, target})
				}
			}
		}
	}

	return pairs
}

// importersOf is every package that current imports, directly or through another, and that imports one of declaring in the same
// way: the packages of the program so far where an interface can take in an interface of declaring by embedding it, as
// go.opentelemetry.io's trace.Span does with embedded.Span.
func importersOf(declaring map[*types.Package]bool, current *types.Package) []*types.Package {
	var importers []*types.Package
	reaches := map[*types.Package]bool{}

	var walk func(pkg *types.Package) bool

	walk = func(pkg *types.Package) bool {
		if reached, seen := reaches[pkg]; seen {
			return reached
		}

		reaches[pkg] = false
		reached := false

		for _, imported := range pkg.Imports() {
			if walk(imported) || declaring[imported] {
				reached = true
			}
		}

		reaches[pkg] = reached

		if reached && pkg != current {
			importers = append(importers, pkg)
		}

		return reached
	}

	walk(current)

	return importers
}

// sealedPairIsCallable reports whether source meets target with an unexported method of another package's type, and an
// adapter in current can call each one it meets that way. One that cannot would answer a zero value, or not compile, where
// an assertion that reads false at least takes the program's other route.
func sealedPairIsCallable(source types.Type, target *types.Named, current *types.Package) bool {
	promotions, _ := unexportedMethodsOfOthers(source, target, current)

	if len(promotions) == 0 || slices.ContainsFunc(promotions, func(promotion foreignUnexportedPromotion) bool { return promotion.reason(current) != "" }) {
		return false
	}

	iface := target.Underlying().(*types.Interface)

	for i := range iface.NumMethods() {
		method := iface.Method(i)
		object, index, _ := types.LookupFieldOrMethod(source, false, method.Pkg(), method.Name())
		met, ok := object.(*types.Func)

		if !ok {
			return false
		}

		// A method C# can name is reached as in a call: go2cs-gen ranks the embeds that have one of its name as Go does,
		// except one whose depth it cannot read.
		if method.Exported() || method.Pkg() == current {
			if besideUnrankedInterfaceMethod(source, method, index, current) {
				return false
			}

			continue
		}

		if types.IsInterface(met.Signature().Recv().Type()) && !slices.ContainsFunc(promotions, func(promotion foreignUnexportedPromotion) bool { return promotion.promoted == met }) {
			// Beside a method of another embed, go2cs-gen does not forward this one to the interface field that has it.
			return false
		}
	}

	return true
}

// besideUnrankedInterfaceMethod reports whether go2cs-gen cannot tell that source has method at index: on the way there, an
// embed of another package's struct has a method of the name too, from an interface that struct embeds at some level. In C# it
// is a member of that struct and says no depth, so it could be as shallow as one level below the struct. A method directly on
// the other embed is shallower than that whatever the depth is; one further down goes unwritten, and an adapter that calls it
// does not compile (`struct { lib.Inner2; byValue }`, with `Inner2 struct{ Inner }`, `Inner struct{ Decoder }` and byValue over
// the type that has Decode).
func besideUnrankedInterfaceMethod(source types.Type, method *types.Func, index []int, current *types.Package) bool {
	owner := source

	for level, i := range index[:len(index)-1] {
		structType, ok := derefStructUnderlying(owner)

		if !ok || i >= structType.NumFields() {
			return false
		}

		if named := namedOrPointerNamed(owner); named != nil && named.Obj().Pkg() != current || len(index)-level <= 2 {
			return false
		}

		for other := range structType.NumFields() {
			field := structType.Field(other)

			if other == i || !field.Embedded() || types.IsInterface(field.Type()) {
				continue
			}

			named := namedOrPointerNamed(field.Type())

			if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg() == current || sameAssembly(named.Obj().Pkg(), current) {
				continue
			}

			rival, _, _ := types.LookupFieldOrMethod(types.NewPointer(named), true, method.Pkg(), method.Name())

			if rivalMethod, ok := rival.(*types.Func); ok && types.IsInterface(rivalMethod.Signature().Recv().Type()) {
				return true
			}
		}

		owner = structType.Field(i).Type()
	}

	return false
}

// recordSealedThroughEmbed records the pairs of a type this file declares, at package scope or inside a function, once its
// declaration is written and a local type has its lifted name. It composes each record through convertToInterfaceType with
// no expression, as recordSamePackageImplements does, so it is keyed and pruned as the record of a conversion of the pair
// is, and equal to it.
func (v *Visitor) recordSealedThroughEmbed(declared types.Type) {
	named, ok := declared.(*types.Named)

	if !ok || v.pkg == nil {
		return
	}

	for _, pair := range sealedPairsThroughEmbed(named, v.pkg) {
		v.convertToInterfaceType(pair.target, pair.source, "")
	}
}
