// arrayLengthFold.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns `len(x)`, `cap(x)` and `for i := range x` over an array Go does not evaluate.
//
// The length of an array is part of its type, so Go never evaluates x there unless x calls a function or receives from
// a channel (spec, "Length and capacity" and "For range"). With `var h *hdr`, `len(h.a)` is 4 and `for i := range h.a`
// runs four times. The C# `len(h.a)` reads `h.a` first and panics.
//
// The constant is written only where evaluating x could panic, and not where the function has already read through the
// same pointer: `if s.n == len(s.buf)` has panicked on `s.n` by then, and keeps its own text.
package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strings"
)

// unevaluatedArrayLength answers the constant length to write for expr, the operand of a len, a cap or an index-only
// range, and whether to write it.
func (v *Visitor) unevaluatedArrayLength(expr ast.Expr) (int64, bool) {
	exprType := v.info.TypeOf(expr)

	if exprType == nil {
		return 0, false
	}

	arrayType, isArray := exprType.Underlying().(*types.Array)

	if !isArray || v.exprHasCallOrReceive(expr) || !v.readMayPanic(expr) || v.pointerAlreadyRead(expr) {
		return 0, false
	}

	if _, isTypeParam := types.Unalias(exprType).(*types.TypeParam); isTypeParam {
		return 0, false
	}

	return arrayType.Len(), true
}

// readMayPanic reports whether evaluating expr can panic in Go: it reads through a pointer, indexes a slice, or an
// array at an index only known at run time, asserts a type, converts a slice to an array, divides by an integer or shifts
// by a signed one that is only known at run time, or compares or looks up an interface value, whose type may have no ==.
func (v *Visitor) readMayPanic(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.StarExpr:
			found = found || !v.info.Types[node].IsType()
		case *ast.SelectorExpr:
			selection := v.info.Selections[node]
			found = found || selection != nil && selection.Indirect()
		case *ast.IndexExpr:
			// A map answers every key, a nil one too, and Go checks a constant index of an array when it compiles.
			switch types.Unalias(v.getType(node.X, false)).Underlying().(type) {
			case *types.Map:
				found = found || v.isInterfaceValue(node.Index)
			case *types.Array:
				found = found || v.info.Types[node.Index].Value == nil
			default:
				found = true
			}
		case *ast.TypeAssertExpr, *ast.SliceExpr:
			found = true
		case *ast.CallExpr:
			// A slice converted to an array, or to a pointer to one, needs that many elements.
			if target := v.info.Types[node.Fun]; target.IsType() && len(node.Args) == 1 {
				if _, fromSlice := coreTypeOf(v.info.TypeOf(node.Args[0])).(*types.Slice); fromSlice {
					_, toArray := coreTypeOf(target.Type).(*types.Array)
					_, toPointer := types.Unalias(coreTypeOf(target.Type)).(*types.Pointer)
					found = found || toArray || toPointer
				}
			}
		case *ast.BinaryExpr:
			switch node.Op {
			case token.QUO, token.REM:
				found = found || v.info.Types[node.Y].Value == nil && !v.hasBasicInfo(node, types.IsFloat|types.IsComplex)
			case token.SHL, token.SHR:
				found = found || v.info.Types[node.Y].Value == nil && !v.hasBasicInfo(node.Y, types.IsUnsigned)
			case token.EQL, token.NEQ:
				found = found || v.isInterfaceValue(node.X) && v.isInterfaceValue(node.Y)
			}
		}

		return !found
	})

	return found
}

// isInterfaceValue reports whether expr's value is an interface other than the nil literal.
func (v *Visitor) isInterfaceValue(expr ast.Expr) bool {
	value := v.info.Types[expr]
	return value.Type != nil && !value.IsNil() && types.IsInterface(value.Type)
}

func (v *Visitor) hasBasicInfo(expr ast.Expr, info types.BasicInfo) bool {
	exprType := v.info.TypeOf(expr)

	if exprType == nil {
		return false
	}

	basic, isBasic := exprType.Underlying().(*types.Basic)
	return isBasic && basic.Info()&info != 0
}

// readPointer answers the variable expr reads through first, `h` in `h.in.b`, `(*h).a` and `h.m[1]`, or nil where expr
// is any other shape.
func (v *Visitor) readPointer(expr ast.Expr) types.Object {
	pointerIdent := func(x ast.Expr) types.Object {
		if ident, ok := ast.Unparen(x).(*ast.Ident); ok {
			if _, isPointer := types.Unalias(v.getType(ident, false)).Underlying().(*types.Pointer); isPointer {
				return v.info.Uses[ident]
			}
		}

		return nil
	}

	for {
		switch node := expr.(type) {
		case *ast.ParenExpr:
			expr = node.X
		case *ast.SelectorExpr:
			selection := v.info.Selections[node]

			if selection == nil || selection.Kind() != types.FieldVal {
				return nil
			}

			// A promoted field can cross an embedded pointer of its own, which an earlier read of h says nothing about.
			if len(selection.Index()) > 1 {
				return nil
			}

			if obj := pointerIdent(node.X); obj != nil {
				return obj
			}

			if selection.Indirect() {
				return nil
			}

			expr = node.X
		case *ast.IndexExpr:
			_, overArray := types.Unalias(v.getType(node.X, false)).Underlying().(*types.Array)

			if !overArray || v.info.Types[node.Index].Value == nil {
				return nil
			}

			expr = node.X
		case *ast.StarExpr:
			return pointerIdent(node.X)
		default:
			return nil
		}
	}
}

