// operandRegister.go - Gbtc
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

// An addressable operand that gc needs the address of (a struct, a bool or a pointer boxed to an interface, a side of a
// struct comparison, a map key passed by address) is read after the statement's calls, with one exception: addrTemp in
// cmd/compile/internal/walk/order.go copies a local variable that can live in registers, at its place among the calls.
// A variable whose address is taken cannot, and one that a closure captures and something writes has its address taken
// by the closure, unless gc inlined the closure and nothing is left of it. So the order depends on the inliner:
//
//	l := L{1, 2}
//	set := func() int { l.a = 9; return 1 }
//	fmt.Println(l, set())    // {1 2} 1, and {9 2} 1 with -gcflags=-l
//
// go2cs follows gc's default build. operandIsCopiedLocal is that exception. The inliner is read from
// cmd/compile/internal/inline/inl.go at go1.26.12: a literal called where it is written, or held by one variable that is
// only ever called, is inlined when its body costs little enough and holds no defer, go or recover. Where gc also inlines
// a function that a literal is passed to (`apply(func() int {…})`), or the function whose parameter the operand is, it
// copies there too, and go2cs reads the operand after the calls.

// The inliner's limits for a closure: one call site, and more than one (inlineClosureCalledOnceCost, twice
// inlineMaxBudget).
const (
	operandInlineOnce  = 800
	operandInlineOften = 160
)

// operandIsCopiedLocal reports whether expr, a variable a call can write or a field or array element of one, is a local
// that gc keeps in registers and so copies at its place where it needs an address.
func (v *Visitor) operandIsCopiedLocal(expr ast.Expr) bool {
	ident := v.operandOuterVariable(expr)

	if ident == nil {
		return false
	}

	variable, isVariable := v.info.ObjectOf(ident).(*types.Var)

	return isVariable && v.operandOrderSharedLocals()[variable] && v.operandInlinedLocals()[variable] && v.operandFitsRegisters(variable.Type())
}

// operandOuterVariable is gc's ir.OuterValue: the variable whose storage expr is, itself or a field or an array element.
func (v *Visitor) operandOuterVariable(expr ast.Expr) *ast.Ident {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		if selection, ok := v.info.Selections[e]; ok && selection.Kind() == types.FieldVal && !selection.Indirect() {
			return v.operandOuterVariable(e.X)
		}
	case *ast.IndexExpr:
		if _, isArray := types.Unalias(v.getExprType(e.X)).Underlying().(*types.Array); isArray {
			return v.operandOuterVariable(e.X)
		}
	}

	return nil
}

// operandFitsRegisters is gc's ssa.CanSSA: up to four words, in structs of up to four fields and arrays of one element.
func (v *Visitor) operandFitsRegisters(t types.Type) bool {
	const maxParts = 4 // ssa.MaxStruct

	if operandHoldsTypeParam(t) {
		return false
	}

	sizes := v.operandSizes()
	size := sizes.Sizeof(t)

	if size == 0 {
		return true
	}

	if size > maxParts*sizes.Sizeof(types.Typ[types.Uintptr]) {
		return false
	}

	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		return u.Len() <= 1 && v.operandFitsRegisters(u.Elem())
	case *types.Struct:
		if u.NumFields() > maxParts {
			return false
		}

		for i := 0; i < u.NumFields(); i++ {
			if !v.operandFitsRegisters(u.Field(i).Type()) {
				return false
			}
		}
	}

	return true
}

