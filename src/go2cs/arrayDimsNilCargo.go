// arrayDimsNilCargo.go - Gbtc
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
	"strconv"
	"strings"
)

// A Go array's LENGTH is part of its type, and it is the one part the managed emission cannot
// carry: `[0]byte` and `[3]byte` both render as golib's `array<byte>`. Everywhere else the
// reflection bridge recovers it from a live source — a VALUE reveals its own length, a struct
// FIELD from the declaring type's zero instance, a func PARAMETER from the `[GoArrayDims]` stamp
// (see emitGoArrayDimsAttribute and arrayZeroValueArgs). A NIL POINTER TO AN ARRAY has none of
// those: there is no pointee to measure — `GoReflect.PointeeArrayDims` says exactly that in its
// own words — and there is no attribute slot at an expression position. So the length is carried
// on the VALUE, as descriptor cargo, which is the array analog of chanDirectionCargo.go's
// treatment of a directional channel's direction and the third member of that same finite set.
//
// WHAT IT COSTS TO GET WRONG, measured rather than argued (2026-09-02). Without the cargo,
// `(*[0]byte)(nil)` and `(*[3]byte)(nil)` emit the IDENTICAL C# expression, so
// `reflect.TypeOf((*[10000]Xscalar)(nil))` cannot answer 10000 and reflect's own
// `verifyGCBits` row at all_test.go:7274 has no length to allocate from. The Go 1.23.12 standard
// library contains THIRTEEN nil constructions of pointer-to-array type; all thirteen are in
// `_test.go` files and NONE is in production code, which is why a `-stdlib` census of this defect
// reports zero and why the number that sized this cut came from `-tests`.
//
// A POINTER TO A NAMED ARRAY IS STAMPED TOO, and the first cut of this file said the opposite.
// `type mediumScalarEven [8192]byte` gets its own C# struct carrying `[GoType("[8192]byte")]`, so
// the emission of `(*mediumScalarEven)(nil)` — `((ж<mediumScalarEven>)nil)` — looks as though the
// dimension survives. It does not: nothing reads it back. The nil still reaches
// `GoReflect.PointeeArrayDims`, which answers null because there is no pointee to measure, so
// `synthType` gets no dims and `Elem()` describes a dimension-less array. What the named case
// preserves is C# TYPE IDENTITY — `%T`, type-switch arms, reference inequality — not the length.
// MEASURED by the TypedNilPtrArrayDims guard, both shapes, against `go run`:
// `reflect.TypeOf((*named)(nil)).Elem().Len()` is 3 in Go and was 0 here, for a package-level
// named array and a function-local one alike. The walk below therefore descends through
// `Underlying()`, which sees a named array exactly as it sees a literal one.
//
// WHAT IS STILL NOT STAMPED is the DEFINED POINTER type — `type MyBytesArrayPtr0 *[0]byte` —
// and that is a different kind of exclusion: not a judgment about whether it needs the cargo, but
// the fact that it has nowhere to put it. A defined pointer emits as a go2cs-gen wrapper STRUCT,
// not as `ж<T>`, so `NilBoxOfDims` does not exist on it and stamping it is a build error at every
// such site. Its length would have to live in the wrapper's own `[GoType]` metadata, which is a
// generator change with its own gate ladder. Three of the thirteen sites are that shape.

// nilArrayPtrDims returns the Go array dimensions a typed nil pointer must carry, outermost first:
// every array along its pointee's element chain (nilPointeeDims). It returns nil when the target is
// not an UNDEFINED pointer, or when no array lies on that chain.
func nilArrayPtrDims(t types.Type) []int64 {
	if t == nil {
		return nil
	}

	// The pointer type itself must be UNDEFINED, not merely have a pointer underlying: a DEFINED
	// pointer type (`type MyBytesArrayPtr0 *[0]byte`) emits as a go2cs-gen wrapper STRUCT, which has
	// no `NilBoxOfDims` to call — the cargo has nowhere to ride there, and the wrapper's own
	// `[GoType("ж<array<byte>>")]` metadata is where its length would have to live instead. That is
	// a generator change with its own gate ladder (route #7), deliberately not bundled here. Same
	// exclusion chanDirectionCargo.go draws for a defined channel type, and for the same reason.
	ptr, isPtr := types.Unalias(t).(*types.Pointer)

	if !isPtr {
		return nil
	}

	return nilPointeeDims(ptr.Elem())
}

