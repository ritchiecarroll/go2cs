// pointerArithmetic.go - Gbtc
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
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// pointerArithmeticSentinel stands for the `uintptr(P)` leaf while the rest of an arithmetic form is rendered.
// The sum is rendered once, whole, by the ordinary binary-expression path, so every term keeps the casts and
// parentheses it has always had; the sentinel is then cut from the front of the text.
const pointerArithmeticSentinel = "ᐧpointerArithmeticBaseᐧ"

// pointerArithmeticLeaf returns the `uintptr(P)` conversion of an arithmetic form, when callExpr is one: a
// conversion to unsafe.Pointer whose operand is a chain of `+`, `-`, `&^` and `&` whose LEFTMOST operand is a
// conversion to uintptr of an unsafe.Pointer value. The leftmost position is go vet's rule (unsafeptr's isSafeArith):
// in `off + uintptr(p)` the pointer is not the base of the sum, and the form stays a number. vet admits `+`, `-` and
// `&^`; `&` is here for `& ^mask`, which is `&^ mask` spelled out, and any other `&` of a pointer,
// `uintptr(p) & 0xfff`, takes the same way: as in Go it answers a small number, and reading there panics. rounded reports that a mask is in the chain.
func (v *Visitor) pointerArithmeticLeaf(callExpr *ast.CallExpr) (leaf *ast.CallExpr, rounded bool) {
	if len(callExpr.Args) != 1 || !v.callExprIsTypeConversion(callExpr) {
		return nil, false
	}

	if !isUnsafePointerBasic(v.info.TypeOf(callExpr)) {
		return nil, false
	}

	node := ast.Unparen(callExpr.Args[0])

	if _, isBinary := node.(*ast.BinaryExpr); !isBinary {
		return nil, false
	}

	for {
		binary, isBinary := node.(*ast.BinaryExpr)

		if !isBinary {
			break
		}

		switch binary.Op {
		case token.ADD, token.SUB:
		case token.AND_NOT, token.AND:
			rounded = true
		default:
			return nil, false
		}

		node = ast.Unparen(binary.X)
	}

	leaf, isCall := node.(*ast.CallExpr)

	if !isCall || len(leaf.Args) != 1 || !v.callExprIsTypeConversion(leaf) {
		return nil, false
	}

	if target, isBasic := types.Unalias(v.info.TypeOf(leaf)).(*types.Basic); !isBasic || target.Kind() != types.Uintptr {
		return nil, false
	}

	if !isUnsafePointerBasic(v.info.TypeOf(leaf.Args[0])) {
		return nil, false
	}

	return leaf, rounded
}

// isUnsafePointerBasic reports whether t is unsafe.Pointer itself, or an alias of it. A DEFINED type over
// unsafe.Pointer is a different C# type and takes no part in these emissions.
func isUnsafePointerBasic(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, isBasic := types.Unalias(t).(*types.Basic)

	return isBasic && basic.Kind() == types.UnsafePointer
}

// pointerArithmeticEmission renders an arithmetic form as `@unsafe.Add(P', n)`. A difference keeps Go's
// wrapping arithmetic: `uintptr(P) - n` is `P + (0 - n)` modulo the word, so the offset is `(uintptr)0 - n`.
// A sum whose rendering does not begin with the leaf is left to the number form, and the site is named. A rounded form
// (above) is a move to the number instead, with P's own number in the leaf's place.
func (v *Visitor) pointerArithmeticEmission(callExpr *ast.CallExpr) (string, bool) {
	leaf, rounded := v.pointerArithmeticLeaf(callExpr)

	if leaf == nil {
		return "", false
	}

	sum := v.pointerArithmeticSum(callExpr, leaf)

	if rounded {
		if strings.Count(sum, pointerArithmeticSentinel) != 1 {
			v.showWarning("@pointerArithmeticEmission - line %d: `unsafe.Pointer(uintptr(P) &^ m)` did not render with P once (got %q); the pointer is made from the number and keeps nothing", v.fset.Position(callExpr.Pos()).Line, sum)
			return "", false
		}

		base := leaf.Args[0]
		v.markCarriedPointerConversion(base)
		number := v.getTempVarName("at")

		return fmt.Sprintf("@unsafe.MoveTo(@unsafe.Number(%s, out var %s), %s)", v.convExpr(base, nil), number, strings.Replace(sum, pointerArithmeticSentinel, number, 1)), true
	}

	offset, ok := pointerArithmeticOffset(sum)

	if !ok {
		v.showWarning("@pointerArithmeticEmission - line %d: `unsafe.Pointer(uintptr(P) + n)` did not render with P first (got %q); the pointer is made from the number and keeps nothing", v.fset.Position(callExpr.Pos()).Line, sum)
		return "", false
	}

	// P is consumed as a pointer: a receiver conversion there renders its box.
	base := leaf.Args[0]
	v.markCarriedPointerConversion(base)

	return fmt.Sprintf("@unsafe.Add(%s, %s)", v.convExpr(base, nil), offset), true
}

