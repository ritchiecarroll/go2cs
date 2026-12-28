// droppedMethodValues.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// `f := s.Speak` over a nil interface panics in Go where the value is taken. In C# the null check is part of creating the
// delegate, and an optimized build drops a delegate that nobody reads from its variable, with the check (issue 206). Where that
// can happen the receiver is checked by itself, `var f = builtin.nonnil(s).Speak;`. Where a statement after it calls the
// variable, passes it on, stores or returns it, and none in between has always written it anew, the delegate is always created
// and keeps the plain form. A use that this does not see gets the check, which costs a comparison.

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/packages"
)

// packageDroppedMethodValues holds the interface method values of the package being converted that go to a local variable whose
// value may never be read; set by resetPackageState.
var packageDroppedMethodValues map[*ast.SelectorExpr]bool

func droppedMethodValues(pkg *packages.Package) map[*ast.SelectorExpr]bool {
	if pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	dropped := map[*ast.SelectorExpr]bool{}

	for _, file := range pkg.Syntax {
		var stack []ast.Node

		ast.Inspect(file, func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			stack = append(stack, node)

			if selector, isSelector := node.(*ast.SelectorExpr); isSelector && selectsInterfaceMethod(info.Selections[selector]) {
				if variable, isStored := storedIn(info, stack); isStored && variable != nil && !storeIsRead(info, stack, variable) {
					dropped[selector] = true
				}
			}

			return true
		})
	}

	return dropped
}

// storeIsRead reports whether what the statement at the end of stack stores in variable is surely needed: of the nodes that
// follow it, out to the end of the function, one has a kept read and no write comes first on every path.
func storeIsRead(info *types.Info, stack []ast.Node, variable *types.Var) bool {
	for i := len(stack) - 1; i > 0; i-- {
		var after []ast.Node

		following := func(list []ast.Stmt) {
			for k, stmt := range list {
				if ast.Node(stmt) == stack[i] {
					for _, next := range list[k+1:] {
						after = append(after, next)
					}
				}
			}
		}

		switch outer := stack[i-1].(type) {
		case *ast.BlockStmt:
			// The clauses of a switch or select do not follow one another.
			switch stack[i].(type) {
			case *ast.CaseClause, *ast.CommClause:
			default:
				following(outer.List)
			}
		case *ast.CaseClause:
			following(outer.Body)

			if last, isBranch := outer.Body[len(outer.Body)-1].(*ast.BranchStmt); isBranch && last.Tok == token.FALLTHROUGH {
				return false
			}
		case *ast.CommClause:
			following(outer.Body)
		case *ast.IfStmt:
			if outer.Init != nil && ast.Node(outer.Init) == stack[i] {
				after = []ast.Node{outer.Cond, outer.Body, outer.Else}
			}
		case *ast.SwitchStmt:
			if outer.Init != nil && ast.Node(outer.Init) == stack[i] {
				after = []ast.Node{outer.Tag, outer.Body}
			}
		case *ast.TypeSwitchStmt:
			if outer.Init != nil && ast.Node(outer.Init) == stack[i] {
				after = []ast.Node{outer.Assign, outer.Body}
			}
		case *ast.ForStmt:
			if outer.Init != nil && ast.Node(outer.Init) == stack[i] {
				after = []ast.Node{outer.Cond, outer.Body}
			}
		case *ast.FuncLit:
			return isResultOf(info, outer.Type, variable)
		case *ast.FuncDecl:
			return isResultOf(info, outer.Type, variable)
		}

		for _, node := range after {
			reads, writes := usesOf(info, node, variable)

			if reads {
				return !writes
			}

			if writes && !canPassUnwritten(info, node, variable) {
				return false
			}
		}
	}

	return false
}

func isResultOf(info *types.Info, funcType *ast.FuncType, variable *types.Var) bool {
	for _, name := range fieldListIdents(funcType.Results) {
		if name != nil && info.Defs[name] == types.Object(variable) {
			return true
		}
	}

	return false
}

// usesOf reports whether node has a kept read of variable, and whether it writes it.
func usesOf(info *types.Info, node ast.Node, variable *types.Var) (reads, writes bool) {
	if isNilNode(node) {
		return false, false
	}

	var stack []ast.Node

	ast.Inspect(node, func(inner ast.Node) bool {
		if inner == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, inner)

		if ident, isIdent := inner.(*ast.Ident); isIdent && info.ObjectOf(ident) == types.Object(variable) {
			if isWritten(stack) {
				writes = true
			} else if isKeptRead(info, stack) {
				reads = true
			}
		}

		return true
	})

	return reads, writes
}

func isNilNode(node ast.Node) bool {
	return node == nil || reflect.ValueOf(node).IsNil()
}

