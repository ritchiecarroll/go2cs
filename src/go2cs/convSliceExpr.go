// convSliceExpr.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func (v *Visitor) convSliceExpr(sliceExpr *ast.SliceExpr) string {
	if sliceExpr.High != nil {
		v.markBoundedArrayView(sliceExpr.X)
	}

	// A byte view over a reference-bearing struct, sliced as a direct argument of copy (goImageCopyView.go).
	if view, ok := v.goImageCopySlice(sliceExpr); ok {
		return view
	}

	// A byte view of a struct with no address that the function is finished with (goImageFinishedStruct.go).
	if view, ok := v.goImageFinishedView(sliceExpr); ok {
		return view
	}

	// An array field reached through a local reinterpreted from unsafe.Pointer slices through the field's
	// view, which is a native window when the struct lies in native memory (see fieldAccess.go).
	if selectorExpr, ok := ast.Unparen(sliceExpr.X).(*ast.SelectorExpr); ok {
		if box, ok := v.fieldAccessArrayField(selectorExpr); ok {
			return v.anonymousArrayBoxSlice(box, sliceExpr)
		}

		// An array member of an index of a marked C struct slices through the element's box (cgoStructIndexSites.go).
		if box, ok := v.cgoStructIndexArrayMember(selectorExpr); ok {
			return v.anonymousArrayBoxSlice(box, sliceExpr)
		}
	}

	// The explicit dereference of a field view, sliced: `(*p)[lo:hi]` slices the array p names in place, which is
	// `p[lo:hi]`. The view has no array<T> for the dereference to return (nativeFieldArrayView.go, part C).
	if star, ok := ast.Unparen(sliceExpr.X).(*ast.StarExpr); ok {
		if _, isView := v.nativeFieldArrayViewPointer(star.X); isView {
			through := *sliceExpr
			through.X = star.X

			return v.convSliceExpr(&through)
		}
	}

	// A parameter a view may reach slices through its box, the window of the array it names, never through its
	// value (arrayViewParams.go). A view of a field's bytes over a root with no address has no window, and refuses
	// by name there.
	if v.isArrayViewParam(sliceExpr.X) {
		return v.anonymousArrayBoxSlice(v.arrayViewParamBox(sliceExpr.X), sliceExpr)
	}

	// A slice of a pointer-to-array CONVERSION, `(*[N]T)(p)[lo:hi]`, reads the memory p names, and it is
	// recognized by its AST and type, not by the emitted text. The forms that wrap the conversion — extra
	// parentheses, `((*[N]T)(p))[lo:hi]`, and an explicit dereference, `(*(*[N]T)(p))[lo:hi]` (slicing the
	// array a pointer names is slicing through the pointer) — are the same view (sqlite-cs S20: rendered whole,
	// the box slice read a [1<<50-1]byte array as a value and overflowed).
	viewConv := v.pointerArrayViewConversion(sliceExpr.X)
	var ident string

	// An unsafe.Pointer operand, basic or defined, takes the view door, which receives the pointer itself
	// (arrayPointerViewDoor.go). A conversion another route renders whole keeps that route and is sliced below.
	// What the doors decline over an unsafe.Pointer operand, sliced with a high bound inside a function, is refused
	// by name: it was lowered to a span that COPIED the memory, so a write through it never reached the original (W12
	// retired that lowering). Any other operand is not a raw-memory view and falls through: `(*[8]byte)(s)[2:6]`, Go
	// 1.17's slice-to-array-pointer conversion, aliases s like any slice (NamedUnsafePointerArrayView pins the write).
	if viewConv != nil {
		if door, ok := v.arrayPointerViewDoor(sliceExpr); ok {
			return door
		}

		if v.inFunction && sliceExpr.High != nil && v.conversionOperandIsUnsafePointer(viewConv) &&
			!v.arrayPointerConversionKeepsItsRoute(viewConv) {
			if refusal, ok := v.managedSliceViewRefusal(sliceExpr, viewConv); ok {
				return refusal
			}

			return v.unaliasedSliceViewRefusal(sliceExpr, viewConv)
		}
	}

	// A slice of an array held inline (a go.arrays member, which has no slice face of its own) is cut from the whole
	// array as a slice over the struct's own storage; the bounds below apply to it as to any slice.
	if ident == "" && v.isInlineArrayExpr(sliceExpr.X) {
		ident, _ = v.inlineArraySliceBase(sliceExpr.X)
	}

	if ident == "" {
		ident = v.convExpr(sliceExpr.X, nil)
	}

	// A sub-slice of a CONSTRAINED TYPE PARAMETER (`s[lo:hi]` / `s[lo:hi:max]` where s is
	// `S ~[]E`) must yield S again, sharing backing — Go's named-slice sub-slice semantics
	// (pdqsort's recursion assigns it back to S-typed values, CS0266). golib's
	// subslice<S, E>/subslice3<S, E> reconstruct via S.Wrap; the type arguments are emitted
	// explicitly (E is constraint-only — C# cannot infer it).
	if tp, ok := types.Unalias(v.info.TypeOf(sliceExpr.X)).(*types.TypeParam); ok {
		if sliceType := typeParamSliceCore(tp); sliceType != nil {
			// NO BOUND IS A SENTINEL. An omitted LOW is emitted as the 0 it means — Go's `s[:h]` IS
			// `s[0:h]` — and an omitted HIGH selects the two-argument `subslice` overload rather than
			// travelling as -1. Both bounds used to default to "-1", which made `s[i:]` and `s[i:-1]`
			// the same call and (worse) made golib clamp every negative low to 0, so Go's panic for a
			// negative index never fired: slices' TestInsertPanics and TestReplacePanics measured
			// exactly that, since `slices.Insert`/`Replace` open with `_ = s[i:]` / `_ = s[i:j]` as
			// their bounds check. A three-index expression always carries its high bound (Go's
			// grammar requires it), so subslice3 keeps three real arguments.
			low, high, max := "0", "", ""

			if sliceExpr.Low != nil {
				low = v.sliceBoundOperand(sliceExpr.Low)
			}

			if sliceExpr.High != nil {
				high = v.sliceBoundOperand(sliceExpr.High)
			}

			if sliceExpr.Max != nil {
				max = v.sliceBoundOperand(sliceExpr.Max)
			}

			elemType := convertToCSTypeName(v.getAliasQualifiedTypeName(sliceType.Elem(), false))

			if sliceExpr.Max != nil {
				return fmt.Sprintf("builtin.subslice3<%s, %s>(%s, %s, %s, %s)", getSanitizedIdentifier(tp.Obj().Name()), elemType, ident, low, high, max)
			}

			if sliceExpr.High == nil {
				return fmt.Sprintf("builtin.subslice<%s, %s>(%s, %s)", getSanitizedIdentifier(tp.Obj().Name()), elemType, ident, low)
			}

			return fmt.Sprintf("builtin.subslice<%s, %s>(%s, %s, %s)", getSanitizedIdentifier(tp.Obj().Name()), elemType, ident, low, high)
		}

		// A sub-slice of a `string | []byte` UNION-constrained value goes through the Range
		// indexer of golib's self-referential IByteSeq<TSelf, T>, which is what getGenericDefinition
		// emits as this parameter's constraint (`where bytes : IByteSeq<bytes, byte>`,
		// constraintOperations). That indexer returns TSelf — the type parameter ITSELF — which is
		// exactly how Go types the expression, so the value already assigns back to / passes as /
		// returns as `bytes` (time format_rfc3339) and spreads or converts through the constraint's
		// own members (encoding/json's `src[lo:hi]...`, bytealg's `string(s[i:j])`). No conversion
		// is emitted: the range expression IS the type parameter, and `s = s[19..]` reads as the Go
		// does. A 3-index slice cannot occur on a string-including union (Go forbids it on strings),
		// so only the range forms take this route.
		if typeParamIsStringByteUnion(tp) && !sliceExpr.Slice3 {
			// A bound the Range cannot carry exactly takes IByteSeq's own slice members instead, which
			// return TSelf too (see sliceBoundsNeedMethod).
			if call, ok := v.sliceMethodCall(ident, sliceExpr); ok {
				return call
			}

			var inner string

			switch {
			case sliceExpr.Low == nil && sliceExpr.High == nil:
				inner = ident + "[..]"
			case sliceExpr.High == nil:
				inner = ident + "[" + v.getRangeIndexer(sliceExpr.Low) + "..]"
			case sliceExpr.Low == nil:
				inner = ident + "[.." + v.getRangeIndexer(sliceExpr.High) + "]"
			default:
				inner = ident + "[" + v.getRangeIndexer(sliceExpr.Low) + ".." + v.getRangeIndexer(sliceExpr.High) + "]"
			}

			return inner
		}
	}

	// A slice of a POINTER-TO-ARRAY (`p[lo:hi:max]`, p of type `*[N]T`) auto-derefs in Go. A NAMED
	// array's box is sliced through its wrapper, `p.Value`; an ANONYMOUS array's box is sliced through
	// golib's pointer-to-array slice methods, `p.slice(…)` (see anonymousArrayBoxSlice). A
	// `(*[N]T)(ptr)` pointer-CAST view is taken above, by a view door or a refusal, wherever it is sliced
	// with a high bound inside a function. A deref-aliased pointer PARAMETER or RECEIVER is
	// EXCLUDED: it is emitted as the array value itself (`ref array<T> p` / `ref pageBits b`), which
	// is sliced directly — a `~` on it would deref a non-pointer (CS0023).
	if xType := v.getType(sliceExpr.X, false); xType != nil {
		if ptr, ok := xType.Underlying().(*types.Pointer); ok {
			if _, isArr := ptr.Elem().Underlying().(*types.Array); isArr {
				if v.exprIsDerefAliasedPointer(sliceExpr.X) {
					// A deref-aliased pointer PARAMETER/RECEIVER is the pointed-to value, not a box.
					// For a NAMED array type (`*pageBits` → `ref pageBits b`) that value is the wrapper,
					// which has no slice/range members — reach its underlying `array<T>` via `.Value`
					// (`b.Value[..]`). For an ANONYMOUS array (`*[N]T` → `ref array<T> p`) the value IS the
					// `array<T>`, sliced directly. A `~` on either would deref a non-pointer (CS0023). The
					// property is the wrapper's own, so a type named Value spells it NamedWrapperValue.
					if _, isNamed := ptr.Elem().(*types.Named); isNamed {
						ident += "." + v.wrapperValueMember(ptr.Elem())
					}
				} else {
					// A pointer-to-array BOX (a local, field, or call result) is sliced through the box. A
					// NAMED array's wrapper carries the slice members itself (both array templates, the view
					// one included), and it is reached as the box's REF accessor, `p.Value`, never the
					// dereference `(~p)`. `~` returns the wrapper BY VALUE, and the wrapper allocates its
					// backing lazily, so `(~p).Value[..][i] = x` materialized the backing in a COPY and the
					// write was lost (runtime's mpallocbits_test.go `want[:][2] = 0x3e` read back 0). An
					// ANONYMOUS array (`*[N]T`) has no lazy backing, and its dereference shares the T[].
					//
					// A NAMED pointer type (`type P *[3]int`) is go2cs-gen's wrapper struct, not the box, so golib's
					// box slice methods do not bind on it (CS1929): it is sliced through its own deref, `p.Value`, as
					// the named array is, its member spelled through pointerWrapperMember (a type named Value; R7).
					// A receiver that is not a primary expression is parenthesized first: `(*A)(bpa)[1:4]`, bpa
					// of a defined `type BPA *A`, is the cast `(ж<A>)(bpa)`, and `.Value` would bind to `(bpa)`.
					_, isNamedPointer := types.Unalias(xType).(*types.Named)

					if _, isNamed := ptr.Elem().(*types.Named); isNamed || isNamedPointer {
						ident = v.sliceReceiver(ident, sliceExpr) + "." + v.pointerWrapperMember(xType, "Value")
					} else {
						return v.anonymousArrayBoxSlice(ident, sliceExpr)
					}
				}
			}
		} else if ptr, erased := v.paramPointerType(xType); erased {
			// An ERASED type parameter (`[P *[3]int]`) is its pointer's box, ж<[N]E>, so reached other than by the
			// parameter's own name, `ps[0][:]`, `(*pp)[1:]`, a call, a local `q := p`, it is sliced as a pointer-to-
			// array box is above, as an index of it is (convIndexExpr). The own name is the deref alias, the array
			// itself, and is sliced directly. The bare `ps[0][..]` sliced the box (CS0021).
			if _, isArr := ptr.Elem().Underlying().(*types.Array); isArr {
				if name, isBare := ast.Unparen(sliceExpr.X).(*ast.Ident); !isBare || !v.isDerefdPointerParamIdent(name) {
					// A NAMED array's wrapper carries the slice members, reached as the box's Value.
					if _, isNamed := ptr.Elem().(*types.Named); isNamed {
						ident = v.sliceReceiver(ident, sliceExpr) + ".Value"
					} else {
						return v.anonymousArrayBoxSlice(ident, sliceExpr)
					}
				}
			}
		} else if ptr, ok := v.unerasedCorePointerType(xType); ok {
			// A type parameter with a core pointer type to an array (`[P ~*[3]int]`) is sliced through the interface's
			// Value, which names the array, so `p[:]` shares p's storage, as an index of p does (convIndexExpr). The
			// bare `p[..]` sliced P itself (CS0021).
			if _, isArr := ptr.Elem().Underlying().(*types.Array); isArr {
				ident = v.sliceReceiver(ident, sliceExpr) + ".Value"
			}
		}
	}

	// sliceExpr[:] => sliceExpr[..]
	if sliceExpr.Low == nil && sliceExpr.High == nil && !sliceExpr.Slice3 {
		return ident + "[..]"
	}

	// A 2-index expression with a bound the Range cannot carry exactly calls golib's slice method, which
	// checks the full value with Go's codes (S-c R1-A):
	//      s[i:j] => s.slice(i, j)      s[:n] => s.slice(0, n)      str[i:] => str.slice(i)
	// The receiver is exactly the expression the Range would have indexed (`(~p)`, a named array's `.Value`,
	// a deref-aliased parameter), so every receiver the Range reached has the method.
	if !sliceExpr.Slice3 {
		if call, ok := v.sliceMethodCall(ident, sliceExpr); ok {
			return call
		}
	}

	// sliceExpr[Low:] => sliceExpr[Low..]
	if sliceExpr.Low != nil && sliceExpr.High == nil && !sliceExpr.Slice3 {
		return ident + "[" + v.getRangeIndexer(sliceExpr.Low) + "..]"
	}

	// sliceExpr[:High] => sliceExpr[..High]
	if sliceExpr.Low == nil && sliceExpr.High != nil && !sliceExpr.Slice3 {
		return ident + "[.." + v.getRangeIndexer(sliceExpr.High) + "]"
	}

	// sliceExpr[Low:High] => sliceExpr[Low..High]
	if sliceExpr.Low != nil && sliceExpr.High != nil && !sliceExpr.Slice3 {
		return ident + "[" + v.getRangeIndexer(sliceExpr.Low) + ".." + v.getRangeIndexer(sliceExpr.High) + "]"
	}

	// sliceExpr[:High:Max] => sliceExpr.slice(0, High, Max). Go's omitted low IS 0, and golib's 3-index
	// `.slice(nint low, nint high, nint max)` has no sentinel (S-c R1-A): the -1 this emitted before read
	// as "omitted" only because the method it called treated a RUNTIME -1 the same way, which let
	// `s[neg:2:5]` slice silently. The method takes nint, so a High/Max bound of a wide integer
	// (uintptr/uint/…) is cast to nint (CS1503 otherwise — runtime/mprof `stk[:b.nstk:b.nstk]` with a
	// uintptr b.nstk); see sliceBoundOperand.
	if sliceExpr.Low == nil && sliceExpr.High != nil && sliceExpr.Slice3 {
		return ident + ".slice(0, " + v.sliceBoundOperand(sliceExpr.High) + ", " + v.sliceBoundOperand(sliceExpr.Max) + ")"
	}

	// sliceExpr[Low:High:Max] => sliceExpr.slice(Low, High, Max)
	if sliceExpr.Low != nil && sliceExpr.High != nil && sliceExpr.Slice3 {
		return ident + ".slice(" + v.sliceBoundOperand(sliceExpr.Low) + ", " + v.sliceBoundOperand(sliceExpr.High) + ", " + v.sliceBoundOperand(sliceExpr.Max) + ")"
	}

	expr := v.getPrintedNode(sliceExpr)
	v.showWarning("@convSliceEpr - Failed to convert 'ast.SliceExpr' format %s", expr)
	return fmt.Sprintf("/* %s */", expr)
}

