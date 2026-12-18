// writtenUnderlyingOperations.go - Gbtc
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
	"sync"

	"golang.org/x/tools/go/packages"
)

// packageTypeSpecRHS maps a defined type's *types.TypeName to the type of its DECLARED
// right-hand side (the written underlying): `type Mont [4]uint64` records the unnamed
// *types.Array; `type pallocBits pageBits` records the *types.Named pageBits. go/types
// resolves Named.Underlying() through the whole chain, losing the written form, but the
// generated [GoType] wrapper's conversion surface follows the WRITTEN RHS (its implicit
// operators and Value property target exactly that type) — reinterpret emission needs it.
// Populated by a synchronous per-package pre-pass over the CURRENT package's syntax only;
// a cross-package (or unrecorded) type misses and callers keep the pre-existing route.
// Reset each package so single-package and batch conversions emit identical bytes.
var packageTypeSpecRHS map[types.Object]types.Type

func collectTypeSpecRHS(pkg *packages.Package) {
	packageTypeSpecRHS = map[types.Object]types.Type{}

	foreignTypeSpecRHSLock.Lock()
	foreignTypeSpecRHSByPackage = map[*types.Package]map[types.Object]types.Type{}
	foreignTypeSpecRHSLock.Unlock()

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			typeSpec, ok := n.(*ast.TypeSpec)

			// Skip alias declarations (`type A = B`) — they declare no wrapper
			if !ok || typeSpec.Assign.IsValid() {
				return true
			}

			if obj := pkg.TypesInfo.Defs[typeSpec.Name]; obj != nil {
				packageTypeSpecRHS[obj] = pkg.TypesInfo.TypeOf(typeSpec.Type)
			}

			return true
		})
	}
}

// writtenRHSIsUnnamedArray reports whether the defined type was declared DIRECTLY over an
// unnamed array (`type Mont [4]uint64`) — i.e. its [GoType("[N]elem")] wrapper backs onto
// a golib array<E> and exposes `Value : array<E>`. A named RHS (`type pallocBits pageBits`)
// yields a view wrapper whose Value is that NAMED type; unknown types return false so
// callers keep the pre-existing route.
func writtenRHSIsUnnamedArray(named *types.Named) bool {
	rhs, ok := packageTypeSpecRHS[named.Obj()]

	if !ok || rhs == nil {
		return false
	}

	_, isArray := types.Unalias(rhs).(*types.Array)
	return isArray
}

// writtenRHSIsNamedType reports whether `named` was declared DIRECTLY over `base` —
// `type shuffledFS MapFS`, whose written RHS is the NAMED MapFS rather than the
// `map[string]*MapFile` go/types resolves the underlying to. That distinction decides a
// conversion's shape: the wrapper's implicit operators target its WRITTEN RHS, so
// `MapFS(fsys)` binds as ONE user-defined conversion and needs no hop, while the
// shared-underlying hop the two-distinct-defined-types case requires would be the illegal
// two-operator chain here (shuffledFS -> MapFS -> map, CS0030). A type declared in ANOTHER
// package is read from that package's loaded syntax (foreignTypeSpecRHS): a conversion OUTSIDE
// the declaring package -- logrus hooks/slog's external test converting `logrus.Level` to its
// `type Level logrus.Level` -- needs the same answer its own package gets, or it hops through the
// number into an operator the wrapper does not declare (CS0030). Unknown types miss and callers
// keep the pre-existing route.
func writtenRHSIsNamedType(named *types.Named, base *types.Named) bool {
	rhs, ok := packageTypeSpecRHS[named.Obj()]

	if !ok {
		rhs, ok = foreignTypeSpecRHS(named.Obj())
	}

	if !ok || rhs == nil {
		return false
	}

	// A generic declaration's RHS is written in its own type parameters (`type P[T any] pair[T]`), so it is
	// read with named's type arguments before the comparison: P[string] was written over pair[string].
	rhsNamed, isNamed := types.Unalias(instantiatedTypeSpecRHS(named, rhs)).(*types.Named)

	// A base the wrapper flattens to its basic underlying declares no named-base operator.
	return isNamed && types.Identical(rhsNamed, base) && !flattensToBasicUnderlying(rhsNamed)
}

// flattensToBasicUnderlying reports whether a defined type written over `base` is emitted as a wrapper of
// base's BASIC underlying (`/*@string*/`, `/*num:int64*/`) rather than of `base` itself: base is a named
// type over a basic type, in this package or another, generic and instantiated or not (`type P Plain`,
// `type UID[T any] ID[T]`; visitIdent, and visitTypeSpec's named-basic arm). Such a wrapper converts only
// to and from that basic type, never to `base`.
func flattensToBasicUnderlying(base *types.Named) bool {
	_, isBasic := base.Underlying().(*types.Basic)

	return isBasic
}

