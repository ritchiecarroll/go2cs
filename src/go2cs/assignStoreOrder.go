// assignStoreOrder.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the ORDER OF THE STORES of a multiple assignment. Go's spec assigns in two phases: the operands on the
// left and every expression on the right are evaluated first, and then "the assignments are carried out in left-to-right
// order". The two halves of that sentence each have a C# form that breaks it:
//
//   - A `:=` that reuses a variable (`x, y := f(), g()`) emitted as one statement per target stores x before g runs, so
//     a later expression that can reach x sees the new value, or has its own write to x overwritten too early. One C#
//     deconstruction evaluates the whole right side first (defineStoresEarly).
//   - An `=` emitted as one C# deconstruction finds every target's location before it stores anything, so in
//     `x[1], x[3] = 4, 5` the index panic of x[3] comes before the store to x[1]; Go stores x[1] and then panics.
//     One statement per target stores left to right (storesTakeOwnStatements).
package main

import (
	"go/ast"
	"go/constant"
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

// storesTakeOwnStatements reports whether an `=` with several targets is written as one statement per target. It is when
// a store after the first can panic (storeCanPanic), a target before it can be read once it has, and storing one by one
// changes nothing else: every right-hand side is plain (storedValueIsPlain), and no store changes what a later one
// reads. Any other shape keeps the deconstruction, whose stores all wait for the last location (docs/KnownIssues.md).
func (v *Visitor) storesTakeOwnStatements(assignStmt *ast.AssignStmt, format FormattingContext) bool {
	if assignStmt.Tok != token.ASSIGN || len(assignStmt.Lhs) < 2 || len(assignStmt.Lhs) != len(assignStmt.Rhs) ||
		!format.useNewLine || !format.includeSemiColon {
		return false
	}

	for _, rhs := range assignStmt.Rhs {
		if !v.storedValueIsPlain(rhs) {
			return false
		}
	}

	observable, panicsLate := false, false

	for i, lhs := range assignStmt.Lhs {
		if observable && v.storeCanPanic(lhs, assignStmt.Lhs[:i]) {
			panicsLate = true
		}

		if ident, isIdent := ast.Unparen(lhs).(*ast.Ident); !isIdent {
			observable = true
		} else if ident.Name != "_" && v.varIsShared(v.info.ObjectOf(ident)) {
			observable = true
		}
	}

	if !panicsLate {
		return false
	}

	for i, lhs := range assignStmt.Lhs[:len(assignStmt.Lhs)-1] {
		for j := i + 1; j < len(assignStmt.Lhs); j++ {
			if v.storeChangesRead(lhs, assignStmt.Rhs[j]) {
				return false
			}

			if _, isIdent := ast.Unparen(assignStmt.Lhs[j]).(*ast.Ident); !isIdent && v.storeChangesRead(lhs, assignStmt.Lhs[j]) {
				return false
			}
		}
	}

	return true
}

// storedValueIsPlain reports whether evaluating expr only reads variables and constants, and cannot panic.
func (v *Visitor) storedValueIsPlain(expr ast.Expr) bool {
	if tv := v.info.Types[expr]; tv.Value != nil || tv.IsNil() {
		return true
	}

	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return true
	case *ast.UnaryExpr:
		return e.Op != token.ARROW && e.Op != token.AND && v.storedValueIsPlain(e.X)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.QUO, token.REM, token.SHL, token.SHR, token.EQL, token.NEQ:
			// A division, a shift by a negative count and a comparison of interfaces can each panic.
			return false
		}

		return v.storedValueIsPlain(e.X) && v.storedValueIsPlain(e.Y)
	}

	return false
}

