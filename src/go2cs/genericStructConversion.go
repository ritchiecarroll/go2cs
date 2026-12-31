// genericStructConversion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
)

// genericStructConversion renders an explicit conversion between two struct types where a GENERIC operand leaves C#
// no operator to bind, `A[int](b)` with b a `B[int]`. Go converts the two because their fields are identical. A C#
// conversion operator is declared by one of its two operand types, and a generic type can declare one only at its own
// parameters: `partial struct A<nint>` is CS0264, and an `A<T>` that converts from `B<T>` says nothing of a pair
// whose arguments do not correspond (`A[int](Two[string, int]{…})`). So the cast bound nothing (CS0030), and inside a
// generic function, `A[T](b)`, no assembly record can name the pair at all.
//
// The conversion is golib's structcast, which reads the operand's storage as the other type:
//
//	var a = builtin.structcast<B<nint>, A<nint>>(b);
//
// It is taken only where no operator converts the pair already:
//
//   - a defined type written over the other, `type C[V any] P[V]`, converts through its wrapper's own operators, or
//     through the one go2cs-gen declares for a base further down (ImplicitConvGenerator, GenericPairForm);
//   - a non-generic type of this package hosts the operator for a generic other side, unless it is exported and the
//     generic type is not (a C# operator is public, so it may not name a less accessible type), or it is written over
//     another package's type (`type mine lib.PtInt`), whose fields are not declared here;
//   - a pair whose fields hold an unnamed struct or interface keeps its cast, which names the site: each declaration
//     lifts its own C# type for one, and two lifts are no storage to share.
func (v *Visitor) genericStructConversion(callExpr *ast.CallExpr) (string, bool) {
	if len(callExpr.Args) != 1 {
		return "", false
	}

	tv, ok := v.info.Types[callExpr.Fun]

	if !ok || !tv.IsType() {
		return "", false
	}

	arg := callExpr.Args[0]
	target, source := namedStructType(tv.Type), namedStructType(v.info.TypeOf(arg))

	if target == nil || source == nil {
		return v.structTypeParamConversion(tv.Type, v.info.TypeOf(arg), arg)
	}

	if types.Identical(target, source) {
		return "", false
	}

	if !v.genericStructPairHasNoOperator(target, source) || typeHoldsLiftedType(target.Underlying()) || typeHoldsLiftedType(source.Underlying()) {
		return "", false
	}

	// The result shares the operand's array fields, as an operator's does; the copy Go converts is taken where the
	// result is transferred (structConversionCopy.go).
	return fmt.Sprintf("builtin.structcast<%s, %s>(%s)", v.getCSharpTypeName(source), v.getCSharpTypeName(target), v.convExpr(arg, nil)), true
}

// structTypeParamConversion renders a conversion between a type parameter whose type set holds only struct types and
// a struct type, or another such parameter: `T(t)` under `[T PlainDate | RFC3339]`, both written over time.Time, and
// `struct{ X, Y int }(v)`. C# converts no struct to a type parameter, whatever its `where` clause says (CS0030), so it is
// structcast again.
//
// The result shares an array with the operand, and nothing copies a value of a type parameter at every place that stores it:
// with `t := T(x); x.A[0] = 100; return []T{t}` the write to x reached t. So a struct that may hold one is copied here.
//
// The identical unnamed types that two structs of a package write in their fields are one C# type. Where another package's
// struct makes the C# fields differ, structcast compares the layouts, and refuses by name a pair that it cannot read.
func (v *Visitor) structTypeParamConversion(target, source types.Type, arg ast.Expr) (string, bool) {
	if !structTypeParamConverts(target, source) {
		return "", false
	}

	// The operand first: it names the lift of an unnamed struct type.
	operand := v.convExpr(arg, nil)

	return v.structcastOf(target, source, operand), true
}

// structcastOf is golib's structcast of a rendered operand, and the copy of a struct that may hold an array.
func (v *Visitor) structcastOf(target, source types.Type, operand string) string {
	converted := fmt.Sprintf("builtin.structcast<%s, %s>(%s)", v.getCSharpTypeName(source), v.getCSharpTypeName(target), operand)

	if slices.ContainsFunc(typesOfTypeSet(target), structMayHoldArray) {
		converted += ".ΔCopy()"
	}

	return converted
}

// structTypeParamConverts reports whether structTypeParamConversion renders the conversion from source to target.
func structTypeParamConverts(target, source types.Type) bool {
	if target == nil || source == nil || types.Identical(target, source) {
		return false
	}

	_, targetIsParam := types.Unalias(target).(*types.TypeParam)
	_, sourceIsParam := types.Unalias(source).(*types.TypeParam)

	return (targetIsParam || sourceIsParam) && holdsOnlyStructs(target) && holdsOnlyStructs(source)
}

