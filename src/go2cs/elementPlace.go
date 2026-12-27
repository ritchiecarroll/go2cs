// elementPlace.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A NUMBER AT A PLACE IN A SLICE OR AN ARRAY OF NUMBERS (issue 167).
//
// `*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i))) ^= kw` is how a program works through its bytes a
// word at a time (gorilla/websocket's maskBytes, and hash and encoding packages). As pointers it costs four objects and a pin
// for each word. Written and used in one expression the pointer is never seen, so the form is a place in the elements:
// `@unsafe.At<byte, uintptr>(b, 0, (uintptr)i) ^= kw`. golib's At answers a reference inside the array where the number lies in
// it whole, and goes the pointers' way where it does not (unsafe.At).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// elementPlaceEmission renders `*(*U)(P)` where U is a plain number and P the address of an element of a slice or an array
// of plain numbers with an offset in bytes, `unsafe.Pointer(uintptr(unsafe.Pointer(&s[i])) + n)` or
// `unsafe.Add(unsafe.Pointer(&s[i]), n)`. Every other operand keeps its pointers.
func (v *Visitor) elementPlaceEmission(starExpr *ast.StarExpr) (string, bool) {
	conversion, ok := ast.Unparen(starExpr.X).(*ast.CallExpr)

	if !ok || len(conversion.Args) != 1 || !v.callExprIsTypeConversion(conversion) {
		return "", false
	}

	pointer, ok := types.Unalias(v.info.TypeOf(conversion)).(*types.Pointer)

	if !ok || !isPlainNumber(pointer.Elem()) {
		return "", false
	}

	moved, ok := ast.Unparen(conversion.Args[0]).(*ast.CallExpr)

	if !ok {
		return "", false
	}

	var base ast.Expr
	var offset func() (string, bool)

	if builtin := unsafeBuiltin(v.info, moved); builtin != nil && builtin.Name() == "Add" && len(moved.Args) == 2 {
		base = moved.Args[0]

		offset = func() (string, bool) { return v.byteOffset(moved.Args[1]), true }
	} else if leaf, rounded := v.pointerArithmeticLeaf(moved); leaf != nil && !rounded {
		base = leaf.Args[0]
		offset = func() (string, bool) { return pointerArithmeticOffset(v.pointerArithmeticSum(moved, leaf)) }
	} else {
		return "", false
	}

	element := v.addressedElement(base)

	if element == nil {
		return "", false
	}

	distance, ok := offset()

	if !ok {
		return "", false
	}

	var elem types.Type

	switch elements := v.info.TypeOf(element.X).Underlying().(type) {
	case *types.Slice:
		elem = elements.Elem()
	case *types.Array:
		elem = elements.Elem()
	}

	return fmt.Sprintf("@unsafe.At<%s, %s>(%s, %s, %s)", v.getCSharpTypeName(elem), v.getCSharpTypeName(pointer.Elem()),
		v.convExpr(element.X, nil), v.convArrayIndex(element.Index), distance), true
}

// byteOffset renders the length argument of unsafe.Add, which Go takes in any integer type, as golib's At takes it.
func (v *Visitor) byteOffset(expr ast.Expr) string {
	text := v.convExpr(expr, nil)
	value := v.info.Types[expr]

	if basic, ok := types.Unalias(value.Type).(*types.Basic); ok && (basic.Kind() == types.Int || basic.Kind() == types.Uintptr) {
		return text
	}

	return fmt.Sprintf("(nint)(%s)", text)
}

// addressedElement returns the `s[i]` of `unsafe.Pointer(&s[i])`, s a slice or an array of plain numbers, or nil. A pointer to
// an array and a defined slice or array type keep the pointers' way.
func (v *Visitor) addressedElement(expr ast.Expr) *ast.IndexExpr {
	conversion, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok || len(conversion.Args) != 1 || !v.callExprIsTypeConversion(conversion) || !isUnsafePointerBasic(v.info.TypeOf(conversion)) {
		return nil
	}

	address, ok := ast.Unparen(conversion.Args[0]).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return nil
	}

	element, ok := ast.Unparen(address.X).(*ast.IndexExpr)

	if !ok {
		return nil
	}

	switch elements := types.Unalias(v.info.TypeOf(element.X)).(type) {
	case *types.Slice:
		if isPlainNumber(elements.Elem()) {
			return element
		}
	case *types.Array:
		if isPlainNumber(elements.Elem()) {
			return element
		}
	}

	return nil
}

// isPlainNumber reports whether t is one of Go's own integer or float types, or an alias of one.
func isPlainNumber(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)

	return ok && basic.Info()&(types.IsInteger|types.IsFloat) != 0 && basic.Info()&types.IsUntyped == 0
}
