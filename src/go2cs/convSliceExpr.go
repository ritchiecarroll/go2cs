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
	"strconv"
	"strings"
	"unicode/utf8"
)

func (v *Visitor) convSliceExpr(sliceExpr *ast.SliceExpr) string {
	// A byte view over a reference-bearing struct, sliced as a direct argument of copy (goImageCopyView.go).
	if view, ok := v.goImageCopySlice(sliceExpr); ok {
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

	// A slice of a pointer-to-array CONVERSION, `(*[N]T)(p)[lo:hi]`, reads the memory p names (the span
	// below copies it), and it is recognized by its AST and type, not by the emitted text. The forms that wrap the
	// conversion — extra parentheses, `((*[N]T)(p))[lo:hi]`, and an explicit dereference,
	// `(*(*[N]T)(p))[lo:hi]` (slicing the array a pointer names is slicing through the pointer) — are
	// the same view, so they render the BARE conversion and take the span path below. Rendered whole,
	// they emitted `((ж<array<T>>)…)` / `(~(ж<array<T>>)…)`, which the text match below missed, and the
	// box slice read the whole array<T> as a value (sqlite-cs S20: a [1<<50-1]byte array overflowed).
	viewConv := v.pointerArrayViewConversion(sliceExpr.X)
	var ident string

	// An unsafe.Pointer operand takes the view door, which receives the pointer itself (arrayPointerViewDoor.go).
	// What remains for the span path below is an operand that holds a FromRef mint.
	if viewConv != nil {
		if door, ok := v.arrayPointerViewDoor(sliceExpr); ok {
			return door
		}
	}

	// The span path below reads the conversion's TEXT: it matches a leading `(ж<…>` and cuts that prefix off, so
	// the conversion must render as the cast and not as the typed door (see typedPointerDoorEmission).
	if viewConv != nil && v.inFunction && sliceExpr.High != nil {
		if v.spanViewConversions == nil {
			v.spanViewConversions = map[*ast.CallExpr]bool{}
		}

		v.spanViewConversions[viewConv] = true
	}

	if viewConv != nil && viewConv != sliceExpr.X && v.inFunction && sliceExpr.High != nil {
		bare := v.convExpr(viewConv, nil)

		if isMatch, _ := isPointerCast(bare); isMatch {
			ident = bare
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
				low = v.convExpr(sliceExpr.Low, nil)
			}

			if sliceExpr.High != nil {
				high = v.convExpr(sliceExpr.High, nil)
			}

			if sliceExpr.Max != nil {
				max = v.convExpr(sliceExpr.Max, nil)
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

	// When converting a pointer expression to a slice, we use special handling
	if isMatch, ptrType := isPointerCast(ident); isMatch && v.inFunction && sliceExpr.High != nil {
		viewBase := sliceExpr.X

		if viewConv != nil {
			viewBase = viewConv
		}

		if refusal, ok := v.managedSliceViewRefusal(sliceExpr, viewBase); ok {
			return refusal
		}

		v.useUnsafeFunc = true
		// The prefix `(ж<` + ptrType + `>)` is cut from identRunes below, so it is counted in RUNES: a byte length
		// cut a character per extra byte of a non-ASCII type name (`élément`, go2cs's own `Δ` import renames).
		prefixLength := utf8.RuneCountInString(ptrType) + 5

		// Remove array type prefix from the pointer type, if present
		if strings.HasPrefix(ptrType, "array<") {
			ptrRunes := []rune(ptrType)
			ptrType = string(ptrRunes[6 : len(ptrRunes)-1])
		}

		csPtrType := ptrType

		for isMatch, ptrPtrType := isPointerExpr(ptrType); isMatch; {
			csPtrType = ptrPtrType + "*"
			prefixLength--
			isMatch = false
		}

		// A NAMED array (`type rawmem [1 << 20]byte`) emits its own name inside ж<…>, and the view's
		// element is the array's ELEMENT type, read from go/types: `(*rawmem)(p)[:n]` is a []byte. Taken
		// from the text, it was the array's name, a slice<rawmem> of whole arrays (sqlite-cs S5).
		if elem, ok := v.namedArrayViewElem(viewBase); ok {
			ptrType, csPtrType = elem, elem
		}

		identRunes := []rune(ident)

		// A Go `(*[N]T)(ptr)[:n]` produces a `[]T` slice over the pointed-to memory. Emit the golib
		// `slice<T>` (the C# representation of every other `[]T`), NOT a bare `Span<T>`: a `Span<T>` does
		// not range as `(index, element)` tuples (CS8130 on `for i := range s`) and has no `Ꮡ(s, i)`
		// element-address (CS0411), whereas `slice<T>` supports both (it is `IArray<T>`). The slice is
		// built from a `ReadOnlySpan<T>` over the raw pointer; its constructor takes a C# `int` length,
		// and a Go `int`/`uint` bound is `nint`/`nuint` (no implicit conversion → CS1503), so getRangeIndexer
		// narrows it to `int` (through the underlying for a named numeric), leaving an int literal as-is.
		// This is the `(*[N]T)(ptr)` unsafe-cast form only (always memory-layout-dependent code); the slice
		// copies the pointed-to memory, which is self-consistent for code that only uses the resulting slice.
		//
		// A non-nil LOW bound offsets the base pointer and shortens the span: Go's `(*[N]T)(ptr)[lo:hi]` is
		// the elements lo..hi, so the span must START at element lo with length hi-lo. Emitting the whole
		// `[0:hi]` span instead silently produced the WRONG elements — internal/syscall/windows's
		// `(*symbolicLinkReparseBuffer).path()` slices `[n1:n2:n2]`, so os.Readlink returned the reparse
		// buffer from offset 0 rather than the substitute name, and reflect's `gcSlice` read the GC bitmap
		// from the wrong start. (A pointer cast binds tighter than `+`, so the offset applies to the typed
		// pointer — no parentheses needed around the cast.)
		//
		// A MAX bound that differs from HIGH sets the capacity: Go's `[lo:hi:max]` has length hi-lo and
		// capacity max-lo. The span then covers lo..max and the slice is cut to its length with
		// `.slice(0, hi-lo)`, which keeps the capacity. Without this the capacity read as hi-lo.
		base := string(identRunes[prefixLength:])
		length := v.getRangeIndexer(sliceExpr.High)
		capacity := ""

		if sliceExpr.Max != nil && types.ExprString(sliceExpr.Max) != types.ExprString(sliceExpr.High) {
			capacity = v.getRangeIndexer(sliceExpr.Max)
		}

		if sliceExpr.Low != nil {
			low := v.getRangeIndexer(sliceExpr.Low)
			base = fmt.Sprintf("%s + %s", base, low)
			length = fmt.Sprintf("%s - %s", length, low)

			if capacity != "" {
				capacity = fmt.Sprintf("%s - %s", capacity, low)
			}
		}

		// The span constructor COPIES: say so when this function writes through the result.
		v.noteCopyingSliceViewWrite(sliceExpr)

		if capacity != "" {
			return fmt.Sprintf("new slice<%s>(new ReadOnlySpan<%s>((%s*)%s, %s)).slice(0, %s)", ptrType, ptrType, csPtrType, base, capacity, length)
		}

		return fmt.Sprintf("new slice<%s>(new ReadOnlySpan<%s>((%s*)%s, %s))", ptrType, ptrType, csPtrType, base, length)
	}

	// A slice of a POINTER-TO-ARRAY (`p[lo:hi:max]`, p of type `*[N]T`) auto-derefs in Go. A NAMED
	// array's box is sliced through its wrapper, `p.Value`; an ANONYMOUS array's box is sliced through
	// golib's pointer-to-array slice methods, `p.slice(…)` (see anonymousArrayBoxSlice). The
	// `(*[N]T)(ptr)` pointer-CAST form is handled by the Span path above (an explicit cast, not a
	// pointer-to-array value), so it is unaffected. A deref-aliased pointer PARAMETER or RECEIVER is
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
					// A NAMED pointer type (`type P *[3]int`) is go2cs-gen's wrapper class, not the box, so golib's
					// box slice methods do not bind on it (CS1929): it is sliced through its own deref, `p.Value`, as
					// the named array is, its member spelled through pointerWrapperMember (a type named Value; R7).
					_, isNamedPointer := types.Unalias(xType).(*types.Named)

					if _, isNamed := ptr.Elem().(*types.Named); isNamed || isNamedPointer {
						ident += "." + v.pointerWrapperMember(xType, "Value")
					} else {
						return v.anonymousArrayBoxSlice(ident, sliceExpr)
					}
				}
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
	// uintptr b.nstk); see castWideIntegerToNint for why nint and not int.
	if sliceExpr.Low == nil && sliceExpr.High != nil && sliceExpr.Slice3 {
		return ident + ".slice(0, " + v.castWideIntegerToNint(sliceExpr.High) + ", " + v.castWideIntegerToNint(sliceExpr.Max) + ")"
	}

	// sliceExpr[Low:High:Max] => sliceExpr.slice(Low, High, Max)
	if sliceExpr.Low != nil && sliceExpr.High != nil && sliceExpr.Slice3 {
		return ident + ".slice(" + v.castWideIntegerToNint(sliceExpr.Low) + ", " + v.castWideIntegerToNint(sliceExpr.High) + ", " + v.castWideIntegerToNint(sliceExpr.Max) + ")"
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
// sentinel-free slice methods take it (castWideIntegerToNint), so a constant bound no longer travels
// as an int Range. A receiver that is not a primary expression (a C# cast, a unary or binary operand)
// is parenthesized, which the `(~p)` wrapper used to do for it.
func (v *Visitor) anonymousArrayBoxSlice(ident string, sliceExpr *ast.SliceExpr) string {
	// A type assertion renders as a postfix call, `x._<ж<array<T>>>()`, already a primary expression.
	x := ast.Unparen(sliceExpr.X)
	_, isTypeAssert := x.(*ast.TypeAssertExpr)

	if !isTypeAssert && v.needsParentheses(x) || strings.HasPrefix(ident, "(") && !isFullyParenthesized(ident) {
		ident = "(" + ident + ")"
	}

	low := "0"

	if sliceExpr.Low != nil {
		low = v.castWideIntegerToNint(sliceExpr.Low)
	}

	switch {
	case sliceExpr.Slice3:
		return fmt.Sprintf("%s.slice(%s, %s, %s)", ident, low, v.castWideIntegerToNint(sliceExpr.High), v.castWideIntegerToNint(sliceExpr.Max))
	case sliceExpr.High != nil:
		return fmt.Sprintf("%s.slice(%s, %s)", ident, low, v.castWideIntegerToNint(sliceExpr.High))
	case sliceExpr.Low != nil:
		return fmt.Sprintf("%s.slice(%s)", ident, low)
	default:
		return ident + ".slice()"
	}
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
	return prefix + exprResult + suffix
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
// `x.slice(0, hi)` for `x[:hi]`, since Go's omitted low IS 0. Each bound is nint at its full value
// (castWideIntegerToNint; ruling U1 takes an unsigned bound through (nint), so one at or above 2^63 panics
// with a negative number in its text). A constant bound past int32 already renders as nint
// (`unchecked((nint)4294967301L)`), which the method takes as it is; the Range could not (CS0029).
func (v *Visitor) sliceMethodCall(ident string, sliceExpr *ast.SliceExpr) (string, bool) {
	if sliceExpr.Slice3 || (sliceExpr.Low == nil && sliceExpr.High == nil) || !v.sliceBoundsNeedMethod(sliceExpr) {
		return "", false
	}

	low := "0"

	if sliceExpr.Low != nil {
		low = v.castWideIntegerToNint(sliceExpr.Low)
	}

	if sliceExpr.High == nil {
		return fmt.Sprintf("%s.slice(%s)", ident, low), true
	}

	return fmt.Sprintf("%s.slice(%s, %s)", ident, low, v.castWideIntegerToNint(sliceExpr.High)), true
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
// castWideIntegerToNint converts a 3-index slice's bound for the golib `.slice(low, high, max)`
// method, which takes `nint`. Go `int` (→ C# nint) and the small integer kinds bind directly and are
// left uncast; an unsigned 32-bit-or-wider or a 64-bit value (uint/uint32/uint64/uintptr/int64) does
// not convert implicitly (CS1503) and is cast to `nint` (through its underlying for a named numeric).
// It was cast to `int`, which TRUNCATED a bound past 2^31: `s[0:w:w]` with w = 1<<32+5 read
// `len 5 cap 5` where Go panics. `nint` is exact below 2^63; an unsigned bound at or above it reads
// negative and panics with a signed bound in the text (a stated residual: the three bounds can mix
// kinds, so no single unsigned overload set binds them).
func (v *Visitor) castWideIntegerToNint(expr ast.Expr) string {
	converted := v.convExpr(expr, nil)

	if exprType := v.getType(expr, false); exprType != nil {
		if basic, ok := exprType.Underlying().(*types.Basic); ok {
			switch basic.Kind() {
			case types.Uint, types.Uint32, types.Uint64, types.Uintptr, types.Int64:
				return v.numericCastOperand(expr, converted, "nint")
			}
		}

		// An integer TYPE PARAMETER bound (klauspost/compress's `b[i:]` over `I Indexer`) has no
		// conversion to nint at all (CS1503); it takes the ConvertToUInt64 bridge an index takes.
		if tp, ok := types.Unalias(exprType).(*types.TypeParam); ok && typeParamIsInteger(tp) {
			return v.numericCastOperand(expr, converted, "nint")
		}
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
	}

	return converted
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
// (csManagedField) as a REFUSAL BY NAME at the site, never as the span-over-address view below. That
// view reads the pointed-at memory as T values, and for a managed T those are object references: the
// words behind p become fabricated managed references (C# says CS8500), and the span constructor
// COPIES besides, so a write through the view never reaches p's storage. Where the pair DOES alias
// (a Go pointer to an identical element type) the conversion already took arrayPointerAliasEmission's
// door upstream and never reaches the span fusion; everything managed that does reach it is a pair no
// door can serve. runtime's itabInit is the measured case and the corpus's only one: its
// `(*[1 << 16]unsafe.Pointer)(unsafe.Pointer(&m.Fun[0]))[:ni:ni]` views uintptr words as
// unsafe.Pointer, which is a class here, and the function is unreachable in the managed model.
// A refusal is diagnosable where a fabricated reference is not. An unmanaged element keeps the view.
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

func isPointerCast(expr string) (bool, string) {
	if strings.HasPrefix(expr, "(") {
		runes := []rune(expr)

		if isMatch, ptrType := isPointerExpr(string(runes[1:])); isMatch {
			return true, ptrType
		}
	}

	return false, ""
}

func isPointerExpr(expr string) (bool, string) {
	runes := []rune(expr)

	// Check if it starts with the expected prefix
	if len(runes) < 2 || string(runes[0:2]) != "ж<" {
		return false, ""
	}

	// Initialize variables
	bracketCount := 1 // We've already encountered one opening bracket
	startPos := 2     // Start after "ж<"

	// Scan through the runes to find the matching closing bracket
	for i := startPos; i < len(runes); i++ {
		if runes[i] == '<' {
			bracketCount++
		} else if runes[i] == '>' {
			bracketCount--

			if bracketCount == 0 {
				// Found the closing bracket for our initial '<'
				return true, string(runes[startPos:i])
			}
		}
	}

	return false, ""
}

// constraintTermTypes lists an interface's type terms the way go/types forms its type set, so every type-set
// predicate below reads one population. A term that is itself an INTERFACE, written in a union (`interface{
// Integer | Float }`, golang.org/x/exp/constraints' spelling) or embedded alone (`interface{ Ints }`), gives its
// own terms, recursively; an embedded interface with none (a method set, `comparable`) gives nothing. The type
// set of several embedded elements is their intersection, and a predicate that holds for every term listed here
// holds for that intersection too.
func constraintTermTypes(iface *types.Interface) []types.Type {
	return appendConstraintTermTypes(nil, iface, 0)
}

func appendConstraintTermTypes(terms []types.Type, iface *types.Interface, depth int) []types.Type {
	if depth > 16 {
		return terms
	}

	add := func(t types.Type) {
		if inner, ok := t.Underlying().(*types.Interface); ok {
			terms = appendConstraintTermTypes(terms, inner, depth+1)
		} else {
			terms = append(terms, t)
		}
	}

	for i := range iface.NumEmbeddeds() {
		switch et := iface.EmbeddedType(i).(type) {
		case *types.Union:
			for j := range et.Len() {
				add(et.Term(j).Type())
			}
		default:
			add(et)
		}
	}

	return terms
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
// complex term is not real: ConvertToType has no complex overload.
func typeParamIsRealNumeric(tp *types.TypeParam) bool {
	return typeParamIsInteger(tp) || typeParamIsNumericWithFloat(tp)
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

// namedArrayViewElem returns the C# element type of a view over a NAMED array type, `(*rawmem)(p)`, whose
// emitted pointee is the array's own name; false for an unnamed array, whose emitted `array<T>` already
// names its element.
func (v *Visitor) namedArrayViewElem(viewBase ast.Expr) (string, bool) {
	ptr, ok := types.Unalias(v.info.TypeOf(viewBase)).Underlying().(*types.Pointer)

	if !ok {
		return "", false
	}

	if _, isNamed := types.Unalias(ptr.Elem()).(*types.Named); !isNamed {
		return "", false
	}

	arr, ok := ptr.Elem().Underlying().(*types.Array)

	if !ok {
		return "", false
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(arr.Elem(), false)), true
}
