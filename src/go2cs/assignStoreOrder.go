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
	"slices"
)

// defineStoresEarly reports whether writing a mixed `:=` (or an `=` with a blank target) as one statement per target
// lets a right-hand side see an earlier target's store: a later right-hand side names the target, holds a call or a
// receive or can panic while something other than this statement can reach the target (varIsShared), or reads through a
// pointer or a slice while one can lead to the target (varAddressTaken). An element, a field or a dereference, which only
// an `=` with a blank target has here, is in reach of other code.
func (v *Visitor) defineStoresEarly(lhsExprs, rhsExprs []ast.Expr) bool {
	if v.lhsReusedInLaterRhs(lhsExprs, rhsExprs) {
		return true
	}

	for i, lhs := range lhsExprs {
		later := rhsExprs[min(i+1, len(rhsExprs)):]
		canSeeOrStop := slices.ContainsFunc(later, v.runsOtherCode) || slices.ContainsFunc(later, v.readMayPanic)
		ident, isIdent := ast.Unparen(lhs).(*ast.Ident)

		if !isIdent && canSeeOrStop {
			return true
		}

		if !isIdent || ident.Name == "_" || !v.isReassignment(ident) {
			continue
		}

		if canSeeOrStop && v.varIsShared(v.info.ObjectOf(ident)) ||
			slices.ContainsFunc(later, v.readsThroughPointer) && v.varAddressTaken(v.info.ObjectOf(ident)) {
			return true
		}
	}

	return false
}

// lastTargetTakenAhead answers where the last target of a parallel assignment begins whose location is taken ahead of the
// statement (writeTupleLocations in visitAssignStmt) while an earlier target stays in it, or NoPos. Go evaluates the targets
// from left to right, so the calls before it move ahead too: `k()[i()], v()[j()] = 1, [2]int{1, 2}` runs k, i, v, j.
func (v *Visitor) lastTargetTakenAhead(assignStmt *ast.AssignStmt) token.Pos {
	last := token.NoPos

	if len(assignStmt.Lhs) < 2 {
		return last
	}

	var storedAfter []ast.Expr
	earlierStays := false

	for i, target := range assignStmt.Lhs {
		_, isWord := v.unsafePointerWordOperand(target)
		isStoredAfter := v.valueAssignInPlace(assignStmt, target) || assignStmt.Tok == token.ASSIGN && (isWord || v.isHeaderStoreTarget(target)) ||
			slices.ContainsFunc(storedAfter, func(earlier ast.Expr) bool { return v.targetsCanOverlap(earlier, target) })

		if isStoredAfter {
			storedAfter = append(storedAfter, target)
		}

		if _, isIdent := ast.Unparen(target).(*ast.Ident); isIdent {
			continue
		}

		if earlierStays && (isStoredAfter || v.earlierTargetStoresMap(assignStmt.Lhs[:i], target)) {
			last = target.Pos()
		}

		earlierStays = earlierStays || !isStoredAfter
	}

	return last
}

// readsThroughPointer reports whether evaluating expr reads or writes memory a pointer or a slice leads to: a
// dereference, a field reached through a pointer, an element of a slice or of a pointer to an array, a conversion that
// copies a slice's elements, or an append or a copy, which read their source's elements and can write their target's. A
// func literal's body does not run where the literal stands.
func (v *Visitor) readsThroughPointer(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.StarExpr:
			found = found || !v.info.Types[n].IsType()
		case *ast.SelectorExpr:
			selection := v.info.Selections[n]
			found = found || selection != nil && selection.Kind() == types.FieldVal && selection.Indirect()
		case *ast.IndexExpr:
			found = found || v.canViewElements(n.X)
		case *ast.CallExpr:
			switch callee := v.info.Types[n.Fun]; {
			case callee.IsType():
				found = found || len(n.Args) == 1 && v.canViewElements(n.Args[0]) && !v.alwaysViewsElements(n)
			case callee.IsBuiltin() && len(n.Args) > 1:
				found = found || builtinIsNamed(n.Fun, "append") || builtinIsNamed(n.Fun, "copy")
			}
		}

		return !found
	})

	return found
}

// builtinIsNamed reports whether fun, the callee of a call to a builtin function, is the builtin called name.
func builtinIsNamed(fun ast.Expr, name string) bool {
	ident, isIdent := ast.Unparen(fun).(*ast.Ident)

	return isIdent && ident.Name == name
}

// canViewElements reports whether expr can be a slice or a pointer to an array, whose elements other code can hold too.
// A type parameter can be one when a type of its type set is.
func (v *Visitor) canViewElements(expr ast.Expr) bool {
	return slices.ContainsFunc(typesOfTypeSet(v.info.TypeOf(expr)), viewsElements)
}

// alwaysViewsElements is canViewElements for every type of a type parameter's type set.
func (v *Visitor) alwaysViewsElements(expr ast.Expr) bool {
	exprTypes := typesOfTypeSet(v.info.TypeOf(expr))

	return len(exprTypes) > 0 && !slices.ContainsFunc(exprTypes, func(t types.Type) bool { return !viewsElements(t) })
}

// typesOfTypeSet answers the types of a type parameter's type set, and any other type alone.
func typesOfTypeSet(t types.Type) []types.Type {
	if t == nil {
		return nil
	}

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return typeParamTermTypes(typeParam)
	}

	return []types.Type{t}
}

// viewsElements reports whether t is a slice or a pointer to an array.
func viewsElements(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Slice:
		return true
	case *types.Pointer:
		_, isArray := t.Elem().Underlying().(*types.Array)
		return isArray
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

// varAddressTaken reports whether a pointer can lead to the variable obj: its address, or that of a field or an array
// element inside it, is taken by `&`, or by a method call or a slice expression. A variable that is not a local of the current function is answered as taken.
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
			if _, isArray := arrayCore(v.info.TypeOf(n.X)); isArray {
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

		taken = taken || addressed != nil && rootIdentObject(v.variableHolding(addressed), v.info) == obj

		return !taken
	})

	return taken
}

// variableHolding answers the expression whose own storage holds expr's: `n` for the field `n.inner.val` and for the array
// element `n.arr[1]`. A field reached through a pointer, or an element of a slice, is stored outside n and ends the walk.
func (v *Visitor) variableHolding(expr ast.Expr) ast.Expr {
	for {
		expr = ast.Unparen(expr)

		switch n := expr.(type) {
		case *ast.SelectorExpr:
			if selection := v.info.Selections[n]; selection == nil || selection.Kind() != types.FieldVal || selection.Indirect() {
				return expr
			}

			expr = n.X
		case *ast.IndexExpr:
			if _, isArray := arrayCore(v.info.TypeOf(n.X)); !isArray {
				return expr
			}

			expr = n.X
		default:
			return expr
		}
	}
}

// assignSeparator is what follows one target of an assignment that is written as one statement per target. The clauses
// of a C# for hold a list of expressions, `for (n = 2, _ = k; …)`, and no semicolon of their own.
func (v *Visitor) assignSeparator(format FormattingContext, last bool) string {
	if !format.includeSemiColon && (last || format.forInit || v.inForPost) {
		if last {
			return ""
		}

		return ", "
	}

	return ";"
}