// nilPointeeDims is the dims walk for a NIL pointer's pointee, and it is wider than arrayOfDims on
// purpose. golib's abi Elem rule consumes ONE flat dims list: a slice, pointer, map or channel hands
// the list down unshifted, and only an array consumes its head. A nil carries no value to measure at
// any depth, so every array anywhere along the element chain must be in that list. arrayOfDims stops
// at the first slice, map or channel: `(*[][4]int32)(nil)` carried nothing, and its Elem().Elem()
// was a dims-less array. The G5 probe measured that shape, and the map and through-pointer
// variants of it, against `go run`. The other five producers keep arrayOfDims: they have a
// value or a declaration to read the rest from, and a census of every pointer-typed nil in std (five
// targets) and in the behavioral tree found no emission that this widening moves.
//
// The walk passes through slice, pointer, map VALUE and channel element, and takes every array.
// A NAMED array is seen through Underlying, because nothing reads back the length its own emission
// carries (see the header). It stops at a named non-array, which brings its own descriptor, and at
// anything else. A map KEY is not walked: Elem() of a map type is its value. A named array that
// reaches itself again (`type A [2]*A`) is consumed once: flat cargo cannot spell a cycle, and the
// unguarded walk never ends.
func nilPointeeDims(t types.Type) []int64 {
	var dims []int64
	var seen map[*types.Named]bool

	for {
		t = types.Unalias(t)

		if named, isNamed := t.(*types.Named); isNamed {
			array, isArray := named.Underlying().(*types.Array)

			if !isArray || seen[named] {
				return dims
			}

			if seen == nil {
				seen = make(map[*types.Named]bool)
			}

			seen[named] = true
			dims = append(dims, array.Len())
			t = array.Elem()
			continue
		}

		switch elem := t.(type) {
		case *types.Array:
			dims = append(dims, elem.Len())
			t = elem.Elem()
		case *types.Slice:
			t = elem.Elem()
		case *types.Pointer:
			t = elem.Elem()
		case *types.Map:
			t = elem.Elem()
		case *types.Chan:
			t = elem.Elem()
		default:
			return dims
		}
	}
}

// nilArrayPtrKeyDims is the KEY twin of nilArrayPtrDims: the Go array dimensions of the key of the map an
// UNDEFINED pointer reaches through pointers alone, outermost first, or nil. golib's flat dims list follows a
// map's VALUE (nilPointeeDims does not walk a key), so `(*map[[2]int32]bool)(nil)` and `(*map[[3]int32]bool)(nil)`
// emitted the identical nil and reflect.TypeFor[map[[2]int32]bool]().Key().Len() refused. A pointer descriptor's
// key cargo is the slot that reaches the map: abi.TypeOf fills it from the nil (ж<T>.NilBoxOfKeyDims) and Elem()
// hands it down through pointers, and through nothing else. So a map reached through a slice, array, channel or
// another map's value carries no key dims, and neither does a key whose arrays are not all on its own element
// chain (a struct field, a func signature): both keep today's emission.
func nilArrayPtrKeyDims(t types.Type) []int64 {
	ptr, isPtr := types.Unalias(t).(*types.Pointer)

	if !isPtr {
		return nil
	}

	for depth := 0; depth < 64; depth++ {
		switch e := types.Unalias(ptr.Elem()).(type) {
		case *types.Pointer:
			ptr = e
			continue
		case *types.Map:
			if !arrayChainFullyCarried(e.Key()) {
				return nil
			}

			return nilPointeeDims(e.Key())
		}

		return nil
	}

	return nil
}

// arrayChainFullyCarried reports whether every unnamed array t holds lies on the element chain nilPointeeDims
// walks, so its flat dims list describes all of them. The walk stops where nilPointeeDims stops; an unnamed
// array beyond that point (a struct field, a func signature) is one the list cannot carry.
func arrayChainFullyCarried(t types.Type) bool {
	var seen map[*types.Named]bool

	for {
		t = types.Unalias(t)

		if named, isNamed := t.(*types.Named); isNamed {
			array, isArray := named.Underlying().(*types.Array)

			if !isArray || seen[named] {
				return true
			}

			if seen == nil {
				seen = make(map[*types.Named]bool)
			}

			seen[named] = true
			t = array.Elem()
			continue
		}

		switch elem := t.(type) {
		case *types.Array:
			t = elem.Elem()
		case *types.Slice:
			t = elem.Elem()
		case *types.Pointer:
			t = elem.Elem()
		case *types.Map:
			if typeHoldsUnnamedArray(elem.Key(), 0) {
				return false
			}

			t = elem.Elem()
		case *types.Chan:
			t = elem.Elem()
		default:
			return !typeHoldsUnnamedArray(t, 0)
		}
	}
}