// pointerArithmeticSum renders the sum of an arithmetic form, with the sentinel in the place of its leaf.
func (v *Visitor) pointerArithmeticSum(callExpr, leaf *ast.CallExpr) string {
	saved := v.pointerArithmeticBase
	v.pointerArithmeticBase = leaf
	sum := v.convExpr(ast.Unparen(callExpr.Args[0]), nil)
	v.pointerArithmeticBase = saved

	return sum
}

// pointerArithmeticOffset is what the rendered sum adds to its leaf, or false where the leaf is not first in it, once.
func pointerArithmeticOffset(sum string) (string, bool) {
	var offset string

	switch {
	case strings.HasPrefix(sum, pointerArithmeticSentinel+" + "):
		offset = sum[len(pointerArithmeticSentinel)+3:]
	case strings.HasPrefix(sum, pointerArithmeticSentinel+" - "):
		offset = "(uintptr)0" + sum[len(pointerArithmeticSentinel):]
	}

	return offset, offset != "" && !strings.Contains(offset, pointerArithmeticSentinel)
}

// markCarriedPointerArgument marks the first argument of unsafe.Add: golib receives it as a pointer.
func (v *Visitor) markCarriedPointerArgument(callExpr *ast.CallExpr) {
	if len(callExpr.Args) != 2 {
		return
	}

	selectorExpr, isSelector := callExpr.Fun.(*ast.SelectorExpr)

	if !isSelector {
		return
	}

	if builtin, isBuiltin := v.info.Uses[selectorExpr.Sel].(*types.Builtin); !isBuiltin || builtin.Pkg() != types.Unsafe || builtin.Name() != "Add" {
		return
	}

	v.markCarriedPointerConversion(callExpr.Args[0])
}

// markCarriedPointerConversion records that expr, when it is an `unsafe.Pointer(x)` conversion, is handed to
// golib as a pointer. Keyed on the conversion's node, so it can only apply to the conversion this use wraps.
func (v *Visitor) markCarriedPointerConversion(expr ast.Expr) {
	conversion, isCall := ast.Unparen(expr).(*ast.CallExpr)

	if !isCall || len(conversion.Args) != 1 || !v.callExprIsTypeConversion(conversion) || !isUnsafePointerBasic(v.info.TypeOf(conversion)) {
		return
	}

	if v.carriedPointerCasts == nil {
		v.carriedPointerCasts = map[*ast.CallExpr]bool{}
	}

	v.carriedPointerCasts[conversion] = true
}

// receiverPointerFromBox renders `unsafe.Pointer(recv)` from the receiver's BOX wherever the box is in scope,
// and reports false only where it is not (a `[GoRecv] this ref T` receiver: the caller keeps FromRef). As an
// unsafe.Pointer value it is `@unsafe.Pointer.FromPinnedBox(Ꮡrecv)`, with no cast, at every use: a call
// argument, a return, a store, unsafe.Add's first argument and an arithmetic P alike. A cast would turn it into a
// number, which keeps nothing (10.3), and in Go every one of those uses is a pointer. Under Go's own
// `uintptr(...)` it is the bare box, and the enclosing conversion's `(uintptr)` cast reads its number, as it does
// for any other pointer operand (markDeadUnsafePointerBox). pointerName is the name the conversion spells:
// `@unsafe.Pointer`, or an alias of it.
func (v *Visitor) receiverPointerFromBox(callExpr *ast.CallExpr, pointerName string) (string, bool) {
	arg := callExpr.Args[0]

	if !v.exprHasReceiverBoxInScope(arg) {
		return "", false
	}

	identContext := DefaultIdentContext()
	identContext.isPointer = true
	box := v.convExpr(arg, []ExprContext{identContext})

	if v.deadUnsafePointerBoxes[callExpr] && !v.carriedPointerCasts[callExpr] {
		return box, true
	}

	return fmt.Sprintf("%s.FromPinnedBox(%s)", pointerName, box), true
}