// anonymousArrayBoxSlice renders a slice of an ANONYMOUS pointer-to-array box (`p[lo:hi:max]`, p a
// `*[N]T` local, field or call result) as golib's pointer-to-array slice methods, every form a call:
//
//	p[:] => p.slice()    p[lo:] => p.slice(lo)    p[:hi] => p.slice(0, hi)    p[lo:hi] => p.slice(lo, hi)
//	p[lo:hi:max] => p.slice(lo, hi, max)          p[:hi:max] => p.slice(0, hi, max)
//
// The dereference `(~p)` this replaced cannot reach an array in NATIVE memory: Go's `*[N]T` there
// points at bare elements with no header, so the box has no `array<T>` to return and refuses by name
// -- os's createMountPoint, `(*[0xffff]uint16)(unsafe.Pointer(&buf.PathBuffer[0]))[:n:n]` over a
// reparse buffer viewed through unsafe.Pointer. The methods ask the box for its native window first
// and slice that, checked against the array's length with Go's array texts ("with length"); every
// other box is dereferenced exactly as before. Each bound is nint at its full value, as the
// sentinel-free slice methods take it (sliceBoundOperand), so a constant bound no longer travels
// as an int Range. A receiver that is not a primary expression (a C# cast, a unary or binary operand)
// is parenthesized, which the `(~p)` wrapper used to do for it (sliceReceiver).
func (v *Visitor) anonymousArrayBoxSlice(ident string, sliceExpr *ast.SliceExpr) string {
	ident = v.sliceReceiver(ident, sliceExpr)
	low := "0"

	if sliceExpr.Low != nil {
		low = v.sliceBoundOperand(sliceExpr.Low)
	}

	switch {
	case sliceExpr.Slice3:
		return fmt.Sprintf("%s.slice(%s, %s, %s)", ident, low, v.sliceBoundOperand(sliceExpr.High), v.sliceBoundOperand(sliceExpr.Max))
	case sliceExpr.High != nil:
		return fmt.Sprintf("%s.slice(%s, %s)", ident, low, v.sliceBoundOperand(sliceExpr.High))
	case sliceExpr.Low != nil:
		return fmt.Sprintf("%s.slice(%s)", ident, low)
	default:
		return ident + ".slice()"
	}
}