// pointeeHidesArrayDims reports whether a pointer of type t reaches, through pointers alone, a slice or map that holds
// an unnamed array whose length no value shows: the slice or map may be nil or empty. An array behind the pointer
// (`*[4]int`) measures itself, and a named container or a named array carries its lengths on its own type.
func pointeeHidesArrayDims(t types.Type) bool {
	pointer, isPointer := types.Unalias(t).(*types.Pointer)

	for isPointer {
		t = types.Unalias(pointer.Elem())
		pointer, isPointer = t.(*types.Pointer)
	}

	switch container := t.(type) {
	case *types.Slice:
		return reachesUnnamedArray(container)
	case *types.Map:
		return reachesUnnamedArray(container) || reachesUnnamedArray(container.Key())
	}

	return false
}

// nilArrayPtrValue renders the NIL pointer to an array carrying its dimensions — what
// `(*[N]E)(nil)` is — or "" when the target carries no dimensions this emission stamps.
//
// The dimensions are rendered as C# `long` literals, matching GoArrayDimsAttribute's deliberate
// 64-bit widening rather than GoMapKeyDimsAttribute's un-widened form. A Go array length is Go's
// `int`, and the standard library uses the full range: runtime/vdso_linux.go declares
// `*[1<<50 - 1]byte`, Go's pointer-to-unbounded-array idiom, which reaches the bridge as a FIELD
// today and reaches THIS site the first time anyone writes it as a conversion.
//
// A pointer that reaches a map whose key holds arrays carries the key's lengths too (nilArrayPtrKeyDims):
// `ж<map<array<int32>, bool>>.NilBoxOfKeyDims([2L])`, the element chain's lengths following the key's.
func (v *Visitor) nilArrayPtrValue(t types.Type, targetCS string) string {
	dims := nilArrayPtrDims(t)
	keyDims := nilArrayPtrKeyDims(t)

	if (len(dims) == 0 && len(keyDims) == 0) || targetCS == "" {
		return ""
	}

	if len(keyDims) > 0 {
		args := "[" + dimsLiteralArgs(keyDims) + "]"

		if len(dims) > 0 {
			args += ", " + dimsLiteralArgs(dims)
		}

		return targetCS + ".NilBoxOfKeyDims(" + args + ")"
	}

	return targetCS + ".NilBoxOfDims(" + dimsLiteralArgs(dims) + ")"
}

// nilArrayPtrValueForTarget is nilArrayPtrValue for the positions where the target is known as a
// types.Type rather than as an AST type expression -- assignment, variable declaration, call
// argument and result. The conversion positions in convCallExpr already hold a rendered target
// (convStarExpr's lift, or the resolved name), so they call nilArrayPtrValue directly; here the
// rendering is the one the converter uses everywhere else for a types.Type.
//
// Returns "" for anything that is not an UNDEFINED pointer to an array, so a caller can use it as
// a straight substitution test.
func (v *Visitor) nilArrayPtrValueForTarget(t types.Type) string {
	if len(nilArrayPtrDims(t)) == 0 && len(nilArrayPtrKeyDims(t)) == 0 {
		return ""
	}

	return v.nilArrayPtrValue(t, v.getCSharpTypeName(t))
}

// identIsUniverseNilExpr reports the bare `nil` literal -- the only expression whose emission the
// dims cargo replaces. A SHADOWING object named nil is not the literal and must not be touched,
// which is the same distinction convIdent draws.
func (v *Visitor) identIsUniverseNilExpr(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)

	if !ok {
		return false
	}

	return v.identIsUniverseNil(ident)
}

// appendNilArrayDimsTypeContext is the position-independent half of the cargo's plumbing: given a
// bare `nil` and the STATIC target type it is bound for, it appends the IdentContext convIdent
// reads. Callers differ only in where the target comes from -- an assignment's left-hand side, a
// signature's result, a call's parameter -- so they all end here.
//
// Returns `base` unchanged for anything that is not a nil bound for an undefined pointer-to-array,
// which keeps every call site a one-line wrap with no condition of its own.
func (v *Visitor) appendNilArrayDimsTypeContext(base []ExprContext, expr ast.Expr, target types.Type) []ExprContext {
	if target == nil || !v.identIsUniverseNilExpr(expr) {
		return base
	}

	if v.nilArrayPtrValueForTarget(target) == "" {
		return base
	}

	identContext := DefaultIdentContext()
	identContext.nilArrayTarget = target

	out := make([]ExprContext, len(base), len(base)+1)
	copy(out, base)

	return append(out, identContext)
}