// holdsOnlyStructs reports whether t is a struct type, or a type parameter whose type set holds only struct types.
func holdsOnlyStructs(t types.Type) bool {
	set := typesOfTypeSet(t)

	return len(set) > 0 && !slices.ContainsFunc(set, func(term types.Type) bool {
		_, isStruct := term.Underlying().(*types.Struct)
		return !isStruct
	})
}

// structMayHoldArray reports whether a value of the struct type t can hold an array, in a field of its own or of a struct in
// it. A field of a type parameter counts, since its type argument can be an array.
func structMayHoldArray(t types.Type) bool {
	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct {
		return false
	}

	for i := range structType.NumFields() {
		fieldType := types.Unalias(structType.Field(i).Type())

		if _, isParam := fieldType.(*types.TypeParam); isParam || structMayHoldArray(fieldType) {
			return true
		}

		if _, isArray := fieldType.Underlying().(*types.Array); isArray {
			return true
		}
	}

	return false
}

// namedStructType returns t as a named type over a struct, or nil.
func namedStructType(t types.Type) *types.Named {
	if t == nil {
		return nil
	}

	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return nil
	}

	if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
		return nil
	}

	return named
}

// genericStructPairHasNoOperator reports whether no C# operator converts between two named struct types of which at
// least one is an instantiation (see genericStructConversion for the operators there are).
func (v *Visitor) genericStructPairHasNoOperator(target, source *types.Named) bool {
	targetGeneric, sourceGeneric := isGenericNamedInstance(target), isGenericNamedInstance(source)

	if !targetGeneric && !sourceGeneric {
		return false
	}

	// An assembly record cannot name a type parameter, so within a generic function only a wrapper's own operators
	// remain, and those convert to and from the type it is written over directly.
	open := typeContainsTypeParams(target) || typeContainsTypeParams(source)

	for _, pair := range [][2]*types.Named{{target, source}, {source, target}} {
		if defined, base := pair[0], pair[1]; structWrittenOver(defined, base, open) {
			// go2cs-gen declares the operator for a base further down in the wrapper itself, so only for one of this
			// package's, written down to that base in this package: `lib.Ints` over `lib.Int` over `lib.Gen[int]` has none.
			return !structWrittenOver(defined, base, true) && structWrittenThroughForeign(defined, base, v.pkg)
		}
	}

	if open || targetGeneric && sourceGeneric {
		return true
	}

	host, generic := target, source

	if targetGeneric {
		host, generic = source, target
	}

	// A host written over another package's type has no members here, so go2cs-gen has nothing to write its operator from.
	return host.Obj().Pkg() != v.pkg || structWrittenThroughForeign(host, nil, v.pkg) || declaredPublic(host) && !declaredPublic(generic)
}

// declaredPublic reports whether a type's C# declaration is public: exported, and declared at package level.
func declaredPublic(named *types.Named) bool {
	return named.Obj().Exported() && !functionLocalNamed(named)
}

// structWrittenOver reports whether defined is written over base, `type C[V any] P[V]`, at these type arguments:
// directly, or, unless directOnly, through the definitions between them.
func structWrittenOver(defined, base *types.Named, directOnly bool) bool {
	for current := defined; current != nil; {
		rhs, found := writtenTypeSpecRHS(current.Origin().Obj())

		if !found || rhs == nil {
			return false
		}

		next, ok := types.Unalias(instantiatedTypeSpecRHS(current, rhs)).(*types.Named)

		if !ok {
			return false
		}

		if types.Identical(next, base) {
			return true
		}

		if directOnly {
			return false
		}

		current = next
	}

	return false
}

// structWrittenThroughForeign reports whether a definition between defined and base, or defined itself, is another
// package's. Without a base it asks that of every definition down to the struct type.
func structWrittenThroughForeign(defined, base *types.Named, pkg *types.Package) bool {
	for current := defined; current != nil && (base == nil || !types.Identical(current, base)); {
		if current.Obj().Pkg() != pkg {
			return true
		}

		rhs, found := writtenTypeSpecRHS(current.Origin().Obj())

		if !found || rhs == nil {
			return true
		}

		current, _ = types.Unalias(instantiatedTypeSpecRHS(current, rhs)).(*types.Named)
	}

	return false
}

// typeHoldsLiftedType reports whether an unnamed struct, or an unnamed interface with elements, is written in a type
// of one of t's fields: C# has neither, so each declaration that writes one names a lift of its own.
func typeHoldsLiftedType(t types.Type) bool {
	structType, ok := t.(*types.Struct)

	if !ok {
		return false
	}

	for i := range structType.NumFields() {
		if typeReachesAnonymousComposite(structType.Field(i).Type()) || typeHoldsUnnamedStruct(structType.Field(i).Type()) {
			return true
		}
	}

	return false
}