// sliceReceiver parenthesizes a pointer-to-array box receiver that is not a primary expression (a C# cast, a unary or
// binary operand), so that the member a slice appends to it, `.slice(…)` or a named array's `.Value`, binds to the
// whole receiver. A type assertion renders as a postfix call, `x._<ж<array<T>>>()`, already a primary expression.
func (v *Visitor) sliceReceiver(ident string, sliceExpr *ast.SliceExpr) string {
	x := ast.Unparen(sliceExpr.X)
	_, isTypeAssert := x.(*ast.TypeAssertExpr)

	if !isTypeAssert && v.needsParentheses(x) || strings.HasPrefix(ident, "(") && !isFullyParenthesized(ident) {
		return "(" + ident + ")"
	}

	return ident
}

// sliceElemArrayDims answers the element ARRAY dimensions of a slice type, outermost first, or nil
// when the type is not a slice whose element is an array, or a pointer that reaches an unnamed one.
//
// This is the static fact the emission used to drop. Go's `[][3]uint8` and `[][4]uint8` are one
// managed type, `slice<array<byte>>` -- an array's length is a constructor argument in the runtime,
// not a type parameter -- so the length survives only where a value can be OBSERVED to carry it. An
// empty slice carries nothing, which is why `reflect.TypeOf([][3]uint8{})` could not answer its own
// element length. Here the length is still known, and withSliceElemDims below records it.
func sliceElemArrayDims(t types.Type) []int64 {
	if t == nil {
		return nil
	}

	slice, ok := t.Underlying().(*types.Slice)

	if !ok {
		return nil
	}

	// A POINTER element records the flat list a typed nil pointer carries (nilPointeeDims), the list golib's Elem rule
	// hands down and observation answers for a live element: `[]*[4]int{nil}` cannot be observed. Only where the walk
	// reaches an UNNAMED array, since a named one says its own length and needs no record (`[]*quad{nil}` answers 4).
	if _, isPointer := types.Unalias(slice.Elem()).(*types.Pointer); isPointer {
		if !reachesUnnamedArray(slice.Elem()) {
			return nil
		}

		return nilPointeeDims(slice.Elem())
	}

	return arrayOfDims(slice.Elem(), underlyingOf)
}

