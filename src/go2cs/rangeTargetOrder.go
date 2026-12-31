// rangeTargetOrder.go - Gbtc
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

// A range clause and a select's receive can store into a target that exists: `for a[i][next()] = range x`,
// `case a[i][next()] = <-ch:`. Each time, Go evaluates the target as an assignment does: next runs, then i is read. The
// loop body's copy and the case's `out` slot are one C# expression, which reads i first and so stores into another
// element, with no error.
//
// A target that runs a call or a receive is therefore written as the assignment it is, on the syntax tree and before
// any analysis (rangeFuncLowering.go, whose walk and registrations this file uses):
//
//	for a[i][next()], n = range x { … }     for keyᴛ1, valueᴛ1 := range x { a[i][next()], n = keyᴛ1, valueᴛ1; … }
//	case a[i][next()], ok = <-ch: …         case valueᴛ1, okᴛ1 := <-ch: a[i][next()], ok = valueᴛ1, okᴛ1; …
//
// Go's compiler stores two targets with one assignment, except in a range over a function, where each has its own. A
// target with no call keeps the direct form: nothing can change what it reads while it is evaluated.

// orderRangeTargets rewrites a range clause whose targets hold a call.
func (r *rangeFuncRewriter) orderRangeTargets(rangeStmt *ast.RangeStmt) {
	if rangeStmt.Tok != token.ASSIGN || !r.targetRunsCall(rangeStmt.Key) && !r.targetRunsCall(rangeStmt.Value) {
		return
	}

	key, keyTarget, keyValue := r.storedTemp(rangeStmt.Key, "key", rangeStmt, func(info *types.Info) types.Type {
		keyType, _ := rangeElementTypes(info.TypeOf(rangeStmt.X))
		return keyType
	})

	value, valueTarget, valueValue := r.storedTemp(rangeStmt.Value, "value", rangeStmt, func(info *types.Info) types.Type {
		_, valueType := rangeElementTypes(info.TypeOf(rangeStmt.X))
		return valueType
	})

	together := rangeFuncYieldSignature(r.info.TypeOf(rangeStmt.X)) == nil && !rangeFuncTypeParamOverFunc(r.info.TypeOf(rangeStmt.X))
	pos := rangeStmt.TokPos

	rangeStmt.Key, rangeStmt.Value, rangeStmt.Tok = key, value, token.DEFINE
	rangeStmt.Body.List = append(targetStores(pos, together, keyTarget, keyValue, valueTarget, valueValue), rangeStmt.Body.List...)
}

// orderReceiveTargets rewrites a select's receive whose targets hold a call.
func (r *rangeFuncRewriter) orderReceiveTargets(clause *ast.CommClause) {
	assign, isAssign := clause.Comm.(*ast.AssignStmt)

	if !isAssign || assign.Tok != token.ASSIGN || len(assign.Rhs) != 1 {
		return
	}

	receive, isReceive := ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr)

	if !isReceive || receive.Op != token.ARROW {
		return
	}

	targets := [2]ast.Expr{assign.Lhs[0]}

	if len(assign.Lhs) == 2 {
		targets[1] = assign.Lhs[1]
	}

	if !r.targetRunsCall(targets[0]) && !r.targetRunsCall(targets[1]) {
		return
	}

	value, valueTarget, valueValue := r.storedTemp(targets[0], "value", clause, func(info *types.Info) types.Type {
		return selectReceivedType(info.TypeOf(receive.X))
	})

	ok, okTarget, okValue := r.storedTemp(targets[1], "ok", clause, rangeFuncBoolType)
	received := []ast.Expr{value}

	if ok != nil {
		received = append(received, ok)
	}

	clause.Comm = &ast.AssignStmt{Lhs: received, TokPos: assign.TokPos, Tok: token.DEFINE, Rhs: assign.Rhs}
	clause.Body = append(targetStores(assign.TokPos, true, valueTarget, valueValue, okTarget, okValue), clause.Body...)
}