// operandInlinedLocals returns the file's local variables whose address is not taken and that only inlined closures
// capture. A parameter and a result are not among them: gc reads those after the calls.
func (v *Visitor) operandInlinedLocals() map[*types.Var]bool {
	v.operandOrderSharedLocals()

	if v.operandInlined != nil && v.operandInlinedFile == v.astFile {
		return v.operandInlined
	}

	inlined := map[*types.Var]bool{}
	v.operandInlined, v.operandInlinedFile = inlined, v.astFile
	v.operandLiteralReturns = map[*ast.ReturnStmt]*ast.FuncLit{}

	if v.astFile == nil {
		return inlined
	}

	// holder is a local variable that one func literal initializes: its calls, the literals between it and them, and
	// whether it has another use.
	type holder struct {
		calls int
		inner []*ast.FuncLit
		other bool
	}

	holders := map[*types.Var]*holder{}
	heldBy := map[*ast.FuncLit]*holder{}
	calledInPlace := map[*ast.FuncLit]bool{}
	callee := map[*ast.Ident]bool{}
	frames := []ast.Node{nil}
	declared := map[*types.Var]bool{}
	signature := map[*types.Var]bool{}
	captures := map[*types.Var]map[*ast.FuncLit]bool{}

	hold := func(name ast.Expr, value ast.Expr) {
		ident, isIdent := name.(*ast.Ident)
		literal, isLiteral := ast.Unparen(value).(*ast.FuncLit)

		if !isIdent || !isLiteral {
			return
		}

		if variable, isVariable := v.info.Defs[ident].(*types.Var); isVariable {
			holders[variable] = &holder{}
			heldBy[literal] = holders[variable]
		}
	}

	parameters := func(list *ast.FieldList) {
		if list == nil {
			return
		}

		for _, field := range list.List {
			for _, name := range field.Names {
				if variable, isVariable := v.info.Defs[name].(*types.Var); isVariable {
					signature[variable] = true
				}
			}
		}
	}

	var stack []ast.Node

	ast.Inspect(v.astFile, func(node ast.Node) bool {
		if node == nil {
			switch stack[len(stack)-1].(type) {
			case *ast.FuncLit, *ast.FuncDecl:
				frames = frames[:len(frames)-1]
			}

			stack = stack[:len(stack)-1]
			return true
		}

		var parent ast.Node

		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}

		stack = append(stack, node)

		switch n := node.(type) {
		case *ast.FuncDecl:
			frames = append(frames, n)
			parameters(n.Recv)
		case *ast.FuncLit:
			frames = append(frames, n)
		case *ast.ReturnStmt:
			if literal, isLiteral := frames[len(frames)-1].(*ast.FuncLit); isLiteral {
				v.operandLiteralReturns[n] = literal
			}
		case *ast.FuncType:
			parameters(n.Params)
			parameters(n.Results)
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
				hold(n.Lhs[0], n.Rhs[0])
			}
		case *ast.ValueSpec:
			if len(n.Names) == 1 && len(n.Values) == 1 {
				hold(n.Names[0], n.Values[0])
			}
		case *ast.CallExpr:
			switch parent.(type) {
			case *ast.GoStmt, *ast.DeferStmt:
				return true
			}

			switch fun := ast.Unparen(n.Fun).(type) {
			case *ast.FuncLit:
				calledInPlace[fun] = true
			case *ast.Ident:
				callee[fun] = true
			}
		case *ast.Ident:
			if variable, isVariable := v.info.Defs[n].(*types.Var); isVariable {
				declared[variable] = true
				return true
			}

			variable, isVariable := v.info.Uses[n].(*types.Var)

			if !isVariable || variable.IsField() {
				return true
			}

			held := holders[variable]

			if held != nil {
				held.calls++
				held.other = held.other || !callee[n]
			}

			for i := len(frames) - 1; i > 0; i-- {
				literal, isLiteral := frames[i].(*ast.FuncLit)

				if !isLiteral || variable.Pos() >= literal.Pos() && variable.Pos() < literal.End() {
					break
				}

				if captures[variable] == nil {
					captures[variable] = map[*ast.FuncLit]bool{}
				}

				captures[variable][literal] = true

				if held != nil {
					held.inner = append(held.inner, literal)
				}
			}
		}

		return true
	})

	gone := map[*ast.FuncLit]bool{}

	var isGone func(literal *ast.FuncLit) bool

	isGone = func(literal *ast.FuncLit) bool {
		if known, ok := gone[literal]; ok {
			return known
		}

		limit := 0

		if calledInPlace[literal] {
			limit = operandInlineOnce
		} else if held := heldBy[literal]; held != nil && !held.other {
			switch {
			case held.calls == 1:
				limit = operandInlineOnce
			case held.calls > 1:
				limit = operandInlineOften
			}

			for _, inner := range held.inner {
				if !isGone(inner) {
					limit = 0
				}
			}
		}

		if limit > 0 {
			cost, inlinable := v.operandInlineCost(literal.Body)
			gone[literal] = inlinable && cost <= limit
		} else {
			gone[literal] = false
		}

		return gone[literal]
	}

	for variable, literals := range captures {
		if !declared[variable] || signature[variable] || v.operandAddressedLocals[variable] {
			continue
		}

		inlined[variable] = true

		for literal := range literals {
			if !isGone(literal) {
				delete(inlined, variable)
				break
			}
		}
	}

	return inlined
}

// operandInlineCost estimates what gc's inliner charges for a closure's body (hairyVisitor), or reports that it never
// inlines it. gc charges one for a node and 57 for a call it does not inline, and at most 80 for one it does.
func (v *Visitor) operandInlineCost(body *ast.BlockStmt) (cost int, inlinable bool) {
	const callCost = 60

	inlinable = true

	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case nil, *ast.BlockStmt, *ast.ParenExpr, *ast.ExprStmt, *ast.Field, *ast.FieldList:
			return true
		case *ast.GoStmt, *ast.DeferStmt:
			inlinable = false
			return false
		case *ast.FuncLit:
			cost += 16
			return false
		case *ast.RangeStmt:
			if _, overFunc := types.Unalias(v.getExprType(n.X)).Underlying().(*types.Signature); overFunc {
				inlinable = false
				return false
			}
		case *ast.CallExpr:
			if tv, ok := v.info.Types[n.Fun]; ok && tv.IsType() {
				break
			}

			if ident, isIdent := ast.Unparen(n.Fun).(*ast.Ident); isIdent {
				if builtin, isBuiltin := v.info.Uses[ident].(*types.Builtin); isBuiltin {
					if builtin.Name() == "recover" {
						inlinable = false
						return false
					}
				} else {
					cost += callCost
				}
			} else {
				cost += callCost
			}
		}

		cost++
		return inlinable
	})

	return cost, inlinable
}
