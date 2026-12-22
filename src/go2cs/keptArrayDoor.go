// keptArrayDoor.go - Gbtc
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
	"strings"
)

// DOOR C, THE UNNAMED FORM (docs/phase4/DESIGN-array-pointer-doors.md, section 20; decision D5, taken)
//
// `(*[N]E)(p)`, p an unsafe.Pointer, that is KEPT (bound to a local, passed or returned) rather than indexed,
// sliced or dereferenced where it is written, was emitted through the pointer conversion `To<array<E>>(p)`. That
// conversion has no N, so over C memory it can build no window and refuses by name (modernc.org/sqlite's page cache
// binding: `f := (*[2]uintptr)(unsafe.Pointer(stub))` over libc.Xcalloc memory, then `f[0], f[1] = ...`). The door
// carries N from the type:
//
//	(*[N]E)(p)      @unsafe.Pointer.ToArray<E>(p, N)
//	f[i], (*f)[i]   f.ElementRef(i)        f a local bound by the door and never re-pointed
//
// Over Go memory ToArray answers what To answers, at N elements: a `*[16]byte` over a [32]byte is a window of 16. The
// door takes an UNNAMED array whose element holds no reference in go2cs's model. An element that holds one takes the
// second door, keptArrayOfReferencesEmission. A named array (4.5's sibling box kind), a FromRef operand (4.6) and
// every conversion another route renders whole keep the pointer conversion. The whole-array forms through a kept local (`*f` read for its value, a range over it) are not
// taken; `*f = v` already stores through the native box (array<T>.Assign).

// keptArrayDoor is golib's door for the kept conversion.
const keptArrayDoor = "@unsafe.Pointer.ToArray"

// keptArrayDoorEmission renders the kept conversion through the door, or reports false where the pointer conversion
// stays. pointee is the C# pointee the pointer conversion would name, `array<E>`; expr is the rendered operand.
func (v *Visitor) keptArrayDoorEmission(callExpr *ast.CallExpr, arg ast.Expr, pointee, expr string) (string, bool) {
	length, ok := v.keptArrayDoorLength(callExpr, arg)

	if !ok || strings.Contains(expr, "FromRef(") {
		return "", false
	}

	const arrayPrefix = "array<"

	if !strings.HasPrefix(pointee, arrayPrefix) || !strings.HasSuffix(pointee, ">") {
		return "", false
	}

	if v.keptArrayDoorConversions == nil {
		v.keptArrayDoorConversions = make(map[*ast.CallExpr]bool)
	}

	v.keptArrayDoorConversions[callExpr] = true

	elem := pointee[len(arrayPrefix) : len(pointee)-1]

	return fmt.Sprintf("%s<%s>(%s, %s)", keptArrayDoor, elem, expr, csNintLiteral(length)), true
}

// keptArrayOfReferencesDoor is golib's door for the conversion whose element holds a reference.
const keptArrayOfReferencesDoor = "@unsafe.Pointer.ToArrayOf"

// keptArrayOfReferencesEmission renders `(*[N]E)(p)`, p an unsafe.Pointer and E an element that holds a reference in
// go2cs's model, with the lengths of the Go type: `ToArrayOf<E>(p, N)`, and `ToArrayOf<array<byte>>(p, 2, 4)` for a
// `*[2][4]byte`. array<E> is one C# type for every length, so the pointer conversion `To<array<E>>(p)` answered a
// pointer to a [3]string as the `*[2]string` it was converted to, 3 long. No native window is opened for such an
// element, so an index through the local keeps `f.Value[i]` (isKeptArrayDoorLocal).
func (v *Visitor) keptArrayOfReferencesEmission(callExpr *ast.CallExpr, arg ast.Expr, pointee, expr string) (string, bool) {
	const arrayPrefix = "array<"

	if strings.Contains(expr, "FromRef(") || !strings.HasPrefix(pointee, arrayPrefix) || !strings.HasSuffix(pointee, ">") {
		return "", false
	}

	ptr, ok := types.Unalias(v.info.TypeOf(callExpr)).(*types.Pointer)

	if !ok || v.arrayPointerConversionKeepsItsRoute(callExpr) {
		return "", false
	}

	var lengths strings.Builder

	for arr, ok := types.Unalias(ptr.Elem()).(*types.Array); ok; arr, ok = types.Unalias(arr.Elem()).(*types.Array) {
		lengths.WriteString(", ")
		lengths.WriteString(csNintLiteral(arr.Len()))
	}

	if lengths.Len() == 0 {
		return "", false
	}

	return fmt.Sprintf("%s<%s>(%s%s)", keptArrayOfReferencesDoor, pointee[len(arrayPrefix):len(pointee)-1], expr, lengths.String()), true
}