// foreignWrittenBase returns the named type ANOTHER package declares that `named` was written over —
// `type Level logrus.Level` (logrus' hooks/slog), `type Dur time.Duration` — or nil. Such a wrapper
// keeps the foreign base in its [GoType] (a same-package chain flattens to the basic underlying
// instead), so its operators convert only from that base: a conversion into it from a constant or a
// basic value must hop through the base, one user-defined operator per cast. It answers only for a
// type this package declares (writtenRHSIsNamedType also reads another package's declarations).
func foreignWrittenBase(named *types.Named) *types.Named {
	rhs, ok := packageTypeSpecRHS[named.Obj()]

	if !ok || rhs == nil {
		return nil
	}

	base, isNamed := types.Unalias(rhs).(*types.Named)

	if !isNamed || base.Obj().Pkg() == nil || base.Obj().Pkg() == named.Obj().Pkg() || flattensToBasicUnderlying(base) {
		return nil
	}

	return base
}

// namedNumericConvertsDirectly reports whether a conversion FROM `named` to a basic numeric type binds in
// one cast, `(nint)k` for Go's `int(k)`: the type's `num:` wrapper declares an explicit operator to every
// basic numeric type (go2cs-gen's InheritedTypeTemplate, BasicNumericConversionOperators). That holds for a
// defined integer or float type written over a basic type or over a same-package named numeric. A type
// written over ANOTHER package's named type keeps that base in its [GoType] and has no such operators, a
// complex or generic type takes none, and a type whose declaration the loader holds no syntax for is not
// known; each keeps the hop through the underlying.
func namedNumericConvertsDirectly(named *types.Named) bool {
	basic, ok := named.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsNumeric == 0 || basic.Info()&types.IsComplex != 0 || named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
		return false
	}

	rhs, ok := packageTypeSpecRHS[named.Obj()]

	if !ok {
		rhs, ok = foreignTypeSpecRHS(named.Obj())
	}

	if !ok || rhs == nil {
		return false
	}

	// Over a named basic type, same-package or not, the wrapper takes the basic underlying
	// (flattensToBasicUnderlying), so its `num:` operators exist.
	base, isNamed := types.Unalias(rhs).(*types.Named)

	return !isNamed || flattensToBasicUnderlying(base) || base.Obj().Pkg() == named.Obj().Pkg()
}

// writtenTypeSpecRHS answers a defined type's written RHS from this package's declarations, then from
// an imported package's loaded syntax (foreignTypeSpecRHS); a type neither holds misses.
func writtenTypeSpecRHS(obj types.Object) (types.Type, bool) {
	if rhs, ok := packageTypeSpecRHS[obj]; ok {
		return rhs, true
	}

	return foreignTypeSpecRHS(obj)
}

var foreignTypeSpecRHSLock sync.Mutex

// foreignTypeSpecRHSByPackage caches, per IMPORTED package, the written RHS of each of its defined
// types, read from the package's own syntax the loader already holds (importedPackages). Reset with
// packageTypeSpecRHS each package.
var foreignTypeSpecRHSByPackage map[*types.Package]map[types.Object]types.Type

// foreignTypeSpecRHS answers the written RHS of a defined type declared in an imported package, or
// false when the loader holds no syntax for it.
func foreignTypeSpecRHS(obj types.Object) (types.Type, bool) {
	pkg := obj.Pkg()

	if pkg == nil {
		return nil, false
	}

	foreignTypeSpecRHSLock.Lock()
	defer foreignTypeSpecRHSLock.Unlock()

	rhsByObject, cached := foreignTypeSpecRHSByPackage[pkg]

	if !cached {
		rhsByObject = map[types.Object]types.Type{}

		if source := importedPackages[pkg.Path()]; source != nil && source.Types == pkg && source.TypesInfo != nil {
			for _, file := range source.Syntax {
				ast.Inspect(file, func(n ast.Node) bool {
					typeSpec, ok := n.(*ast.TypeSpec)

					if !ok || typeSpec.Assign.IsValid() {
						return true
					}

					if defined := source.TypesInfo.Defs[typeSpec.Name]; defined != nil {
						rhsByObject[defined] = source.TypesInfo.TypeOf(typeSpec.Type)
					}

					return true
				})
			}
		}

		foreignTypeSpecRHSByPackage[pkg] = rhsByObject
	}

	rhs, ok := rhsByObject[obj]
	return rhs, ok
}