// canPassUnwritten reports whether control can pass node, which writes variable somewhere, without that write.
func canPassUnwritten(info *types.Info, node ast.Node, variable *types.Var) bool {
	if isNilNode(node) {
		return true
	}

	if _, writes := usesOf(info, node, variable); !writes {
		return true
	}

	all := func(list []ast.Stmt) bool {
		return !slices.ContainsFunc(list, func(stmt ast.Stmt) bool { return !canPassUnwritten(info, stmt, variable) })
	}

	switch n := node.(type) {
	case *ast.BlockStmt:
		return all(n.List)
	case *ast.LabeledStmt:
		return canPassUnwritten(info, n.Stmt, variable)
	case *ast.IfStmt:
		return canPassUnwritten(info, n.Init, variable) && (canPassUnwritten(info, n.Body, variable) || canPassUnwritten(info, n.Else, variable))
	case *ast.SwitchStmt:
		if !canPassUnwritten(info, n.Init, variable) {
			return false
		}

		hasDefault := false

		for _, stmt := range n.Body.List {
			clause := stmt.(*ast.CaseClause)
			hasDefault = hasDefault || clause.List == nil

			if all(clause.Body) {
				return true
			}
		}

		return !hasDefault
	case *ast.ForStmt:
		return canPassUnwritten(info, n.Init, variable) && n.Cond != nil
	case *ast.RangeStmt:
		return true
	}

	return false
}

// selectsInterfaceMethod reports whether sel takes a method off an interface value, or off a type parameter's, which can be one.
func selectsInterfaceMethod(sel *types.Selection) bool {
	if sel == nil || sel.Kind() != types.MethodVal {
		return false
	}

	signature, isSignature := sel.Obj().Type().(*types.Signature)

	return isSignature && signature.Recv() != nil && types.IsInterface(signature.Recv().Type())
}

// enclosing answers the first node around the last of stack that is no parenthesis and no conversion, and the expression in it
// that holds the last of stack.
func enclosing(info *types.Info, stack []ast.Node) (outer ast.Node, inner ast.Node, depth int) {
	inner = stack[len(stack)-1]

	for i := len(stack) - 2; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.ParenExpr:
			inner = n
			continue
		case *ast.CallExpr:
			if tv, ok := info.Types[n.Fun]; ok && tv.IsType() && ast.Node(n.Fun) != inner {
				inner = n
				continue
			}
		}

		return stack[i], inner, i
	}

	return nil, inner, 0
}

// storedIn answers the local variable that the last expression of stack is assigned to as it is, nil for the blank identifier.
// isStored is false where it goes anywhere else.
func storedIn(info *types.Info, stack []ast.Node) (target *types.Var, isStored bool) {
	outer, inner, _ := enclosing(info, stack)

	var name *ast.Ident

	switch n := outer.(type) {
	case *ast.AssignStmt:
		for i, rhs := range n.Rhs {
			if ast.Node(rhs) == inner && len(n.Lhs) == len(n.Rhs) {
				name, _ = ast.Unparen(n.Lhs[i]).(*ast.Ident)
			}
		}
	case *ast.ValueSpec:
		for i, value := range n.Values {
			if ast.Node(value) == inner && len(n.Names) == len(n.Values) {
				name = n.Names[i]
			}
		}
	}

	if name == nil {
		return nil, false
	}

	if name.Name == "_" {
		return nil, true
	}

	variable, isVar := info.ObjectOf(name).(*types.Var)

	if !isVar || variable.Pkg() == nil || variable.Parent() == variable.Pkg().Scope() {
		return nil, false
	}

	return variable, true
}

// isWritten reports whether the identifier at the end of stack is assigned a value there.
func isWritten(stack []ast.Node) bool {
	ident := stack[len(stack)-1]

	for i := len(stack) - 2; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.ParenExpr:
			ident = n
			continue
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if ast.Node(lhs) == ident {
					return true
				}
			}
		case *ast.RangeStmt:
			return ast.Node(n.Key) == ident || ast.Node(n.Value) == ident
		case *ast.ValueSpec:
			for _, name := range n.Names {
				if ast.Node(name) == ident {
					return len(n.Values) > 0
				}
			}
		}

		return false
	}

	return false
}

// isKeptRead reports whether the use at the end of stack needs the variable's value: a call, an argument, a result, an element,
// a store past a local variable. A use in a branch that a constant rules out does not count.
func isKeptRead(info *types.Info, stack []ast.Node) bool {
	outer, _, depth := enclosing(info, stack)

	switch n := outer.(type) {
	case *ast.CallExpr, *ast.ReturnStmt, *ast.SendStmt, *ast.CompositeLit, *ast.KeyValueExpr:
	case *ast.UnaryExpr:
		if n.Op != token.AND {
			return false
		}
	case *ast.AssignStmt:
		if _, isStored := storedIn(info, stack); isStored {
			return false
		}
	default:
		return false
	}

	for i := depth; i > 0; i-- {
		if branch, isIf := stack[i-1].(*ast.IfStmt); isIf {
			if value := info.Types[branch.Cond].Value; value != nil && value.Kind() == constant.Bool {
				if taken := constant.BoolVal(value); stack[i] == ast.Node(branch.Body) && !taken || stack[i] == branch.Else && taken {
					return false
				}
			}
		}
	}

	return true
}
