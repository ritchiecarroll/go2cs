// discardedDereference.go - Gbtc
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
	"slices"
)

// A DEREFERENCE WHOSE VALUE THE PROGRAM DOES NOT USE.
//
//	func (n *node) set(v int) {
//		_ = *n // panic early if n is nil
//		steps++
//		n.v = v
//	}
//
// Go reads *n, so a nil n panics at that line. The C# parameter is a reference to the struct, `this ref node n`, and the
// C# compiler carries out no read whose value nothing takes: `_ = n;` and `_ = n.v;` did nothing. So where the value is
// thrown away the pointer is checked in words, `_ = builtin.nonnil(ref n);`.

// markDiscardedDereferences finds the pointer parameters and receivers that body dereferences for a value it does not
// use: on the right of `_ =`, as the value of a local variable that nothing but `_ =` reads, or in the head of an `if` or
// a `switch` that decides nothing.
func (v *Visitor) markDiscardedDereferences(body *ast.BlockStmt) {
	v.discardedDereferences, v.discardedMethodValues = nil, nil

	if body == nil {
		return
	}

	var read map[types.Object]bool

	unread := func(target ast.Expr) bool {
		ident, isIdent := ast.Unparen(target).(*ast.Ident)

		if !isIdent {
			return false
		}

		if ident.Name == "_" {
			return true
		}

		local, isVar := v.info.ObjectOf(ident).(*types.Var)

		if !isVar || local.IsField() || local.Pos() < body.Pos() || local.Pos() >= body.End() {
			return false
		}

		if read == nil {
			read = v.localsRead(body)
		}

		return !read[local]
	}

	ast.Inspect(body, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			if len(stmt.Lhs) == len(stmt.Rhs) && (stmt.Tok == token.ASSIGN || stmt.Tok == token.DEFINE) {
				for i, target := range stmt.Lhs {
					if unread(target) {
						v.markDiscardedValue(stmt.Rhs[i], nil)
					}
				}
			}
		case *ast.ValueSpec:
			if len(stmt.Names) == len(stmt.Values) {
				for i, name := range stmt.Names {
					if unread(name) {
						v.markDiscardedValue(stmt.Values[i], nil)
					}
				}
			}
		case *ast.IfStmt:
			if len(stmt.Body.List) == 0 && stmt.Else == nil {
				v.markDiscardedValue(stmt.Cond, nil)
			}
		case *ast.SwitchStmt:
			if stmt.Tag != nil && decidesNothing(stmt) {
				v.markDiscardedValue(stmt.Tag, nil)
			}
		}

		return true
	})
}

// decidesNothing reports whether the switch does the same whatever its tag is: `switch p.v {}`, one with a default alone,
// or one whose cases are all empty.
func decidesNothing(stmt *ast.SwitchStmt) bool {
	compares, runs := false, false

	for _, clause := range stmt.Body.List {
		clause := clause.(*ast.CaseClause)
		compares = compares || clause.List != nil
		runs = runs || len(clause.Body) != 0
	}

	return !compares || !runs
}

// localsRead returns the variables that body reads anywhere but alone on the right of `_ =`. An assignment to a
// variable does not read it.
func (v *Visitor) localsRead(body *ast.BlockStmt) map[types.Object]bool {
	read := map[types.Object]bool{}
	unused := map[*ast.Ident]bool{}

	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			if node.Tok != token.ASSIGN {
				return true
			}

			for i, target := range node.Lhs {
				ident, isIdent := ast.Unparen(target).(*ast.Ident)

				if !isIdent {
					continue
				}

				unused[ident] = true

				if ident.Name == "_" && len(node.Lhs) == len(node.Rhs) {
					if value, isIdent := ast.Unparen(node.Rhs[i]).(*ast.Ident); isIdent {
						unused[value] = true
					}
				}
			}
		case *ast.Ident:
			if object := v.info.Uses[node]; object != nil && !unused[node] {
				read[object] = true
			}
		}

		return true
	})

	return read
}

// markDiscardedValue marks the pointer names that expr dereferences on its way to a value nothing takes, each once, and
// returns checked with them added: the pointers that are known not to be nil once expr is evaluated. An operand of a
// call, an index or a composite literal is passed to a C# member, and so is read already.
func (v *Visitor) markDiscardedValue(expr ast.Expr, checked []types.Object) []types.Object {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return v.markDiscardedValue(expr.X, checked)
	case *ast.UnaryExpr:
		if expr.Op != token.AND && expr.Op != token.ARROW {
			return v.markDiscardedValue(expr.X, checked)
		}
	case *ast.BinaryExpr:
		checked = v.markDiscardedValue(expr.X, checked)
		both := v.markDiscardedValue(expr.Y, checked)

		// The right of && and || need not be evaluated.
		if expr.Op != token.LAND && expr.Op != token.LOR {
			return both
		}
	case *ast.CallExpr:
		if callee, known := v.info.Types[expr.Fun]; known && callee.IsType() && len(expr.Args) == 1 {
			return v.markDiscardedValue(expr.Args[0], checked)
		}
	case *ast.StarExpr:
		return v.markDereferenced(expr.X, checked)
	case *ast.SelectorExpr:
		if selection, isSelection := v.info.Selections[expr]; isSelection && selection.Kind() == types.FieldVal {
			return v.markDereferenced(expr.X, checked)
		}

		// The C# compiler drops a delegate that nothing reads, and the null check of its receiver with it.
		if v.interfaceMethodValue(expr) {
			if v.discardedMethodValues == nil {
				v.discardedMethodValues = map[*ast.SelectorExpr]bool{}
			}

			v.discardedMethodValues[expr] = true
		}
	}

	return checked
}

func (v *Visitor) markDereferenced(operand ast.Expr, checked []types.Object) []types.Object {
	ident, isIdent := ast.Unparen(operand).(*ast.Ident)

	if !isIdent {
		return v.markDiscardedValue(operand, checked)
	}

	pointer := v.info.ObjectOf(ident)

	if pointer == nil || slices.Contains(checked, pointer) {
		return checked
	}

	if v.discardedDereferences == nil {
		v.discardedDereferences = map[*ast.Ident]bool{}
	}

	v.discardedDereferences[ident] = true

	// Clipped, so that the two sides of an && do not write into one array.
	return append(slices.Clip(checked), pointer)
}

// checkedDereference renders ident, a name that markDiscardedDereferences marked, with its nil check. A name that does
// not render as the parameter's reference reads through the pointer's box, which checks for nil itself.
func (v *Visitor) checkedDereference(ident *ast.Ident, context IdentContext) string {
	delete(v.discardedDereferences, ident)
	name := v.convIdent(ident, context)
	v.discardedDereferences[ident] = true

	if name != getSanitizedIdentifier(v.getIdentName(ident)) || v.refClassifyChainRoot(ident) != refRootNullable {
		return name
	}

	return "builtin.nonnil(ref " + name + ")"
}
