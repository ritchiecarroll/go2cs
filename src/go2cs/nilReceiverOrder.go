// nilReceiverOrder.go - Gbtc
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

// receiverPathCanPanic reports whether finding the receiver of the method call through selector can panic: the call takes
// the address of a field through a pointer that may be nil, or of an element at an index that may be out of range. gc runs
// the calls among the arguments first and panics after them, so w.part.m(f()) runs f also where w is nil. C# finds the
// receiver first. A call that goes to the promoted method's generated forwarder walks the path there, after the arguments.
func (v *Visitor) receiverPathCanPanic(selector *ast.SelectorExpr) bool {
	selection, ok := v.info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal {
		return false
	}

	method, ok := selection.Obj().(*types.Func)

	if !ok || method.Signature().Recv() == nil {
		return false
	}

	// A value method promoted through a pointer copies the embedded value, and C# reads the pointer's value for it first. A
	// value method of the pointer's own type is called on its box, which is read after the arguments.
	if !isPointer(method.Signature().Recv().Type()) {
		return !types.IsInterface(method.Signature().Recv().Type()) && len(selection.Index()) > 1 &&
			isPointer(v.getExprType(selector.X)) && v.pointerCanBeNil(selector.X)
	}

	if path, crossesPointer := promotedPath(selection); crossesPointer && len(path) > 0 {
		if firstForeignUnexportedHop(v.pkg, path) >= 0 {
			return false
		}

		if last := path[len(path)-1]; isPointer(last.Type()) {
			embedded := promotionNamed(last.Type())
			return len(path) == 1 && embedded.Obj().Pkg() != v.pkg
		}

		return promotedPointerEmbedCount(path) > 0 || v.pointerCanBeNil(selector.X)
	}

	return !isPointer(v.getExprType(selector.X)) && v.addressCanPanic(selector.X)
}

// methodValueBindsLate reports whether gc finds the receiver of the method value selector after the statement's calls, and
// panics there where a pointer on the way is nil, though a call in selector.X runs at its place.
func (v *Visitor) methodValueBindsLate(selector *ast.SelectorExpr) bool {
	if v.receiverPathCanPanic(selector) {
		return true
	}

	selection := v.info.Selections[selector]

	if selection == nil || selection.Kind() != types.MethodVal || !operandHoldsCall(v, selector.X) {
		return false
	}

	return methodValueCopiesPointee(selection, v.info.TypeOf(selector.X)) ||
		!isPointer(v.getExprType(selector.X)) && v.addressCanPanic(selector.X)
}

// addressCanPanic reports whether finding the place expr names can panic.
func (v *Visitor) addressCanPanic(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.addressCanPanic(e.X)
	case *ast.StarExpr:
		return v.pointerCanBeNil(e.X)
	case *ast.SelectorExpr:
		selection, ok := v.info.Selections[e]

		if !ok || selection.Kind() != types.FieldVal {
			return false
		}

		if path, _ := promotedPath(selection); promotedPointerEmbedCount(path) > 0 {
			return true
		}

		if isPointer(v.getExprType(e.X)) {
			return v.pointerCanBeNil(e.X)
		}

		return v.addressCanPanic(e.X)
	case *ast.IndexExpr:
		if _, isArray := types.Unalias(v.getExprType(e.X)).Underlying().(*types.Array); !isArray {
			return true
		}

		return v.indexCanPanic(e) || v.addressCanPanic(e.X)
	}

	return false
}

// pointerCanBeNil reports whether the pointer expr may be nil where it stands. It is not nil when expr is a variable of the
// function that nothing assigns after its declaration, and on every way here the variable was declared as &T{...} or
// new(T), or a statement or operand that has run went through it: that one would have panicked.
func (v *Visitor) pointerCanBeNil(expr ast.Expr) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)

	if !ok {
		return true
	}

	variable, ok := v.info.ObjectOf(ident).(*types.Var)

	if !ok || v.refRootIsReassigned(variable) || v.varAddressTaken(variable) {
		return true
	}

	ran := func(nodes ...ast.Node) bool {
		for _, node := range nodes {
			if v.goesThrough(node, variable) {
				return true
			}
		}

		return false
	}

	var path []ast.Node
	found, notNil := false, false

	ast.Inspect(v.currentFuncDecl.Body, func(node ast.Node) bool {
		if branch, isBranch := node.(*ast.BranchStmt); isBranch && branch.Tok == token.GOTO {
			found, notNil = true, false
			return false
		}

		if found {
			return false
		}

		if node == nil {
			path = path[:len(path)-1]
			return true
		}

		path = append(path, node)

		if node != ast.Node(ident) {
			return true
		}

		found = true

		for i, outer := range path[:len(path)-1] {
			inner := path[i+1]

			switch n := outer.(type) {
			case *ast.BlockStmt:
				notNil = notNil || ran(statementsBefore(n.List, inner)...)
			case *ast.CaseClause:
				notNil = notNil || ran(statementsBefore(n.Body, inner)...)
			case *ast.CommClause:
				notNil = notNil || ran(statementsBefore(n.Body, inner)...)
			case *ast.IfStmt:
				if inner != ast.Node(n.Init) {
					notNil = notNil || ran(n.Init) || inner != ast.Node(n.Cond) && ran(n.Cond)
				}
			case *ast.ForStmt:
				if inner != ast.Node(n.Init) {
					notNil = notNil || ran(n.Init) || inner != ast.Node(n.Cond) && ran(n.Cond)
				}
			case *ast.RangeStmt:
				notNil = notNil || inner == ast.Node(n.Body) && v.rangeReadsOperand(n) && ran(n.X)
			case *ast.SwitchStmt:
				if inner != ast.Node(n.Init) {
					notNil = notNil || ran(n.Init) || inner != ast.Node(n.Tag) && ran(n.Tag)
				}
			case *ast.BinaryExpr:
				if n.Op == token.LAND || n.Op == token.LOR {
					notNil = notNil || inner == ast.Node(n.Y) && ran(n.X)
				}
			}
		}

		return false
	})

	return !notNil
}

