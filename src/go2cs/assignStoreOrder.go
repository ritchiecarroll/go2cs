// assignStoreOrder.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the ORDER OF THE STORES of a `:=` that reuses a variable. Go evaluates every expression on the right of
// an assignment before it stores anything. Such a `:=` (`x, y := f(), g()`) written as one C# statement per target stores
// x before g runs, so a later expression that can reach x sees the new value, or has its own write to x overwritten too
// early. One C# deconstruction evaluates the whole right side first (defineStoresEarly).
package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// defineStoresEarly reports whether writing a mixed `:=` (or an `=` with a blank target) as one statement per target
// lets a right-hand side see an earlier target's store: a later right-hand side names the target, or holds a call or a
// receive while something other than this statement can reach the target (varIsShared).
func (v *Visitor) defineStoresEarly(lhsExprs, rhsExprs []ast.Expr) bool {
	if v.lhsReusedInLaterRhs(lhsExprs, rhsExprs) {
		return true
	}

	for i, lhs := range lhsExprs {
		ident, isIdent := ast.Unparen(lhs).(*ast.Ident)

		if !isIdent || ident.Name == "_" || !v.isReassignment(ident) {
			continue
		}

		for _, rhs := range rhsExprs[min(i+1, len(rhsExprs)):] {
			if v.runsOtherCode(rhs) {
				if v.varIsShared(v.info.ObjectOf(ident)) {
					return true
				}

				break
			}
		}
	}

	return false
}

// runsOtherCode reports whether evaluating expr calls a function or receives from a channel. A func literal's body does
// not run where the literal stands, and a conversion or a builtin runs none of the program's code.
func (v *Visitor) runsOtherCode(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.UnaryExpr:
			found = found || n.Op == token.ARROW
		case *ast.CallExpr:
			callee := v.info.Types[n.Fun]
			found = found || !callee.IsType() && !callee.IsBuiltin()
		}

		return !found
	})

	return found
}

// varIsShared reports whether code outside the statement at hand can read or write the variable obj: its address is
// taken (varAddressTaken), a func literal captures it, or it is a named result, which the caller or a deferred call can
// read after a panic.
func (v *Visitor) varIsShared(obj types.Object) bool {
	if v.varAddressTaken(obj) {
		return true
	}

	shared := false

	ast.Inspect(v.currentFuncDecl, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncType:
			if n.Results != nil && n.Results.Pos() <= obj.Pos() && obj.Pos() < n.Results.End() {
				shared = true
			}
		case *ast.FuncLit:
			if obj.Pos() >= n.Pos() && obj.Pos() < n.End() {
				return true
			}

			ast.Inspect(n.Body, func(inner ast.Node) bool {
				if ident, isIdent := inner.(*ast.Ident); isIdent && v.info.Uses[ident] == obj {
					shared = true
				}

				return !shared
			})
		}

		return !shared
	})

	return shared
}

// varAddressTaken reports whether a pointer can lead to the variable obj: its address is taken by `&`, or by a method
// call or a slice expression on it. A variable that is not a local of the current function is answered as taken.
func (v *Visitor) varAddressTaken(obj types.Object) bool {
	decl := v.currentFuncDecl

	if obj == nil || decl == nil || obj.Pos() < decl.Pos() || obj.Pos() > decl.End() {
		return true
	}

	taken := false

	ast.Inspect(decl, func(node ast.Node) bool {
		var addressed ast.Expr

		switch n := node.(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				addressed = n.X
			}
		case *ast.SliceExpr:
			if _, isArray := underlyingOf(v.info.TypeOf(n.X)).(*types.Array); isArray {
				addressed = n.X
			}
		case *ast.SelectorExpr:
			if selection := v.info.Selections[n]; selection != nil && selection.Kind() == types.MethodVal {
				receiver := selection.Obj().(*types.Func).Signature().Recv()

				if isPointer(receiver.Type()) && !isPointer(v.info.TypeOf(n.X)) {
					addressed = n.X
				}
			}
		}

		taken = taken || addressed != nil && rootIdentObject(addressed, v.info) == obj

		return !taken
	})

	return taken
}
