// variableAtNumber.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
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
	"strings"
)

// numberDoor is golib's door for the variable at an address that is a number: `@unsafe.Pointer.At<T>(n)`, a C# ref.
const numberDoor = "@unsafe.Pointer.At"

// variableAtNumber renders the variable that `(*T)(unsafe.Pointer(n))` points to, n a uintptr, as `@unsafe.Pointer.At<T>(n)`.
// rendered is the conversion's own emission, and accessor the member that would be read off it.
//
// This is how a C library converted to Go (modernc.org's) reads and writes all its memory: 58,000 places in SQLite. Each was
// `(@unsafe.Pointer.To<T>((@unsafe.Pointer)n)).Value`, which makes an unsafe.Pointer and a box for one read, and a statement
// of SQLite's took five times as long with them as without. A C# ref is the variable, so it is read, stored in, and selected
// from as Go's `(*T)(unsafe.Pointer(n))` is.
//
// The emission decides with the type. Where the operand was rendered as anything but the plain cast of a number
// (`unsafe.Pointer(uintptr(p) + off)` over Go memory is `@unsafe.Pointer.Add(p, off)`, which keeps what p carries), the
// conversion stays. So it does for a T that is a pointer or another reference, whose reads have doors of their own
// (unsafePointerWordDoor.go, funcWordOperations.go), and for an array, which is copied where it is read.
func (v *Visitor) variableAtNumber(conversion ast.Expr, rendered, accessor string) (string, bool) {
	if accessor != ".Value" {
		return "", false
	}

	call, ok := ast.Unparen(conversion).(*ast.CallExpr)

	if !ok || len(call.Args) != 1 || !v.callExprIsTypeConversion(call) {
		return "", false
	}

	pointer, ok := types.Unalias(v.info.TypeOf(call)).(*types.Pointer)

	if !ok || isInherentlyHeapAllocatedType(pointer.Elem()) {
		return "", false
	}

	switch pointer.Elem().Underlying().(type) {
	case *types.Basic, *types.Struct:
	default:
		return "", false
	}

	operand, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)

	if !ok || len(operand.Args) != 1 || !v.callExprIsTypeConversion(operand) || !types.Identical(types.Unalias(v.info.TypeOf(operand)), types.Typ[types.UnsafePointer]) {
		return "", false
	}

	if basic, ok := v.info.TypeOf(operand.Args[0]).Underlying().(*types.Basic); !ok || basic.Kind() != types.Uintptr {
		return "", false
	}

	if isFullyParenthesized(rendered) {
		rendered = rendered[1 : len(rendered)-1]
	}

	door, isDoor := strings.CutPrefix(rendered, typedPointerDoor+"<")
	pointee, number, isCast := strings.Cut(door, ">((@unsafe.Pointer)")

	if !isDoor || !isCast || !strings.HasSuffix(number, ")") {
		return "", false
	}

	number = number[:len(number)-1]

	if isFullyParenthesized(number) {
		number = number[1 : len(number)-1]
	}

	return fmt.Sprintf("%s<%s>(%s)", numberDoor, pointee, number), true
}

// holdsNumbersOnly reports whether a t is a number or a bool, or a struct of such fields all the way down: a type that golib
// keeps without a reference and with each field at Go's offset, so that a t in any memory is read there as Go reads it.
func holdsNumbersOnly(t types.Type) bool {
	switch underlying := t.Underlying().(type) {
	case *types.Basic:
		return underlying.Info()&(types.IsNumeric|types.IsBoolean) != 0
	case *types.Struct:
		for field := range underlying.Fields() {
			if !holdsNumbersOnly(field.Type()) {
				return false
			}
		}

		// C# gives a struct of no fields a byte, where Go gives it none.
		return underlying.NumFields() > 0
	}

	return false
}