// reachesUnnamedArray reports whether nilPointeeDims's walk of t meets an unnamed array before it stops: through
// pointers, slices, maps, channels and named arrays, as that walk goes.
func reachesUnnamedArray(t types.Type) bool {
	var seen map[*types.Named]bool

	for {
		t = types.Unalias(t)

		if named, isNamed := t.(*types.Named); isNamed {
			array, isArray := named.Underlying().(*types.Array)

			if !isArray || seen[named] {
				return false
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
			return true
		case *types.Slice:
			t = elem.Elem()
		case *types.Pointer:
			t = elem.Elem()
		case *types.Map:
			t = elem.Elem()
		case *types.Chan:
			t = elem.Elem()
		default:
			return false
		}
	}
}

// withSliceElemDims wraps a slice CREATION expression so its element array dimensions are recorded
// against the new slice's backing store, and answers the expression unchanged for every other type.
//
// Only creation sites are wrapped: a reslice shares its source's backing and inherits the record for
// free, so nothing needs to travel through slicing, ranging or assignment.
//
// A NAMED slice type (`type UUIDs []UUID`) is answered unchanged: its wrapper struct is not a
// `slice<T>`, so wrapping it cannot bind (CS0411), and returning `slice<T>` would drop the name its
// methods hang on. Its creation sites record against the inner `slice<T>` the wrapper's constructor
// takes instead -- `new UUIDs(GoReflect.WithElemDims(new UUID[]{…}.slice(), 16))` -- which is the
// backing the wrapper shares, and so the same record (see sliceElemDimsWrap).
func (v *Visitor) withSliceElemDims(exprResult string, t types.Type) string {
	if _, isNamed := types.Unalias(t).(*types.Named); isNamed {
		return exprResult
	}

	prefix, suffix := sliceElemDimsWrap(t)
	return withSliceKeyDims(prefix+exprResult+suffix, t)
}

// withMapDims wraps a map CREATION expression -- a literal or `make` -- so the array lengths its key and value
// types reach are recorded against the new map's store (GoReflect.WithMapElemDims / WithMapKeyDims), the map
// twin of withSliceElemDims, and answers the expression unchanged for every other type. `map[string][4]int{}`
// and `make(map[[8]byte]bool)` hold no entry to measure, and `array<T>` is the C# type of every [N]T, so the
// length is the map's static type and nothing else: TypeOf read `map[string][]int`. The walk is the flat one a
// nil pointer's pointee takes (nilPointeeDims): a slice, pointer, map or channel hands the lengths down and
// each array takes one, which is the list golib's Elem rule consumes.
//
// Only an UNNAMED map is wrapped, and only an expression that names its own type (`new map<K, V>…`): a
// defined map is a go2cs-gen wrapper, not `map<K, V>`, and a target-typed `new(…)` would leave the wrapper
// nothing to infer K and V from (CS0411). Both keep the observation answer they had.
func (v *Visitor) withMapDims(exprResult string, t types.Type) string {
	if t == nil {
		return exprResult
	}

	if _, isNamed := types.Unalias(t).(*types.Named); isNamed {
		return exprResult
	}

	mapType, isMap := types.Unalias(t).Underlying().(*types.Map)

	if !isMap || !strings.HasPrefix(exprResult, "new map<") {
		return exprResult
	}

	if dims := nilPointeeDims(mapType.Elem()); len(dims) > 0 {
		exprResult = "GoReflect.WithMapElemDims(" + exprResult + ", " + nintLiteralArgs(dims) + ")"
	}

	if dims := nilPointeeDims(mapType.Key()); len(dims) > 0 {
		exprResult = "GoReflect.WithMapKeyDims(" + exprResult + ", " + nintLiteralArgs(dims) + ")"
	}

	return exprResult
}

// nintLiteralArgs renders dims as the plain integer list the recording forms take (`4, 8`): their parameters are
// `params nint[]`, as WithElemDims's are.
func nintLiteralArgs(dims []int64) string {
	values := make([]string, len(dims))

	for i, dim := range dims {
		values[i] = strconv.FormatInt(dim, 10)
	}

	return strings.Join(values, ", ")
}

// sliceElemDimsWrap answers the text that opens and closes a GoReflect.WithElemDims wrapper around a
// creation expression of slice type t, or two empty strings when t records nothing. The composite
// literal renderer assembles its text in pieces and so needs the halves rather than a finished wrap.
func sliceElemDimsWrap(t types.Type) (prefix string, suffix string) {
	dims := sliceElemArrayDims(t)

	if len(dims) == 0 {
		return "", ""
	}

	values := make([]string, len(dims))

	for i, dim := range dims {
		values[i] = fmt.Sprintf("%d", dim)
	}

	return "GoReflect.WithElemDims(", ", " + strings.Join(values, ", ") + ")"
}

// sliceBoundsNeedMethod reports whether a 2-index slice expression must call golib's slice method rather
// than index with a C# Range (S-c R1-A, docs/phase4/DESIGN-slice-bounds-r1a.md §5). A Range narrows each
// bound with (int) before golib sees it and cannot carry a negative one, so a non-constant bound, or a
// constant that does not fit int32, reaches Go's check only through the method. A constant within int32
// survives the (int) exactly (Go rejects a negative constant bound at compile time), so such a site keeps
// its Range, byte for byte.
func (v *Visitor) sliceBoundsNeedMethod(sliceExpr *ast.SliceExpr) bool {
	for _, bound := range []ast.Expr{sliceExpr.Low, sliceExpr.High} {
		if bound == nil {
			continue
		}

		if _, fits := v.int32ConstantBound(bound); !fits {
			return true
		}
	}

	return false
}

// int32ConstantBound answers a slice bound's constant value and whether it is a constant that fits int32.
func (v *Visitor) int32ConstantBound(bound ast.Expr) (int64, bool) {
	tv, ok := v.info.Types[bound]

	if !ok || tv.Value == nil {
		return 0, false
	}

	value, exact := constant.Int64Val(constant.ToInt(tv.Value))

	return value, exact && value >= math.MinInt32 && value <= math.MaxInt32
}

// sliceMethodCall renders a 2-index slice expression as golib's sentinel-free slice method when
// sliceBoundsNeedMethod says so: `x.slice(lo)` for `x[lo:]`, `x.slice(lo, hi)` for `x[lo:hi]`, and
// `x.slice(0, hi)` for `x[:hi]`, since Go's omitted low IS 0. Each bound travels at its full value
// (sliceBoundOperand). A constant bound past int32 already renders as nint
// (`unchecked((nint)4294967301L)`), which the method takes as it is; the Range could not (CS0029).
func (v *Visitor) sliceMethodCall(ident string, sliceExpr *ast.SliceExpr) (string, bool) {
	if sliceExpr.Slice3 || (sliceExpr.Low == nil && sliceExpr.High == nil) || !v.sliceBoundsNeedMethod(sliceExpr) {
		return "", false
	}

	low := "0"

	if sliceExpr.Low != nil {
		low = v.sliceBoundOperand(sliceExpr.Low)
	}

	if sliceExpr.High == nil {
		return fmt.Sprintf("%s.slice(%s)", ident, low), true
	}

	return fmt.Sprintf("%s.slice(%s, %s)", ident, low, v.sliceBoundOperand(sliceExpr.High)), true
}

func (v *Visitor) getRangeIndexer(expr ast.Expr) string {
	if isIntegerLiteral(expr) {
		return v.convExpr(expr, nil)
	}

	return v.intCastOperand(expr, v.convExpr(expr, nil))
}

// intCastOperand wraps an already-converted expression in a C# `(int)` cast (for a slice bound, a
// shift count, …). A NAMED numeric operand's `num:` wrapper converts to every basic numeric, so it
// takes the same one cast, `(int)(x)`. A named numeric without those operators (one written over
// another package's named type, see namedNumericConvertsDirectly) converts only to its own base, so
// it casts through the underlying first: `(int)(nuint)(x)`.
// sliceBoundOperand converts a slice bound for golib's `.slice(low, high, max)` methods, which check it at its full
// value. Go `int` (C# nint) and the small integer kinds bind the methods over nint and are left uncast; a uint32 or an
// int64 does not convert implicitly (CS1503) and is cast to `nint`, which holds every value of either.
//
// A uint, uint64 or uintptr is passed as it is: `s.slice(0, n)`. It binds the overloads over golib's SliceBound, which
// keep a value at or above 2^63 apart from the negative number the same bits are, so the panic names Go's number
// (goPanicSliceAcapU). A named numeric is converted to its basic type first. The two kinds mix in one expression, since
// each bound converts by itself. A constant bound fits int, by Go's own rule.
func (v *Visitor) sliceBoundOperand(expr ast.Expr) string {
	converted := v.convExpr(expr, nil)
	exprType := v.getType(expr, false)

	if exprType == nil {
		return converted
	}

	if basic, ok := exprType.Underlying().(*types.Basic); ok {
		switch basic.Kind() {
		case types.Uint, types.Uint64, types.Uintptr:
			if tv := v.info.Types[expr]; tv.Value != nil {
				return v.numericCastOperand(expr, converted, "nint")
			}

			if _, isBasic := types.Unalias(exprType).(*types.Basic); isBasic {
				return converted
			}

			return v.numericCastOperand(expr, converted, "uint64")
		case types.Uint32, types.Int64:
			return v.numericCastOperand(expr, converted, "nint")
		}
	}

	// An integer TYPE PARAMETER bound (klauspost/compress's `b[i:]` over `I Indexer`) has no conversion of its own
	// (CS1503). One that can be a wide unsigned type asks golib, which knows the type argument's sign.
	if tp, ok := types.Unalias(exprType).(*types.TypeParam); ok && typeParamIsInteger(tp) {
		if typeSetHasWideUnsigned(tp) {
			return "global::go.golib.SliceBound.Of(" + converted + ")"
		}

		return v.numericCastOperand(expr, converted, "nint")
	}

	return converted
}

// fullValueIndexOperand renders an index whose consumer bounds-checks it BEFORE any narrowing, so
// the index keeps its full value, as Go's does: a string VARIABLE's indexers (int, nint and ulong),
// the golib element-address overloads `Ꮡ(x, i)` (int, nint and ulong), and the string-literal byte
// helper `LiteralByteAt`. An UNSIGNED index (uint/uint32/uint64/uintptr, named or not) is emitted
// BARE and binds the `ulong` overload, and a signed int64 takes `(nint)`, since long→nint does not
// convert implicitly. The `(int)` narrowing it replaced TRUNCATED: `s[uint64(1<<32+5)]` read s[5],
// and `&a[i]` at that index addressed a[5], where Go panics with the value and the length
// (goPanicIndex / goPanicIndexU).
func (v *Visitor) fullValueIndexOperand(expr ast.Expr) string {
	converted := v.convExpr(expr, nil)

	if exprType := v.getType(expr, false); exprType != nil {
		if basic, ok := exprType.Underlying().(*types.Basic); ok && basic.Kind() == types.Int64 {
			// A NAMED int64 without the basic operators converts through its OWN underlying
			// first; a `num:` wrapper takes the one cast (the intCastOperand rule).
			if named, isNamed := exprType.(*types.Named); isNamed && !namedNumericConvertsDirectly(named) {
				return fmt.Sprintf("(nint)(%s)(%s)", v.getCSharpTypeName(basic), converted)
			}

			return fmt.Sprintf("(nint)(%s)", converted)
		}

		if operand, ok := v.typeParamIndexOperand(exprType, converted); ok {
			return operand
		}
	}

	return converted
}

// typeParamIndexOperand renders an index whose type is an integer TYPE PARAMETER, which has no C# conversion to nint and
// binds no indexer (CS1503). golib's ConvertToUInt64 bridge narrows it. One that can be a wide unsigned type goes through
// SliceBound.Index, which keeps the number for the panic: `at(s, ^uint64(0)-10)` read `[-11]` where Go names
// `[18446744073709551605] with length 3`.
func (v *Visitor) typeParamIndexOperand(exprType types.Type, converted string) (string, bool) {
	tp, ok := types.Unalias(exprType).(*types.TypeParam)

	if !ok || !typeParamIsInteger(tp) {
		return "", false
	}

	if typeSetHasWideUnsigned(tp) {
		return "global::go.golib.SliceBound.Index(" + converted + ")", true
	}

	return fmt.Sprintf("(nint)(builtin.ConvertToUInt64<%s>(%s))", v.getCSharpTypeName(tp), converted), true
}

func (v *Visitor) intCastOperand(expr ast.Expr, converted string) string {
	return v.numericCastOperand(expr, converted, "int")
}

// numericCastOperand is intCastOperand's rule for a C# integer target of the caller's choosing
// (`int` for a slice-range bound, `nint` for a 3-index bound).
func (v *Visitor) numericCastOperand(expr ast.Expr, converted, csType string) string {
	if named, ok := v.getType(expr, false).(*types.Named); ok && !namedNumericConvertsDirectly(named) {
		if basic, ok := named.Underlying().(*types.Basic); ok && basic.Info()&types.IsNumeric != 0 {
			return fmt.Sprintf("(%s)(%s)(%s)", csType, v.getCSharpTypeName(basic), converted)
		}
	}

	// A numeric TYPE PARAMETER operand — internal/trace's `dataTable[EI ~uint64]` shifting by
	// `id % 8` (the shift COUNT is coerced to int here) — has no C# cast to int (a constrained
	// type parameter is not directly convertible). Route through golib's ConvertToUInt64<T> bridge
	// (the E(100) integer-type-param family), then narrow — the same shape as the slice-index cast.
	if tp, ok := types.Unalias(v.getType(expr, false)).(*types.TypeParam); ok && typeParamIsInteger(tp) {
		return fmt.Sprintf("(%s)(builtin.ConvertToUInt64<%s>(%s))", csType, v.getCSharpTypeName(tp), converted)
	}

	return castOf(csType, converted)
}

func isIntegerLiteral(expr ast.Expr) bool {
	if basicLit, ok := expr.(*ast.BasicLit); ok {
		if basicLit.Kind == token.INT {
			return true
		}
	}

	return false
}

// managedSliceViewRefusal renders a Go slice view `(*[N]T)(p)[lo:hi:max]` over a MANAGED element T
// (csManagedField) as a REFUSAL BY NAME at the site. A view over the address would read the pointed-at
// memory as T values, and for a managed T those are object references: the words behind p would become
// fabricated managed references (C# says CS8500). Where the pair DOES alias (a Go pointer to an identical
// element type) the conversion already took arrayPointerAliasEmission's door upstream and never reaches
// here; everything managed that does reach it is a pair no door can serve. runtime's itabInit is the
// measured case and the corpus's only one: its `(*[1 << 16]unsafe.Pointer)(unsafe.Pointer(&m.Fun[0]))[:ni:ni]`
// views uintptr words as unsafe.Pointer, which is a class here, and the function is unreachable in the
// managed model. A refusal is diagnosable where a fabricated reference is not. It is checked before
// unaliasedSliceViewRefusal, so a managed element keeps this, more specific, text (StdLibInternalAbi pins it).
func (v *Visitor) managedSliceViewRefusal(sliceExpr *ast.SliceExpr, viewBase ast.Expr) (string, bool) {
	xType := v.info.TypeOf(viewBase)

	if xType == nil {
		return "", false
	}

	ptr, ok := types.Unalias(xType).(*types.Pointer)

	if !ok {
		return "", false
	}

	arr, ok := types.Unalias(ptr.Elem()).(*types.Array)

	if !ok || !csManagedField(arr.Elem(), 0) {
		return "", false
	}

	elemName := convertToCSTypeName(v.getAliasQualifiedTypeName(arr.Elem(), false))
	position := v.fset.Position(sliceExpr.Pos())

	reason := fmt.Sprintf("go2cs: a slice view (*[N]%s)(p)[...] over a managed element has no managed aliasing pair (%s:%d)",
		types.TypeString(arr.Elem(), types.RelativeTo(v.pkg)), filepath.Base(position.Filename), position.Line)

	return fmt.Sprintf("(false ? default(slice<%s>) : throw %s(%s))", elemName, v.golibCall("panic"), strconv.Quote(reason)), true
}

// unaliasedSliceViewRefusal renders a slice view `(*A)(p)[lo:hi]` that no view door takes and no other route
// renders as a REFUSAL BY NAME at the site, and says so at conversion time. Such a view was lowered to
// `new slice<E>(new ReadOnlySpan<E>((E*)…, n))`, whose constructor COPIES: a read saw what Go sees, and a write
// through the slice never reached the memory. The doors take every operand Go can write today, an unsafe.Pointer
// basic or defined (W12), so what is left is an operand that holds a FromRef mint (no Go operand mints one into a
// view since W11) or an element no door admits. Neither has a producer in the standard library or the Target Atlas
// top 25; a refusal keeps a new one loud instead of silently wrong.
func (v *Visitor) unaliasedSliceViewRefusal(sliceExpr *ast.SliceExpr, conversion *ast.CallExpr) string {
	pointer := types.Unalias(v.info.TypeOf(conversion)).Underlying().(*types.Pointer)
	array := pointer.Elem().Underlying().(*types.Array)
	elemName := convertToCSTypeName(v.getAliasQualifiedTypeName(array.Elem(), false))
	position := v.fset.Position(sliceExpr.Pos())

	reason := fmt.Sprintf("go2cs: a slice view (*[N]%s)(p)[...] cannot share its operand's memory (%s:%d)",
		types.TypeString(array.Elem(), types.RelativeTo(v.pkg)), filepath.Base(position.Filename), position.Line)

	v.showWarning("a slice of a pointer-to-array conversion at line %d cannot share its operand's memory: it is refused at run time", position.Line)

	return fmt.Sprintf("(false ? default(slice<%s>) : throw %s(%s))", elemName, v.golibCall("panic"), strconv.Quote(reason))
}

// constraintTermTypes lists an interface's type terms the way go/types forms its type set, so every type-set
// predicate below reads one population. A term that is itself an INTERFACE, written in a union (`interface{
// Integer | Float }`, golang.org/x/exp/constraints' spelling) or embedded alone (`interface{ Ints }`), gives its
// own terms, recursively; an embedded interface with none (a method set, `comparable`) gives nothing. The type
// set of several embedded elements is their INTERSECTION: `interface{ ~complex128 | ~string; Cplx }` holds the complex
// type alone. A UNION with an unrestricted term (`any | string`) admits every type, so it gives nothing either: a
// predicate answered from the terms beside the `any` would refuse what Go takes.
func constraintTermTypes(iface *types.Interface) []types.Type {
	terms := constraintTerms(iface, 0)
	result := make([]types.Type, 0, len(terms))

	for _, term := range terms {
		result = append(result, term.typ)
	}

	return result
}

// constraintTerm is one type of a type set, `~T` where tilde is set.
type constraintTerm struct {
	typ   types.Type
	tilde bool
}

func constraintTerms(iface *types.Interface, depth int) []constraintTerm {
	if depth > 16 {
		return nil
	}

	termsOf := func(t types.Type, tilde bool) []constraintTerm {
		if inner, ok := t.Underlying().(*types.Interface); ok {
			return constraintTerms(inner, depth+1)
		}

		return []constraintTerm{{t, tilde}}
	}

	var terms []constraintTerm

	for i := range iface.NumEmbeddeds() {
		var element []constraintTerm

		switch et := iface.EmbeddedType(i).(type) {
		case *types.Union:
			for j := range et.Len() {
				// An interface in a union has no methods (the spec forbids it), so one without terms is `any`.
				term := termsOf(et.Term(j).Type(), et.Term(j).Tilde())

				if len(term) == 0 {
					element = nil
					break
				}

				element = append(element, term...)
			}
		default:
			element = termsOf(et, false)
		}

		if len(terms) == 0 {
			terms = element
		} else if len(element) > 0 {
			terms = intersectConstraintTerms(terms, element)
		}
	}

	return terms
}

// narrowedConstraintTerms is the terms of an interface that several of its lines restrict together, nil for any other.
func narrowedConstraintTerms(iface *types.Interface) []constraintTerm {
	restricting := 0

	for i := range iface.NumEmbeddeds() {
		if len(constraintTerms(types.NewInterfaceType(nil, []types.Type{iface.EmbeddedType(i)}), 0)) > 0 {
			restricting++
		}
	}

	if restricting < 2 {
		return nil
	}

	return constraintTerms(iface, 0)
}

// constraintNarrowedTo is the interface of the embedded elements an interface literal lists up to and including last, nil where
// no two of them restrict one another.
func (v *Visitor) constraintNarrowedTo(interfaceType *ast.InterfaceType, last *ast.Field) *types.Interface {
	iface, ok := v.info.TypeOf(interfaceType).(*types.Interface)

	if !ok {
		return nil
	}

	var elements []types.Type

	for _, field := range interfaceType.Methods.List {
		if len(field.Names) > 0 {
			continue
		}

		if len(elements) == iface.NumEmbeddeds() {
			return nil
		}

		elements = append(elements, iface.EmbeddedType(len(elements)))

		if field == last {
			break
		}
	}

	if narrowed := types.NewInterfaceType(nil, elements); narrowedConstraintTerms(narrowed) != nil {
		return narrowed
	}

	return nil
}

// intersectConstraintTerms is the types both lists admit: `~T` and `T` have T in common, `~T` and `~T` the whole `~T`. Two
// lists with nothing in common are a type set no type argument meets, so the function is never called; they stay side by
// side, for no terms at all would read as a constraint that admits every type.
func intersectConstraintTerms(left, right []constraintTerm) []constraintTerm {
	var common []constraintTerm

	for _, l := range left {
		for _, r := range right {
			switch {
			case types.Identical(l.typ, r.typ):
				common = append(common, constraintTerm{l.typ, l.tilde && r.tilde})
			case l.tilde && !r.tilde && types.Identical(l.typ.Underlying(), r.typ.Underlying()):
				common = append(common, r)
			case r.tilde && !l.tilde && types.Identical(l.typ.Underlying(), r.typ.Underlying()):
				common = append(common, l)
			}
		}
	}

	if len(common) == 0 {
		return append(slices.Clone(left), right...)
	}

	return common
}

// typeParamTermTypes is constraintTermTypes over a type parameter's constraint; nil when it has none.
func typeParamTermTypes(tp *types.TypeParam) []types.Type {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	return constraintTermTypes(iface)
}

// typeParamSliceCore returns the slice CORE type of a type parameter constrained `~[]E` (all of
// the constraint's type-set terms share the []E underlying), or nil. A type parameter's
// Underlying() is its constraint INTERFACE — the core type lives in its type terms.
func typeParamSliceCore(tp *types.TypeParam) *types.Slice {
	var core *types.Slice

	for _, term := range typeParamTermTypes(tp) {
		s, ok := term.Underlying().(*types.Slice)

		if !ok {
			return nil
		}

		core = s
	}

	return core
}

// typeParamIsInteger reports whether every term of the type parameter's constraint type-set has
// an INTEGER underlying (`~int32 | ~int64` — rand.N's intType, reflect rangeNum's sets, and
// golang.org/x/exp/constraints' Integer, reached through Signed | Unsigned). Such a parameter
// routes Go conversions through golib's runtime-typed ConvertToType/ConvertToUInt64 (no C# cast
// exists to/from a type parameter).
func typeParamIsInteger(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if basic, ok := term.Underlying().(*types.Basic); !ok || basic.Info()&types.IsInteger == 0 {
			return false
		}
	}

	return len(terms) > 0
}