// storeCanPanic reports whether storing to lhs can panic once the targets before it are stored: it indexes a slice or a
// map (elementStoreIsProven aside), indexes an array by a variable, or goes through a pointer that no earlier target
// went through.
func (v *Visitor) storeCanPanic(lhs ast.Expr, before []ast.Expr) bool {
	throughPointer := func(pointer ast.Expr) bool {
		spelled := types.ExprString(ast.Unparen(pointer))

		for _, earlier := range before {
			found := false

			ast.Inspect(earlier, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.SelectorExpr:
					found = found || types.ExprString(ast.Unparen(n.X)) == spelled
				case *ast.StarExpr:
					found = found || types.ExprString(ast.Unparen(n.X)) == spelled
				case *ast.IndexExpr:
					found = found || types.ExprString(ast.Unparen(n.X)) == spelled
				}

				return !found
			})

			if found {
				return false
			}
		}

		return true
	}

	switch e := ast.Unparen(lhs).(type) {
	case *ast.StarExpr:
		return throughPointer(e.X)
	case *ast.SelectorExpr:
		if v.info.Selections[e] == nil {
			return false
		}

		return isPointer(v.info.TypeOf(e.X)) && throughPointer(e.X) || v.storeCanPanic(e.X, before)
	case *ast.IndexExpr:
		if v.info.Types[e.Index].Value != nil {
			switch container := underlyingOf(v.info.TypeOf(e.X)).(type) {
			case *types.Array:
				return v.storeCanPanic(e.X, before)
			case *types.Pointer:
				// The compiler checks a constant index of an array, so only the pointer to one can fail.
				if _, isArray := underlyingOf(container.Elem()).(*types.Array); isArray {
					return throughPointer(e.X)
				}
			}
		}

		return !v.elementStoreIsProven(e, before)
	}

	return false
}

// elementStoreIsProven reports whether an earlier target shows that the store to element cannot panic: it stored to the
// same map, whose keys are of a basic type and so always hash, or to the same slice at a constant index no lower.
func (v *Visitor) elementStoreIsProven(element *ast.IndexExpr, before []ast.Expr) bool {
	for _, earlier := range before {
		stored, isIndex := ast.Unparen(earlier).(*ast.IndexExpr)

		if !isIndex || types.ExprString(stored.X) != types.ExprString(element.X) {
			continue
		}

		switch container := underlyingOf(v.info.TypeOf(element.X)).(type) {
		case *types.Map:
			if _, isBasic := container.Key().Underlying().(*types.Basic); isBasic {
				return true
			}
		case *types.Slice:
			high, low := v.info.Types[stored.Index].Value, v.info.Types[element.Index].Value

			if high != nil && low != nil && constant.Compare(constant.ToInt(high), token.GEQ, constant.ToInt(low)) {
				return true
			}
		}
	}

	return false
}

// storeChangesRead reports whether storing to target can change what evaluating read yields. A variable is changed by a
// store to itself, and by a store through a pointer or into a container when its address is taken (varAddressTaken). A field or an
// element that read passes through is changed by any store that is not to a plain variable, unless the store writes a
// basic value and what is read is a slice, map or pointer.
func (v *Visitor) storeChangesRead(target, read ast.Expr) bool {
	var written types.Object

	if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent {
		if ident.Name == "_" {
			return false
		}

		written = v.info.ObjectOf(ident)
	}

	_, writesBasic := underlyingOf(v.info.TypeOf(target)).(*types.Basic)

	changesType := func(t types.Type) bool {
		switch underlyingOf(t).(type) {
		case *types.Slice, *types.Map, *types.Pointer:
			return !writesBasic
		}

		return true
	}

	changed := false

	ast.Inspect(read, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.Ident:
			obj, isVar := v.info.Uses[n].(*types.Var)

			if !isVar || obj.IsField() {
				return false
			}

			if written != nil {
				changed = changed || obj == written
			} else {
				changed = changed || changesType(obj.Type()) && v.varAddressTaken(obj)
			}
		case *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
			// The outermost node is the location a store writes, never a value it reads.
			if node != ast.Unparen(read) && written == nil {
				changed = changed || changesType(v.info.TypeOf(node.(ast.Expr)))
			}
		}

		return !changed
	})

	return changed
}
