// reflectAddressPointer.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns two emissions that keep a derived pointer a POINTER until golib has it
// (docs/phase4/DESIGN-interior-pointer-root.md 4.2 and 4.3, with 10.2 and 10.3):
//
//   - THE ARITHMETIC FORM. Go's `unsafe.Pointer(uintptr(P) + n)`, written in one expression, is the valid
//     form of pointer arithmetic (package unsafe, rule 3) and the form `go vet`'s unsafeptr check admits. It is
//     emitted `@unsafe.Add(P', n)`: golib moves the pointer, and the moved pointer keeps what P carried. The
//     number form it replaces, `(@unsafe.Pointer)((uintptr)P + n)`, made a pointer from a number, and a number
//     carries nothing.
//
//   - THE ROUNDED FORM. `unsafe.Pointer((uintptr(P) + 63) &^ 63)`, how a program finds an aligned place in a buffer, is
//     the same rule 3 ("it is also valid to use &^ to round pointers") and admitted by the same check. What it adds to P
//     is read from P's own number, so it is emitted as a move of P to the number it computes:
//     `@unsafe.MoveTo(@unsafe.Number(P', out var atᴛ1), (atᴛ1 + 63) & ~(uintptr)63)`. P is evaluated once, first, and the
//     moved pointer keeps what P carried, as unsafe.Add's does. As a number it kept nothing: the buffer moved at the
//     next compacting collection, and the program went on writing where it had been. `& ^mask` is the same rounding.
//
//   - THE RECEIVER FROM ITS BOX. `unsafe.Pointer(recv)` inside a method, with recv a pointer receiver or a
//     pointer parameter that renders as its pointee, is minted from the receiver's BOX wherever the box is in
//     scope: `@unsafe.Pointer.FromPinnedBox(Ꮡrecv)`, the pointer that keeps the receiver alive and names it for
//     as long as it lives, as Go's does. Every use of the conversion is an unsafe.Pointer value in Go (a call
//     argument, a return, a store, unsafe.Add's first argument, the P of an arithmetic form) except the operand
//     of Go's own `uintptr(...)`, where the bare box is emitted and the enclosing cast reads its number. Only a
//     `[GoRecv] this ref T recv` receiver, which has no box, keeps `@unsafe.Pointer.FromRef(ref recv)`
//     (docs/phase4/DESIGN-interior-pointer-root.md 10.12).

package main

import (
	"go/ast"
	"go/types"
	"strings"
)

// reflectAddressPointerEmission renders unsafe's rule 5, `unsafe.Pointer(v.Pointer())` and
// `unsafe.Pointer(v.UnsafeAddr())` with v a reflect.Value. Go's pointer keeps the variable it is made of; the number
// alone keeps nothing, so converted as written the variable could be collected, or moved, between the two conversions
// and a later write through the pointer was lost with no report. The pointer is asked of the Value instead:
// PointerPointer, the pointer that UnsafePointer gives with the refusal of Pointer, and UnsafeAddrPointer, UnsafeAddr's
// number carried with its box (both in core/reflect/value_impl.cs). ok is false for every other operand.
func (v *Visitor) reflectAddressPointerEmission(arg ast.Expr) (string, bool) {
	call, isCall := ast.Unparen(arg).(*ast.CallExpr)

	if !isCall || len(call.Args) != 0 {
		return "", false
	}

	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !isSelector {
		return "", false
	}

	// reflect.Value's own method: one promoted through an embedding struct has no UnsafeAddrPointer beside it.
	selection := v.info.Selections[selector]

	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 {
		return "", false
	}

	method, isFunc := selection.Obj().(*types.Func)

	if !isFunc || method.Pkg() == nil || method.Pkg().Path() != "reflect" {
		return "", false
	}

	receiver := method.Type().(*types.Signature).Recv().Type()

	if named, isNamed := types.Unalias(receiver).(*types.Named); !isNamed || named.Obj().Name() != "Value" {
		return "", false
	}

	var suffix string

	switch method.Name() {
	case "Pointer":
		suffix = ".PointerPointer()"
	case "UnsafeAddr":
		suffix = ".UnsafeAddrPointer()"
	default:
		return "", false
	}

	value, found := strings.CutSuffix(v.convExpr(call, nil), "."+method.Name()+"()")

	if !found {
		return "", false
	}

	return value + suffix, true
}
