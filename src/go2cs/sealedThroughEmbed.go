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
// The interface has to be one this package can name: an exported one of the package that declares the method, or one of the
// package being converted. An assertion to an unexported interface of the other package, to an interface literal, or to one
// a third package declares still reads false (docs/KnownIssues.md).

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

// sealedPairsThroughEmbed is each such pair of declared, a type current declares: the interfaces of current and of the
// packages whose unexported methods declared promotes, in the order of their packages' paths and their own names.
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

		if method.Exported() || method.Pkg() == current {
			if !forwarderReachesMethod(source, method, index, current) {
				return false
			}
		} else if types.IsInterface(met.Signature().Recv().Type()) && !embeddedInterfaceMethodNeedsRecord(source, met, current) {
			// Beside a method of another embed, go2cs-gen does not forward this one to the interface field that has it.
			return false
		}
	}

	return true
}

// forwarderReachesMethod reports whether go2cs-gen writes the right receiver for a method C# can name that source has at
// index: a method of its own, or of an embed that is the only one with that name. Between several it can take another
// than Go does (CS1501, CS1929), and it does not read the embeds of a type defined over a struct with more than one.
// Past an embed of another package's type there is nothing to find: that package's assembly has a forwarder on it.
func forwarderReachesMethod(source types.Type, method *types.Func, index []int, current *types.Package) bool {
	owner := source

	for _, i := range index[:len(index)-1] {
		structType, ok := derefStructUnderlying(owner)

		if !ok || i >= structType.NumFields() {
			return false
		}

		named := namedOrPointerNamed(owner)

		if named != nil && named.Obj().Pkg() != current {
			return true
		}

		overStruct := named != nil && definedOverStruct(named)

		for other := range structType.NumFields() {
			field := structType.Field(other)

			if other == i || !field.Embedded() {
				continue
			}

			if overStruct {
				return false
			}

			embedded := field.Type()

			if _, isPointer := types.Unalias(embedded).(*types.Pointer); !isPointer && !types.IsInterface(embedded) {
				embedded = types.NewPointer(embedded)
			}

			if rival, _, _ := types.LookupFieldOrMethod(embedded, true, method.Pkg(), method.Name()); rival != nil {
				return false
			}
		}

		owner = structType.Field(i).Type()
	}

	return true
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
