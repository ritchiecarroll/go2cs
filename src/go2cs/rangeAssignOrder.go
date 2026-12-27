// rangeAssignOrder.go - Gbtc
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

// rangePairStores is the two per-iteration stores of a two-target range clause, in the order the body runs them.
func (v *Visitor) rangePairStores(rangeStmt *ast.RangeStmt, keyStore, valueStore string) string {
	if rangeStmt.Tok == token.ASSIGN && v.rangeValueStoredFirst(rangeStmt) {
		return valueStore + keyStore
	}

	return keyStore + valueStore
}

// rangeValueStoredFirst reports whether `for k, v = range x`, which assigns two targets that exist, must store the
// value before the key. Go assigns the pair as `k, v = key, value` does: it evaluates the operands of both targets,
// then stores. So `for i, a[i] = range x` stores each value at the index the PREVIOUS iteration left in i, while the
// emitted loop body stores one target after the other. Storing the value first gives its operands the old key.
//
// The order changes only where the value's target can read the key: one of its operands spells the key's target, or
// runs a call, which may read it. A key target that runs a call itself keeps the written order of the two calls, and a
// value target inside the key's variable (`for k, k[0] = range m`, k an array) must be stored last, as Go stores it.
//
// A range over a function is not asked: there the Go compiler itself stores the key, then evaluates the value's target
// (its rangefunc rewrite makes two statements), as the emitted body does.
func (v *Visitor) rangeValueStoredFirst(rangeStmt *ast.RangeStmt) bool {
	if rangeStmt.Key == nil || rangeStmt.Value == nil || v.exprRunsCallOrReceive(rangeStmt.Key) {
		return false
	}

	// A blank key is never spelled in an operand, and a call then swaps nothing, since the key has no store.
	key := types.ExprString(ast.Unparen(rangeStmt.Key))
	target := ast.Unparen(rangeStmt.Value)
	var operands []ast.Expr

	// Walk from the target to the variable or the reference that holds it, gathering the operands on the way.
	for walking := true; walking; {
		if types.ExprString(target) == key {
			return false
		}

		switch expr := target.(type) {
		case *ast.SelectorExpr:
			if _, isPointer := v.info.TypeOf(expr.X).Underlying().(*types.Pointer); isPointer {
				operands, walking = append(operands, expr.X), false
			}

			target = ast.Unparen(expr.X)
		case *ast.IndexExpr:
			operands = append(operands, expr.Index)

			if _, isArray := v.info.TypeOf(expr.X).Underlying().(*types.Array); !isArray {
				operands, walking = append(operands, expr.X), false
			}

			target = ast.Unparen(expr.X)
		case *ast.StarExpr:
			operands, walking = append(operands, expr.X), false
		default:
			walking = false
		}
	}

	for _, operand := range operands {
		if v.exprRunsCallOrReceive(operand) {
			return true
		}

		reads := false

		ast.Inspect(operand, func(node ast.Node) bool {
			if expr, ok := node.(ast.Expr); ok && types.ExprString(expr) == key {
				reads = true
			}

			return !reads
		})

		if reads {
			return true
		}
	}

	return false
}