// typeSetHasWideUnsigned reports whether a type argument can be a uint, a uint64 or a uintptr, whose value need not fit
// an int.
func typeSetHasWideUnsigned(tp *types.TypeParam) bool {
	for _, term := range typeParamTermTypes(tp) {
		if basic, ok := term.Underlying().(*types.Basic); ok {
			switch basic.Kind() {
			case types.Uint, types.Uint64, types.Uintptr:
				return true
			}
		}
	}

	return false
}

// typeParamIsNumericWithFloat reports whether every term of the type parameter's constraint type-set has a
// NUMERIC basic underlying (integer or float) and at least one is a FLOAT (`int | float64`, math/big's
// calibrate_test csv[T], a Number built from Integer | Float). A conversion of such a value to a float basic
// routes through golib's ConvertToFloat64/ConvertToFloat32, the float siblings of ConvertToUInt64; an
// integer-only set keeps its own route (typeParamIsInteger).
func typeParamIsNumericWithFloat(tp *types.TypeParam) bool {
	hasFloat := false

	for _, term := range typeParamTermTypes(tp) {
		basic, ok := term.Underlying().(*types.Basic)

		if !ok || basic.Info()&(types.IsInteger|types.IsFloat) == 0 {
			return false
		}

		if basic.Info()&types.IsFloat != 0 {
			hasFloat = true
		}
	}

	return hasFloat
}