// storedTemp answers the variable a clause defines in place of target, and the assignment from it: the target itself and
// a use of the variable. A blank target stays blank and is not assigned; a target the clause does not have is nil.
func (r *rangeFuncRewriter) storedTemp(target ast.Expr, prefix string, scope ast.Node, typeOf rangeFuncTypeOf) (defined, assigned, stored ast.Expr) {
	if target == nil {
		return nil, nil, nil
	}

	if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent && ident.Name == "_" {
		return target, nil, nil
	}

	temp := r.define(r.tempName(prefix), target.Pos(), typeOf, scope, true, false)

	return temp, target, r.use(temp, target.Pos())
}

// targetStores is the assignment of two clause variables to their targets, one statement when together, else two.
func targetStores(pos token.Pos, together bool, first, firstValue, second, secondValue ast.Expr) []ast.Stmt {
	store := func(targets, values []ast.Expr) ast.Stmt {
		return &ast.AssignStmt{Lhs: targets, TokPos: pos, Tok: token.ASSIGN, Rhs: values}
	}

	switch {
	case first == nil:
		return []ast.Stmt{store([]ast.Expr{second}, []ast.Expr{secondValue})}
	case second == nil:
		return []ast.Stmt{store([]ast.Expr{first}, []ast.Expr{firstValue})}
	case together:
		return []ast.Stmt{store([]ast.Expr{first, second}, []ast.Expr{firstValue, secondValue})}
	}

	return []ast.Stmt{store([]ast.Expr{first}, []ast.Expr{firstValue}), store([]ast.Expr{second}, []ast.Expr{secondValue})}
}

// targetRunsCall reports whether evaluating target runs a call or a receive that another part of it can observe. A
// conversion, a constant call and the builtins that only read run nothing.
func (r *rangeFuncRewriter) targetRunsCall(target ast.Expr) bool {
	if target == nil {
		return false
	}

	found := false

	ast.Inspect(target, func(child ast.Node) bool {
		switch node := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.UnaryExpr:
			found = found || node.Op == token.ARROW
		case *ast.CallExpr:
			callee := r.info.Types[node.Fun]

			switch {
			case callee.IsType():
			case r.info.Types[node].Value != nil:
				return false
			case callee.IsBuiltin():
				name, _ := ast.Unparen(node.Fun).(*ast.Ident)
				found = found || name == nil || name.Name != "len" && name.Name != "cap" && name.Name != "min" && name.Name != "max"
			default:
				found = true
			}
		}

		return !found
	})

	return found
}

// rangeElementTypes answers the types of the key and the value a range over a value of type t yields, nil for one it
// does not. go/types records the type of an untyped constant operand (`range 3`) as the type its target gives it.
func rangeElementTypes(t types.Type) (key, value types.Type) {
	if t == nil {
		return nil, nil
	}

	core := coreTypeOf(t)

	if core == nil {
		return nil, nil
	}

	if pointer, isPointer := types.Unalias(core).(*types.Pointer); isPointer {
		core = pointer.Elem().Underlying()
	}

	switch ranged := core.(type) {
	case *types.Basic:
		if ranged.Info()&types.IsString != 0 {
			return types.Typ[types.Int], types.Universe.Lookup("rune").Type()
		}

		return t, nil
	case *types.Slice:
		return types.Typ[types.Int], ranged.Elem()
	case *types.Array:
		return types.Typ[types.Int], ranged.Elem()
	case *types.Map:
		return ranged.Key(), ranged.Elem()
	case *types.Chan:
		return ranged.Elem(), nil
	case *types.Signature:
		if yield := rangeFuncYieldSignature(ranged); yield != nil {
			if yield.Params().Len() > 0 {
				key = yield.Params().At(0).Type()
			}

			if yield.Params().Len() > 1 {
				value = yield.Params().At(1).Type()
			}
		}
	}

	return key, value
}