// readsThrough reports whether evaluating node always reads through the pointer obj. A function literal's body and the
// right operand of `&&` and `||` may not run, and Go does not evaluate a constant's operand.
func (v *Visitor) readsThrough(node ast.Node, obj types.Object) bool {
	found := false

	isObj := func(x ast.Expr) bool {
		ident, ok := ast.Unparen(x).(*ast.Ident)
		return ok && v.info.Uses[ident] == obj
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			return v.info.Types[node].Value == nil
		case *ast.BinaryExpr:
			if node.Op == token.LAND || node.Op == token.LOR {
				found = v.readsThrough(node.X, obj)
				return false
			}
		case *ast.UnaryExpr:
			// `&h.a` computes an address, which C# may do without reading.
			return node.Op != token.AND
		case *ast.SelectorExpr:
			selection := v.info.Selections[node]
			found = selection != nil && selection.Kind() == types.FieldVal && isObj(node.X)
		case *ast.StarExpr:
			found = isObj(node.X)
		}

		return !found
	})

	return found
}

// pointerAlreadyRead reports whether the function has read through expr's pointer on every path to expr, so that a nil
// one has already panicked. A function literal counts the reads ahead of it: it does not exist until they have run. Any
// doubt answers false.
func (v *Visitor) pointerAlreadyRead(expr ast.Expr) bool {
	obj := v.readPointer(expr)

	if obj == nil || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil || v.pointerMayChange(obj) {
		return false
	}

	parents := v.currentFuncParents()

	for child, parent := ast.Node(expr), parents[expr]; parent != nil; child, parent = parent, parents[parent] {
		var before []ast.Stmt

		switch node := parent.(type) {
		case *ast.BinaryExpr:
			if child == ast.Node(node.Y) && v.readsThrough(node.X, obj) {
				return true
			}
		case *ast.IfStmt:
			if child != ast.Node(node.Init) && child != ast.Node(node.Cond) && v.readsThrough(node.Cond, obj) {
				return true
			}
		case *ast.ForStmt:
			if child == ast.Node(node.Body) && node.Cond != nil && v.readsThrough(node.Cond, obj) {
				return true
			}
		case *ast.BlockStmt:
			before = node.List
		case *ast.CaseClause:
			before = node.Body
		}

		for _, stmt := range before {
			if ast.Node(stmt) == child {
				break
			}

			switch stmt := stmt.(type) {
			case *ast.ExprStmt, *ast.AssignStmt, *ast.IncDecStmt, *ast.DeclStmt:
				if v.readsThrough(stmt, obj) {
					return true
				}
			case *ast.IfStmt:
				if v.readsThrough(stmt.Cond, obj) {
					return true
				}
			case *ast.ForStmt:
				if stmt.Cond != nil && v.readsThrough(stmt.Cond, obj) {
					return true
				}
			}
		}
	}

	return false
}

// pointerMayChange reports whether the current function assigns obj after declaring it, takes its address or has a
// goto, which can pass over a statement written earlier.
func (v *Visitor) pointerMayChange(obj types.Object) bool {
	changes := false

	isObj := func(x ast.Expr) bool {
		ident, ok := ast.Unparen(x).(*ast.Ident)
		return ok && v.info.Uses[ident] == obj
	}

	ast.Inspect(v.currentFuncDecl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				changes = changes || isObj(lhs)
			}
		case *ast.RangeStmt:
			changes = changes || node.Key != nil && isObj(node.Key) || node.Value != nil && isObj(node.Value)
		case *ast.UnaryExpr:
			changes = changes || node.Op == token.AND && isObj(node.X)
		case *ast.BranchStmt:
			changes = changes || node.Tok == token.GOTO
		}

		return !changes
	})

	// A package variable can change in any call.
	return changes || obj.Parent() == v.pkg.Scope()
}

// currentFuncParents answers the parent of each node in the function being converted.
func (v *Visitor) currentFuncParents() map[ast.Node]ast.Node {
	if v.currentFuncDecl == nil {
		return nil
	}

	if v.funcParentsOf != v.currentFuncDecl {
		v.funcParentsOf, v.funcParents = v.currentFuncDecl, buildParentMap(v.currentFuncDecl)
	}

	return v.funcParents
}

// foldedLength renders length for the call to len or cap it replaces, behind the Go text of the call:
// `/* len(h.a) */ (nint)4`. Go's result is an int, and a bare C# literal is an `int`, Go's int32: `9.Lsh(40)` is 0, and
// boxed in an `any` it is an int32. So the literal takes an nint cast, unless its place makes it one.
func (v *Visitor) foldedLength(callExpr *ast.CallExpr, length int64) string {
	goText := v.goTextComment(callExpr)

	if length > math.MaxInt32 {
		return "(" + goText + csNintLiteral(length) + ")"
	}

	if v.literalIsNint(callExpr) {
		return fmt.Sprintf("%s%d", goText, length)
	}

	switch v.currentFuncParents()[callExpr].(type) {
	case *ast.CallExpr, *ast.CompositeLit, *ast.KeyValueExpr, *ast.ReturnStmt, *ast.AssignStmt, *ast.SendStmt:
		return fmt.Sprintf("%s(nint)%d", goText, length)
	}

	return fmt.Sprintf("(%s(nint)%d)", goText, length)
}