// typeParamIsRealNumeric reports whether every term of the type parameter's constraint type-set has an
// integer or float basic underlying (`~int32 | ~int64`, `~int32 | ~float64`, `~float32 | ~float64`). Go types
// an untyped constant that meets such a parameter AS the parameter, and golib's ConvertToType<T> has an
// overload for every constant it can be (long, ulong, double), so the constant is materialized through it. A
// complex term is not real: Go converts no integer or float VALUE to it, so the conversions keyed on this
// predicate never name one. A constant asks typeParamIsNumeric instead.
func typeParamIsRealNumeric(tp *types.TypeParam) bool {
	return typeParamIsInteger(tp) || typeParamIsNumericWithFloat(tp)
}

// typeParamIsNumeric reports whether every term of the type parameter's constraint type-set has an integer, float
// or COMPLEX basic underlying (`~complex64 | ~complex128`, or samber/lo's Sum[T Float | Integer | Complex]). Go
// types an untyped constant that meets such a parameter AS the parameter, `var sum T = 0` or `v == 1`, and golib's
// ConvertToType<T> builds it for every kind such a set holds, a defined complex type's through go2cs-gen's
// IGoComplexWrapper.
func typeParamIsNumeric(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if basic, ok := term.Underlying().(*types.Basic); !ok || basic.Info()&types.IsNumeric == 0 {
			return false
		}
	}

	return len(terms) > 0
}

