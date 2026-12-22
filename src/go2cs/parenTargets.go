// parenTargets.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"

	"golang.org/x/tools/go/packages"
)

// normalizeParenTargetsInLoad removes the parentheses around every assignment target in the load, before anything reads
// a function body: `(*p), y = y, (*p)` becomes `*p, y = y, (*p)`. The targets are those of `=`, `op=`, `++`, `--`, a
// range clause and a select case's receive.
//
// Go reads the parentheses as grouping alone. Every decision about an assignment reads the target's syntax, whether it
// is a variable, an element, a field or a pointer's target, and none of those took a ParenExpr: a parallel assignment
// with one was emitted as single assignments in a row, `(p.Value) = y; y = (p.Value);`, so a swap lost a value, and
// `(*p), y = 5, a[9]` stored before the index panicked. go/types records the type, the use and the selection on the
// inner node, so dropping the ParenExpr loses no fact a later pass reads.
//
// The name a target reaches through goes the same way, `(a)[i]` and `(s).f`. A dereference, `(*p).f`, keeps its
// parentheses, which bind it.
// A tree a test variant shares with its production package is rewritten once; the rewrite is idempotent.
func normalizeParenTargetsInLoad(loaded []*packages.Package) {
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				switch stmt := node.(type) {
				case *ast.AssignStmt:
					for i, target := range stmt.Lhs {
						stmt.Lhs[i] = unparenTarget(target)
					}
				case *ast.IncDecStmt:
					stmt.X = unparenTarget(stmt.X)
				case *ast.RangeStmt:
					// Absent, each is a nil interface, which ast.Unparen returns as it is.
					stmt.Key, stmt.Value = unparenTarget(stmt.Key), unparenTarget(stmt.Value)
				}

				return true
			})
		}
	})
}

// unparenTarget is target without its own parentheses and without those around a plain operand on its path.
func unparenTarget(target ast.Expr) ast.Expr {
	target = ast.Unparen(target)

	switch expr := target.(type) {
	case *ast.StarExpr:
		expr.X = unparenTargetOperand(expr.X)
	case *ast.IndexExpr:
		expr.X = unparenTargetOperand(expr.X)
	case *ast.SelectorExpr:
		expr.X = unparenTargetOperand(expr.X)
	}

	return target
}

// unparenTargetOperand is unparenTarget for the operand a target reaches through, which keeps the parentheses of
// anything but a name, a field or an element.
func unparenTargetOperand(operand ast.Expr) ast.Expr {
	switch ast.Unparen(operand).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
		return unparenTarget(operand)
	}

	return operand
}