// keptArrayDoorLength answers N for a conversion the door may take: the target is a pointer to an UNNAMED array
// whose element holds no reference, the operand is an unsafe.Pointer, and no other route renders the conversion
// (declining through that route's own predicate, never a copy of it).
func (v *Visitor) keptArrayDoorLength(callExpr *ast.CallExpr, arg ast.Expr) (int64, bool) {
	argType := v.info.TypeOf(arg)

	if argType == nil {
		return 0, false
	}

	if basic, ok := argType.Underlying().(*types.Basic); !ok || basic.Kind() != types.UnsafePointer {
		return 0, false
	}

	target := v.info.TypeOf(callExpr)

	if target == nil {
		return 0, false
	}

	ptr, ok := types.Unalias(target).(*types.Pointer)

	if !ok {
		return 0, false
	}

	arr, ok := types.Unalias(ptr.Elem()).(*types.Array)

	// A marked C struct is the one reference-bearing element the door takes (cgoStructMarker, the -cgo route only):
	// over C memory ToArray opens a native struct window, reached element by element through its boxes
	// (cgoStructIndexSites.go).
	if !ok || goImageReferenceBearing(arr.Elem(), map[types.Type]bool{}) && cgoStructMarker(arr.Elem()) == "" {
		return 0, false
	}

	if v.arrayPointerConversionKeepsItsRoute(callExpr) {
		return 0, false
	}

	return arr.Len(), true
}

// isKeptArrayDoorLocal reports whether an index base is a local bound by the door and never re-pointed, so `f[i]`
// reads through ElementRef. ElementRef answers `f.Value[i]` for every box that is not native, so the form is right
// whatever the door answered at run time. A local that is re-pointed, whose address is taken, or that is bound any
// other way keeps `f.Value[i]`, which a native box refuses by name.
//
// The answer depends on emission order. keptArrayDoorConversions is filled when keptArrayDoorEmission renders the
// binding, and the answer is cached per local on first ask, so it is right only while a local's binding is always
// rendered before any use of that local is. Go's scoping gives that for `f := ...` and `var f = ...` in one function
// body. A pass that rendered a use first (a hoist, or a lookahead that indexes before the declaration is emitted)
// would cache false and keep `f.Value[i]`, which a native window refuses by name at run time.
func (v *Visitor) isKeptArrayDoorLocal(x ast.Expr) bool {
	ident, ok := ast.Unparen(x).(*ast.Ident)

	if !ok || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil || len(v.keptArrayDoorConversions) == 0 {
		return false
	}

	obj, ok := v.info.Uses[ident].(*types.Var)

	if !ok {
		return false
	}

	if bound, found := v.keptArrayDoorLocalCache[obj]; found {
		return bound
	}

	isDoor := func(expr ast.Expr) bool {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		return ok && v.keptArrayDoorConversions[call]
	}

	bound := v.localBoundBy(obj, isDoor) && !v.refRootIsReassigned(obj) && !v.identAddressTaken(obj)

	if v.keptArrayDoorLocalCache == nil {
		v.keptArrayDoorLocalCache = make(map[types.Object]bool)
	}

	v.keptArrayDoorLocalCache[obj] = bound
	return bound
}

// localBoundBy reports whether obj's declaration in the current function binds it to an expression the predicate
// accepts — `p := <expr>` or `var p = <expr>`.
func (v *Visitor) localBoundBy(obj types.Object, accepts func(ast.Expr) bool) bool {
	binds := false

	ast.Inspect(v.currentFuncDecl.Body, func(n ast.Node) bool {
		if binds {
			return false
		}

		switch node := n.(type) {
		case *ast.AssignStmt:
			if node.Tok != token.DEFINE || len(node.Lhs) != len(node.Rhs) {
				return true
			}

			for i, lhs := range node.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok && v.info.Defs[ident] == obj && accepts(node.Rhs[i]) {
					binds = true
				}
			}
		case *ast.ValueSpec:
			if len(node.Names) != len(node.Values) {
				return true
			}

			for i, name := range node.Names {
				if v.info.Defs[name] == obj && accepts(node.Values[i]) {
					binds = true
				}
			}
		}

		return true
	})

	return binds
}