// typeParamIsString reports whether every term of the type parameter's constraint type-set has a string
// underlying (`~string`, `string`, a named `interface{ ~string }`, one reached through another named
// interface or beside `comparable`, or one that also lists methods). Go types an untyped string constant that
// meets such a parameter AS the parameter, and `T(s)` is a conversion to it; C# has no conversion from @string
// to a type parameter (CS0029, CS0030), so both go through golib's StringToType<T>, which a defined string
// type reaches through go2cs-gen's IGoStringWrapper.
func typeParamIsString(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if basic, ok := term.Underlying().(*types.Basic); !ok || basic.Kind() != types.String {
			return false
		}
	}

	return len(terms) > 0
}

// typeParamIsByteSeqString reports whether the type parameter is a string-only set, the shape whose emitted
// constraint carries IByteSeq<T, byte> (getGenericDefinition): its index, sub-slice, `string(t)` and range
// read through that interface. A set that also lists methods (`interface{ ~string; String() string }`) is
// lifted to its own interface AND keeps IByteSeq beside it, so the same sites apply to it.
func typeParamIsByteSeqString(tp *types.TypeParam) bool {
	return typeParamIsString(tp)
}

// typeParamIsStringByteUnion reports whether the type parameter's type set is Go's string-or-bytes
// union: exactly two terms, one the unnamed `string` and one the unnamed `[]byte`, each with or
// without `~`, in either order, written inline, through a named constraint (`type Stringish
// interface{ ~[]byte | ~string }`) or through named terms (`interface{ Str | Bytes }`). That is the
// shape golib's IByteSeq<TSelf, byte> models, and it is decided here from the TYPE SET so the
// definition site (getGenericDefinition's constraint) and the slice, conversion and construction
// sites always agree.
//
// A `~` term is satisfied by a NAMED string or []byte type argument, as Go allows: go2cs-gen's named
// []byte and named string wrappers implement IByteSeq<TSelf, byte> (TS readiness C16, jsontext's
// `type Value []byte`). A NAMED term (crypto/x509's `net.IP | string`) still does not count, although
// its core type is []byte. It was excluded while a named wrapper could not satisfy IByteSeq (CS0315),
// and its sites keep their own emission; counting it now is a separate change with its own footprint.
func typeParamIsStringByteUnion(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok {
		return false
	}

	sawString, sawByteSlice := false, false
	terms := constraintTermTypes(iface)

	for _, term := range terms {
		switch u := types.Unalias(term).(type) {
		case *types.Basic:
			if u.Kind() == types.String {
				sawString = true
			} else {
				return false
			}
		case *types.Slice:
			if basic, ok := types.Unalias(u.Elem()).(*types.Basic); ok && basic.Kind() == types.Byte {
				sawByteSlice = true
			} else {
				return false
			}
		default:
			return false
		}
	}

	return sawString && sawByteSlice && len(terms) == 2
}