// goTextComment is the Go text of expr as a C# comment, with a space after it.
func (v *Visitor) goTextComment(expr ast.Expr) string {
	return "/* " + v.commentText(expr) + " */ "
}

// commentText is the Go text of expr on one line, with nothing in it that closes a C# block comment.
func (v *Visitor) commentText(expr ast.Expr) string {
	text := strings.TrimSpace(v.getPrintedNode(expr))

	if strings.Contains(text, "\n") {
		text = strings.Join(strings.Fields(text), " ")
	}

	return strings.ReplaceAll(text, "*/", "* /")
}

// arrayLengthNote is what the comment beside an array's constant length says: converted, the C# text of the length
// expression, or its Go text where the C# holds a comment of its own (a folded `len` or `unsafe.Sizeof`), since C# does
// not nest block comments.
func (v *Visitor) arrayLengthNote(length ast.Expr, converted string) string {
	if strings.Contains(converted, "/*") {
		return v.commentText(length)
	}

	return converted
}

// literalIsNint reports whether C# reads a bare integer literal in expr's place as an nint, or converts it to one.
func (v *Visitor) literalIsNint(expr ast.Expr) bool {
	isInt := func(t types.Type) bool {
		return t != nil && types.Identical(t, types.Typ[types.Int])
	}

	parents := v.currentFuncParents()

	for child, parent := ast.Node(expr), parents[expr]; parent != nil; child, parent = parent, parents[parent] {
		switch node := parent.(type) {
		case *ast.ParenExpr:
			continue
		case *ast.BinaryExpr:
			if node.Op == token.SHL || node.Op == token.SHR {
				return false
			}

			other := node.X

			if child == ast.Node(node.X) {
				other = node.Y
			}

			if v.info.Types[other].Value == nil {
				return isInt(v.info.TypeOf(other))
			}

			value := v.info.Types[node].Value

			if value == nil {
				return false
			}

			if value.Kind() == constant.Bool {
				return true
			}

			// `len(p) - 1` is a C# int too, so the place of the whole expression decides.
			if n, exact := constant.Int64Val(constant.ToInt(value)); !exact || n < math.MinInt32 || n > math.MaxInt32 {
				return false
			}
		case *ast.IndexExpr:
			_, overMap := types.Unalias(v.getType(node.X, false)).Underlying().(*types.Map)
			return child == ast.Node(node.Index) && !overMap
		case *ast.SliceExpr:
			return child != ast.Node(node.X)
		case *ast.ArrayType:
			return true
		case *ast.ValueSpec:
			return len(node.Names) == 1 && isInt(v.info.TypeOf(node.Names[0]))
		case *ast.AssignStmt:
			return len(node.Lhs) == 1 && isInt(v.info.TypeOf(node.Lhs[0]))
		case *ast.ReturnStmt:
			for up := parents[parent]; up != nil; up = parents[up] {
				if _, inLiteral := up.(*ast.FuncLit); inLiteral {
					return false
				}
			}

			results := v.currentFuncDecl.Type.Results
			return results != nil && len(node.Results) == 1 && results.NumFields() == 1 && isInt(v.info.TypeOf(results.List[0].Type))
		case *ast.CallExpr:
			return v.argumentIsNint(node, child, isInt)
		default:
			return false
		}
	}

	return false
}

// argumentIsNint reports whether arg fills a parameter of call that C# declares as nint, or is a conversion's operand
// that takes the target's type.
func (v *Visitor) argumentIsNint(call *ast.CallExpr, arg ast.Node, isInt func(types.Type) bool) bool {
	fun := v.info.Types[call.Fun]

	if fun.IsType() {
		_, toBasic := types.Unalias(fun.Type).Underlying().(*types.Basic)
		return toBasic && !isInt(fun.Type)
	}

	if ident, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && v.identIsUniverseBuiltin(ident) {
		return ident.Name == "make"
	}

	signature, ok := fun.Type.(*types.Signature)

	if !ok {
		return false
	}

	// The declared signature, not the instantiated one: `T` with an int argument is inferred from the literal.
	var ident *ast.Ident

	switch callee := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = callee
	case *ast.SelectorExpr:
		ident = callee.Sel
	default:
		return false
	}

	if fn, isFunc := v.info.Uses[ident].(*types.Func); isFunc {
		signature = fn.Origin().Type().(*types.Signature)
	}

	for i, callArg := range call.Args {
		if ast.Node(callArg) == arg {
			fixed := signature.Params().Len()

			if signature.Variadic() {
				fixed--
			}

			return i < fixed && isInt(signature.Params().At(i).Type())
		}
	}

	return false
}