// zeroValueBoxDims is the dims cargo for a box the converter mints holding a ZERO value: a heap box
// for an address-taken local (`heap<T>(out ж<T>, params long[])`) or `new(T)` (`@newOfDims<T>(params
// long[])`), slice-array-addr-dims M2 (COORD ruling 2026-12-07T07:20Z). The zero value of
// `[][4]int32` is a nil slice and that of `map[string][4]int32` a nil map: no element to measure and
// no record, and array<int32> is the C# type of every [N]int32. So `var s [][4]int32;
// reflect.TypeOf(&s).Elem().Elem().Len()` refused where Go reads 4, and encoding/gob could not
// decode into &s. The length is the variable's STATIC type, so it rides the box.
//
// The pointee itself must be a slice, map or channel, named or not; an array pointee has a value to
// measure (and its own heap form), and anything else carries nothing. From there the walk is
// nilPointeeDims's flat list, with one difference: it sees through a NAMED slice, map, channel or
// pointer as well as a named array. nilPointeeDims stops at a named non-array, and `type Named
// [][4]int32` is the probe's own shape; its descriptor does not carry the length either. A named
// type that reaches itself again is walked once. Returns nil when no array lies on the chain, which
// keeps every other box byte-identical.
func zeroValueBoxDims(t types.Type) []int64 {
	switch types.Unalias(t).Underlying().(type) {
	case *types.Slice, *types.Map, *types.Chan:
	default:
		return nil
	}

	var dims []int64
	var seen map[*types.Named]bool

	for {
		t = types.Unalias(t)

		if named, isNamed := t.(*types.Named); isNamed {
			if seen[named] {
				return dims
			}

			if seen == nil {
				seen = make(map[*types.Named]bool)
			}

			seen[named] = true
			t = named.Underlying()
			continue
		}

		switch elem := t.(type) {
		case *types.Array:
			dims = append(dims, elem.Len())
			t = elem.Elem()
		case *types.Slice:
			t = elem.Elem()
		case *types.Pointer:
			t = elem.Elem()
		case *types.Map:
			t = elem.Elem()
		case *types.Chan:
			t = elem.Elem()
		default:
			return dims
		}
	}
}

// nilArrayPtrSpecValue reports whether the i-th value of a var spec is a bare `nil` bound for a declared
// UNDEFINED pointer to an array. `var p *[N]T = nil` is the zero value spelled out, so visitValueSpec gives it
// the zero-value emission, which carries the lengths, in place of the dims-less `default` a nil renders.
func (v *Visitor) nilArrayPtrSpecValue(valueSpec *ast.ValueSpec, i int) bool {
	if i >= len(valueSpec.Values) || len(valueSpec.Values) != len(valueSpec.Names) || !v.identIsUniverseNilExpr(ast.Unparen(valueSpec.Values[i])) {
		return false
	}

	def := v.info.Defs[valueSpec.Names[i]]

	return def != nil && v.nilArrayPtrValueForTarget(def.Type()) != ""
}

// typedNilBoxAccessorFor is TypedNilBoxAccessor for a pointer of static type t. A pointer whose pointee chain
// holds an array passes those lengths, `OrTypedNil(4L)`, so a NULL box crosses into `any` as the typed nil that
// carries them (ж<T>.NilBoxOfDims) rather than the dims-less one. The boundary is the one place every nil
// pointer reaches whatever produced it: a struct field, a slice, array or map element, a map miss and a channel
// receive are all `default` where they are minted, and no declaration can stamp them. Every other pointer keeps
// the bare accessor, byte for byte.
//
// A pointer that reaches a map whose key holds arrays passes the key's lengths first, `OrTypedNilKeyDims([2L])`,
// for nilArrayPtrValue's reason. A pointer to a func type passes its signature (pointeeSigDims).
func typedNilBoxAccessorFor(t types.Type) string {
	if signature := pointeeSigDims(t); signature != "" {
		return "OrTypedNil(\"" + signature + "\")"
	}

	dims := nilArrayPtrDims(t)

	if keyDims := nilArrayPtrKeyDims(t); len(keyDims) > 0 {
		args := "[" + dimsLiteralArgs(keyDims) + "]"

		if len(dims) > 0 {
			args += ", " + dimsLiteralArgs(dims)
		}

		return "OrTypedNilKeyDims(" + args + ")"
	}

	if len(dims) == 0 {
		return TypedNilBoxAccessor
	}

	return "OrTypedNil(" + dimsLiteralArgs(dims) + ")"
}

// dimsLiteralArgs renders dims as the C# `long` literal list the stamped forms take (`4L, 8L`), or
// "" for none. `long` for the reason nilArrayPtrValue gives.
func dimsLiteralArgs(dims []int64) string {
	rendered := make([]string, len(dims))

	for i, dim := range dims {
		rendered[i] = strconv.FormatInt(dim, 10) + "L"
	}

	return strings.Join(rendered, ", ")
}
