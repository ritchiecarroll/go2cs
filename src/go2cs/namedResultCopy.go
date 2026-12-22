// namedResultCopy.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// namedResultCopy gives the caller of a function its own copy of a named result that the function kept:
//
//	func f(t [2]int) (r [2]int, p *[2]int) { r = t; p = &r; return }
//
// In Go the caller receives r's value, and p names the variable r, which lives on. The emitted array is a struct over
// shared storage, so `return (r, p)` handed out one array under both names. The copy is the one an explicit
// `return r, p` takes. A result nothing keeps (variableKept) hands over its own storage and reads as in Go.
//
// rendered is the result as the return reads it, which for a boxed result after deferred calls is its box's value.
func (v *Visitor) namedResultCopy(result *types.Var, rendered string) string {
	if !typeMayNeedValueClone(result.Type()) || !v.variableKept(result) {
		return rendered
	}

	return appendValueClone(rendered, result.Type())
}

// variableKept reports whether something can still reach a local variable after its function has returned: its
// address, or that of an element or field inside it, is taken; it is sliced; a pointer method is called on it; or a
// function literal that can outlive the return uses it.
func (v *Visitor) variableKept(variable *types.Var) bool {
	scope := v.addressTakenScope(variable)

	if scope == nil {
		return false
	}

	kept := false

	var stack []ast.Node

	ast.Inspect(scope, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if kept {
			return false
		}

		stack = append(stack, n)

		if ident, isIdent := n.(*ast.Ident); isIdent && v.info.Uses[ident] == variable {
			kept = usedInLastingLiteral(variable, stack) || v.addressKept(stack)
		}

		return true
	})

	return kept
}

// usedInLastingLiteral reports whether the use at the top of stack lies in a function literal, inside obj's function,
// that can run after that function returns. A literal called where it is written, directly or by defer, cannot.
func usedInLastingLiteral(obj types.Object, stack []ast.Node) bool {
	for i, n := range stack {
		lit, isLit := n.(*ast.FuncLit)

		if !isLit || nodeContains(lit, obj.Pos()) {
			continue
		}

		// The body of a range over a function (rangeFuncLowering.go): its state refuses a call made after the loop.
		if isRangeFuncLit(lit) {
			continue
		}

		// The node that holds the literal, past any parentheses.
		at := i - 1

		for at > 0 {
			if _, isParen := stack[at].(*ast.ParenExpr); !isParen {
				break
			}

			at--
		}

		call, isCall := stack[at].(*ast.CallExpr)

		if !isCall || ast.Unparen(call.Fun) != lit {
			return true
		}

		if _, isGo := stack[at-1].(*ast.GoStmt); isGo {
			return true
		}
	}

	return false
}

// addressKept reports whether the use at the top of stack yields a pointer to the variable's storage, or a slice of it,
// that the use does not finish with at once. The path from the variable goes through the fields and array elements it
// holds by value; a pointer, a slice or a map on the way leads to other storage.
func (v *Visitor) addressKept(stack []ast.Node) bool {
	at := len(stack) - 1
	operand := stack[at].(ast.Expr)

	for at--; at > 0; at-- {
		switch node := stack[at].(type) {
		case *ast.ParenExpr:
			operand = node
		case *ast.IndexExpr:
			if node.X != operand || !v.hasArrayCore(v.getExprType(operand)) {
				return false
			}

			operand = node
		case *ast.SelectorExpr:
			selection := v.info.Selections[node]

			if selection == nil || selection.Indirect() {
				return false
			}

			if selection.Kind() != types.FieldVal {
				method, isFunc := selection.Obj().(*types.Func)

				if !isFunc {
					return false
				}

				// `r.keep()` is `(&r).keep()`, and the method can keep its receiver. So can a method value.
				_, takesAddress := types.Unalias(method.Signature().Recv().Type()).(*types.Pointer)
				return takesAddress
			}

			operand = node
		case *ast.SliceExpr:
			return node.X == operand && v.hasArrayCore(v.getExprType(operand)) && !v.sliceFinishedAtOnce(node, stack[at-1])
		case *ast.UnaryExpr:
			return node.Op == token.AND
		default:
			return false
		}
	}

	return false
}

// sliceFinishedAtOnce reports whether parent, which holds the slice expression, is a use that keeps no part of it:
// `copy(r[:], b)`, `len(r[:])`, `clear(r[:])`, `append(b, r[:]...)`, `string(r[:])` and `range r[:]`.
func (v *Visitor) sliceFinishedAtOnce(slice *ast.SliceExpr, parent ast.Node) bool {
	switch node := parent.(type) {
	case *ast.RangeStmt:
		return node.X == slice
	case *ast.CallExpr:
		if v.info.Types[node.Fun].IsType() {
			basic, isBasic := v.getExprType(node).Underlying().(*types.Basic)
			return isBasic && basic.Info()&types.IsString != 0
		}

		ident, isIdent := ast.Unparen(node.Fun).(*ast.Ident)

		if !isIdent {
			return false
		}

		builtin, isBuiltin := v.info.Uses[ident].(*types.Builtin)

		if !isBuiltin {
			return false
		}

		switch builtin.Name() {
		case "copy", "len", "cap", "clear":
			return true
		case "append":
			return node.Args[0] != slice && node.Ellipsis.IsValid()
		}
	}

	return false
}