// statementsBefore returns the statements of list that run before inner, one of them, does.
func statementsBefore(list []ast.Stmt, inner ast.Node) (before []ast.Node) {
	for _, stmt := range list {
		if ast.Node(stmt) == inner {
			return before
		}

		before = append(before, stmt)
	}

	return nil
}

// goesThrough reports whether the pointer variable is not nil once node has run to its end: node always reads or finds a
// place through it, or declares it as the address of a new value.
func (v *Visitor) goesThrough(node ast.Node, variable *types.Var) bool {
	if node == nil {
		return false
	}

	is := func(expr ast.Expr) bool {
		ident, isIdent := ast.Unparen(expr).(*ast.Ident)
		return isIdent && v.info.ObjectOf(ident) == variable
	}

	found := false

	ast.Inspect(node, func(node ast.Node) bool {
		if found {
			return false
		}

		// Go evaluates no operand of a constant: len(p.arr) says nothing of p.
		if expr, isExpr := node.(ast.Expr); isExpr && v.info.Types[expr].Value != nil {
			return false
		}

		switch n := node.(type) {
		case *ast.FuncLit, *ast.BlockStmt, *ast.LabeledStmt, *ast.CaseClause, *ast.CommClause:
			return false
		case *ast.ForStmt:
			found = v.goesThrough(n.Init, variable) || v.goesThrough(n.Cond, variable)
			return false
		case *ast.RangeStmt:
			found = v.rangeReadsOperand(n) && v.goesThrough(n.X, variable)
			return false
		case *ast.IfStmt:
			found = v.goesThrough(n.Init, variable) || v.goesThrough(n.Cond, variable)
			return false
		case *ast.BinaryExpr:
			if n.Op == token.LAND || n.Op == token.LOR {
				found = v.goesThrough(n.X, variable)
				return false
			}
		case *ast.StarExpr:
			found = is(n.X)
		case *ast.SelectorExpr:
			if selection, ok := v.info.Selections[n]; ok && is(n.X) {
				found = selection.Kind() == types.FieldVal || selection.Kind() == types.MethodVal && v.receiverIsRead(selection)
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				found = found || len(n.Lhs) == len(n.Rhs) && n.Tok == token.DEFINE && is(target) && v.isNewValue(n.Rhs[i])
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				found = found || len(n.Names) == len(n.Values) && is(name) && v.isNewValue(n.Values[i])
			}
		}

		return !found
	})

	return found
}

// rangeReadsOperand reports whether Go evaluates the operand of statement: of an array it may take the length alone.
func (v *Visitor) rangeReadsOperand(statement *ast.RangeStmt) bool {
	switch underlying := types.Unalias(v.getExprType(statement.X)).Underlying().(type) {
	case *types.Array:
		return false
	case *types.Pointer:
		_, isArray := underlying.Elem().Underlying().(*types.Array)
		return !isArray
	}

	return true
}

// receiverIsRead reports whether a call through selection, on a pointer, copies the value the pointer points to.
func (v *Visitor) receiverIsRead(selection *types.Selection) bool {
	method, ok := selection.Obj().(*types.Func)
	return ok && len(selection.Index()) == 1 && method.Signature().Recv() != nil && isPointer(selection.Recv()) &&
		!isPointer(method.Signature().Recv().Type())
}

// isNewValue reports whether expr is &T{...} or new(T).
func (v *Visitor) isNewValue(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		return isAddressOfLiteral(e)
	case *ast.CallExpr:
		return builtinIsNamed(e.Fun, "new")
	}

	return false
}