// slicesOfOtherArrayLengths reports a conversion between pointers to two slice types whose elements are unnamed
// arrays that differ in a length: one C# type, two Go types.
func (v *Visitor) slicesOfOtherArrayLengths(arg, conversion ast.Expr) bool {
	src, _, target := v.pointerConversionSource(conversion.(*ast.CallExpr), arg)

	if src == nil {
		return false
	}

	srcPtr, ok := types.Unalias(v.info.TypeOf(src)).(*types.Pointer)

	if !ok || target == nil {
		return false
	}

	srcSlice, srcOk := types.Unalias(srcPtr.Elem()).(*types.Slice)
	targetSlice, targetOk := types.Unalias(target.Elem()).(*types.Slice)

	return srcOk && targetOk && arrayLengthsDiffer(srcSlice.Elem(), targetSlice.Elem())
}

// arrayLengthsDiffer reports whether two types that are arrays level by level differ in a length.
func arrayLengthsDiffer(a, b types.Type) bool {
	aArr, aOk := types.Unalias(a).(*types.Array)
	bArr, bOk := types.Unalias(b).(*types.Array)

	return aOk && bOk && (aArr.Len() != bArr.Len() || arrayLengthsDiffer(aArr.Elem(), bArr.Elem()))
}

// outerArrayArgument renders the last argument of `array<T>.AliasPointer(p, N, outer: n)` where p is `&m[i][j]`, m[i] an
// array inside an array or a slice of n arrays, and N elements from j on pass the end of m[i]; "" otherwise. Go's array
// goes on into m[i+1], whose storage is another one here, so golib refuses such a view by name. An N larger than all of
// m is the promise `(*[1 << 16]T)(unsafe.Pointer(&m[i][0]))[:n:n]` makes, and keeps the elements there are: with m an
// array the converter knows, and with m a slice golib asks its length. A slice that is no plain variable is not
// evaluated a second time, and keeps the clamped view. So does a conversion that is indexed, or sliced up to a bound,
// where it is written: an index or a bound past the clamped view panics there, and one inside it is right.
func (v *Visitor) outerArrayArgument(conversion *ast.CallExpr, p ast.Expr, length int64) string {
	if v.boundedArrayViews[conversion] {
		return ""
	}

	address, ok := ast.Unparen(p).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return ""
	}

	element, ok := ast.Unparen(address.X).(*ast.IndexExpr)

	if !ok {
		return ""
	}

	row, ok := ast.Unparen(element.X).(*ast.IndexExpr)

	if !ok {
		return ""
	}

	inner, ok := v.info.TypeOf(row).Underlying().(*types.Array)

	if !ok {
		return ""
	}

	// An index that is no constant may be the last one.
	index := inner.Len() - 1

	if tv := v.info.Types[element.Index]; tv.Value != nil {
		index, _ = constant.Int64Val(constant.ToInt(tv.Value))
	}

	if index+length <= inner.Len() {
		return ""
	}

	outer := v.info.TypeOf(row.X).Underlying()

	if pointer, ok := types.Unalias(outer).(*types.Pointer); ok {
		outer = pointer.Elem().Underlying()
	}

	switch outer := outer.(type) {
	case *types.Array:
		if length <= outer.Len()*inner.Len() {
			return ", outer: " + csNintLiteral(outer.Len())
		}
	case *types.Slice:
		if ident, ok := ast.Unparen(row.X).(*ast.Ident); ok {
			return fmt.Sprintf(", outer: len(%s)", v.convExpr(ident, nil))
		}
	}

	return ""
}

// markBoundedArrayView records the conversion operand is, or dereferences, as one used up to a bound (outerArrayArgument).
func (v *Visitor) markBoundedArrayView(operand ast.Expr) {
	operand = ast.Unparen(operand)

	if star, ok := operand.(*ast.StarExpr); ok {
		operand = ast.Unparen(star.X)
	}

	if call, ok := operand.(*ast.CallExpr); ok && len(call.Args) == 1 && v.info.Types[call.Fun].IsType() {
		if v.boundedArrayViews == nil {
			v.boundedArrayViews = make(map[*ast.CallExpr]bool)
		}

		v.boundedArrayViews[call] = true
	}
}