// typeParamIsStringRuneUnion reports whether every term of the type parameter's constraint is a string or a slice of runes,
// with one of each at least: `func runeContainsAny[T string | []rune](r rune, s T) bool` (charmbracelet/x/cellbuf).
func typeParamIsStringRuneUnion(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok {
		return false
	}

	sawString, sawRuneSlice := false, false

	for _, term := range constraintTermTypes(iface) {
		switch u := term.Underlying().(type) {
		case *types.Basic:
			if u.Kind() != types.String {
				return false
			}

			sawString = true
		case *types.Slice:
			if basic, ok := u.Elem().Underlying().(*types.Basic); !ok || basic.Kind() != types.Int32 {
				return false
			}

			sawRuneSlice = true
		default:
			return false
		}
	}

	return sawString && sawRuneSlice
}

// typeParamMapCore returns the map CORE type of a type parameter constrained `~map[K]V` (all of
// the constraint's type-set terms share the map underlying), or nil. Mirrors typeParamSliceCore.
func typeParamMapCore(tp *types.TypeParam) *types.Map {
	var core *types.Map

	for _, term := range typeParamTermTypes(tp) {
		m, ok := term.Underlying().(*types.Map)

		if !ok {
			return nil
		}

		core = m
	}

	return core
}

// typeParamChanCore returns the channel CORE type of a type parameter constrained `~chan E` (all of the constraint's
// type-set terms share the channel underlying, direction included), or nil. The third twin of typeParamSliceCore and
// typeParamMapCore: a type parameter's Underlying() is its constraint interface, so every site that asks for a
// *types.Chan through Underlying() misses it.
func typeParamChanCore(tp *types.TypeParam) *types.Chan {
	var core *types.Chan

	for _, term := range typeParamTermTypes(tp) {
		c, ok := term.Underlying().(*types.Chan)

		if !ok {
			return nil
		}

		core = c
	}

	return core
}

// typeParamMixesNilableKinds reports whether a type parameter's set holds two terms with different underlying types. Where
// Go lets such a parameter be compared with nil every term has a nil, but no family interface covers them all.
func typeParamMixesNilableKinds(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if !types.Identical(term.Underlying(), terms[0].Underlying()) {
			return true
		}
	}

	return false
}

// typeParamIsComplex reports whether every term of the type parameter's constraint is a complex type.
func typeParamIsComplex(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if basic, ok := term.Underlying().(*types.Basic); !ok || basic.Info()&types.IsComplex == 0 {
			return false
		}
	}

	return len(terms) > 0
}

// typeChanCore returns t's channel core: its underlying channel, or a type parameter's channel core
// (typeParamChanCore); nil for any other type.
func typeChanCore(t types.Type) *types.Chan {
	if t == nil {
		return nil
	}

	if tp, ok := types.Unalias(t).(*types.TypeParam); ok {
		return typeParamChanCore(tp)
	}

	c, _ := t.Underlying().(*types.Chan)

	return c
}

// pointerArrayViewConversion returns the type conversion whose slice reads memory: expr itself
// when it is a conversion to a pointer to an array (named or not), or the conversion inside extra
// parentheses or an explicit dereference of it. nil for any other expression.
func (v *Visitor) pointerArrayViewConversion(expr ast.Expr) *ast.CallExpr {
	inner := ast.Unparen(expr)

	if star, ok := inner.(*ast.StarExpr); ok {
		inner = ast.Unparen(star.X)
	}

	call, ok := inner.(*ast.CallExpr)

	if !ok || len(call.Args) != 1 || !v.callExprIsTypeConversion(call) {
		return nil
	}

	ptr, ok := types.Unalias(v.info.TypeOf(call)).Underlying().(*types.Pointer)

	if !ok {
		return nil
	}

	if _, ok := types.Unalias(ptr.Elem()).Underlying().(*types.Array); !ok {
		return nil
	}

	return call
}
