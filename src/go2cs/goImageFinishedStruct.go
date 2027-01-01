// goImageFinishedStruct.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// THE BYTES OF A STRUCT THE PROGRAM IS FINISHED WITH
//
// x/net hands a struct to the kernel as its bytes:
//
//	prog := unix.SockFprog{Len: uint16(len(f)), Filter: (*unix.SockFilter)(unsafe.Pointer(&f[0]))}
//	b := (*[unix.SizeofSockFprog]byte)(unsafe.Pointer(&prog))[:unix.SizeofSockFprog]
//	return so.Set(c, b)
//
// A struct that holds a pointer or an array<T> has no address, so there is no memory for b to view and its first read
// panicked by name. But nothing looks at prog after b is made, so b need not be prog's memory: a slice with the same bytes
// in memory of its own cannot be told from it. So the view emits as
//
//	var b = @unsafe.GoImageBytes(Ꮡprog, 0, unix.SizeofSockFprog);
//
// A nil pointer in the struct is written as 0 and any other as the address it points to, which the slice keeps true
// (golib's GoImage<S>.Bytes); a pointer to a value with no address is refused by name there.
//
// It is taken only where the function itself shows that the variable is finished with (structIsFinishedAt). Every other
// view keeps the route it had, whose first read refuses by name: a copy would miss a later write to the variable, or lose
// one made through the view.

// goImageFinishedView emits a slice of `(*[N]byte)(unsafe.Pointer(&x))`, or of its dereference, as the bytes of x where x
// is a struct with no address that the function does not look at again. False for any other slice.
func (v *Visitor) goImageFinishedView(sliceExpr *ast.SliceExpr) (string, bool) {
	view := *sliceExpr

	if star, ok := ast.Unparen(sliceExpr.X).(*ast.StarExpr); ok {
		view.X = star.X
	}

	p, ok := v.goImageViewOperand(&view)

	if !ok || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return "", false
	}

	address, ok := ast.Unparen(p).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return "", false
	}

	ident, ok := ast.Unparen(address.X).(*ast.Ident)

	if !ok {
		return "", false
	}

	variable, ok := v.info.Uses[ident].(*types.Var)

	if !ok || !goImageHasBytes(variable.Type()) || !csHasNoAddress(variable.Type()) || !structIsFinishedAt(v.info, v.currentFuncDecl, sliceExpr, ident, variable) {
		return "", false
	}

	bounds := ""

	for _, bound := range []ast.Expr{sliceExpr.Low, sliceExpr.High, sliceExpr.Max} {
		switch {
		case bound == nil && sliceExpr.High == nil:
			continue
		case bound == nil && bounds != "":
			continue
		case bound == nil:
			bounds = ", 0"
			continue
		}

		if !v.goImageBoundIsInt(bound) {
			return "", false
		}

		bounds += ", " + v.sliceBoundOperand(bound)
	}

	return fmt.Sprintf("@unsafe.GoImageBytes(%s%s)", v.convExpr(p, nil), bounds), true
}

// goImageBoundIsInt reports whether a bound is a constant or an int, the two that reach the door as they are.
func (v *Visitor) goImageBoundIsInt(bound ast.Expr) bool {
	tv, ok := v.info.Types[bound]

	if !ok {
		return false
	}

	basic, ok := types.Unalias(tv.Type).(*types.Basic)

	return tv.Value != nil || ok && basic.Kind() == types.Int
}

// csHasNoAddress reports whether t's C# struct holds a reference, so that no memory has Go's layout of it.
func csHasNoAddress(t types.Type) bool {
	if packageInlineAdmission.admits(t) {
		return csManagedFieldInline(t, 0)
	}

	return csManagedField(t, 0)
}

// goImageHasBytes reports whether golib can write out the bytes of a struct type: numbers, unnamed arrays of numbers, pointers,
// unsafe.Pointers and structs of them, with no embedded field (golib's ImagePlan). It panics for any other, where the view
// it replaces may never have been read.
func goImageHasBytes(t types.Type) bool {
	fields, ok := t.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	for i := 0; i < fields.NumFields(); i++ {
		field := fields.Field(i)

		if field.Embedded() {
			return false
		}

		switch u := field.Type().Underlying().(type) {
		case *types.Basic:
			if u.Kind() == types.String {
				return false
			}
		case *types.Pointer:
			if _, unnamed := types.Unalias(field.Type()).(*types.Pointer); !unnamed {
				return false
			}
		case *types.Array:
			if _, unnamed := types.Unalias(field.Type()).(*types.Array); !unnamed {
				return false
			}

			if element, ok := types.Unalias(u.Elem()).(*types.Basic); !ok || element.Info()&(types.IsNumeric|types.IsBoolean) == 0 || element.Info()&types.IsComplex != 0 {
				return false
			}
		case *types.Struct:
			if !goImageHasBytes(field.Type()) {
				return false
			}
		default:
			return false
		}
	}

	return true
}

// structIsFinishedAt reports whether nothing can look at variable once view, which takes its address in use, has been
// evaluated, and nothing else holds a pointer to it. It reads the function's text, so it answers false wherever the text
// does not show it: a use after the view, a loop that comes round to the view with the same variable, a goto, a func literal
// that uses the variable, a named result, and any other place that takes the address of the variable or of a part of it.
func structIsFinishedAt(info *types.Info, function *ast.FuncDecl, view ast.Expr, use *ast.Ident, variable *types.Var) bool {
	if variable.IsField() || variable.Pos() < function.Pos() || variable.Pos() >= function.End() {
		return false
	}

	if results := function.Type.Results; results != nil && variable.Pos() >= results.Pos() && variable.Pos() < results.End() {
		return false
	}

	finished := true
	var path []ast.Node

	holds := func(node ast.Node, pos token.Pos) bool { return pos >= node.Pos() && pos < node.End() }

	ast.Inspect(function, func(node ast.Node) bool {
		if node == nil {
			path = path[:len(path)-1]
			return true
		}

		if !finished {
			return false
		}

		// `unsafe.Sizeof(x)` and `len(x.a)`, a constant, look at no variable.
		if constant, ok := node.(ast.Expr); ok && info.Types[constant].Value != nil {
			return false
		}

		path = append(path, node)

		switch node := node.(type) {
		case *ast.BranchStmt:
			if node.Tok == token.GOTO {
				finished = false
			}
		case *ast.FuncLit:
			// The variable, used in the literal and declared outside it, or a result of it.
			if holds(node, use.Pos()) && !holds(node.Body, variable.Pos()) {
				finished = false
			}
		case *ast.ForStmt:
			if holds(node, view.Pos()) && !holds(node.Body, variable.Pos()) {
				finished = false
			}
		case *ast.RangeStmt:
			if holds(node, view.Pos()) && !holds(node.Body, variable.Pos()) {
				finished = false
			}
		case *ast.AssignStmt:
			// `x.f, b = 1, view`: the store comes after the view, in whatever order the two are written.
			if holds(node, view.Pos()) {
				for _, target := range node.Lhs {
					if usesVariable(info, target, variable) {
						finished = false
					}
				}
			}
		case *ast.Ident:
			if node != use && info.Uses[node] == variable && !isPlainUseBefore(info, path, view) {
				finished = false
			}
		}

		return finished
	})

	return finished
}

func usesVariable(info *types.Info, node ast.Node, variable *types.Var) bool {
	found := false

	ast.Inspect(node, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && info.Uses[ident] == variable {
			found = true
		}

		return !found
	})

	return found
}

// isPlainUseBefore reports whether the identifier at the end of path, a use of the variable, is evaluated before view and
// reads or writes the variable or a part of it without taking its address: no `&`, no slice of an array in it, no method
// with a pointer receiver, and no func literal around it that the variable is declared outside of.
func isPlainUseBefore(info *types.Info, path []ast.Node, view ast.Expr) bool {
	ident := path[len(path)-1].(*ast.Ident)

	if ident.Pos() >= view.Pos() {
		return false
	}

	variable := info.Uses[ident]

	for _, node := range path {
		if literal, ok := node.(*ast.FuncLit); ok && (variable.Pos() < literal.Body.Pos() || variable.Pos() >= literal.Body.End()) {
			return false
		}
	}

	part := ast.Expr(ident)

	for i := len(path) - 2; i >= 0; i-- {
		switch parent := path[i].(type) {
		case *ast.ParenExpr:
			part = parent
			continue
		case *ast.UnaryExpr:
			return parent.Op != token.AND
		case *ast.SliceExpr:
			return parent.X != part
		case *ast.IndexExpr:
			if parent.X != part {
				return true
			}

			// An element of an array is part of the variable; of a slice, a map or a pointer, it is not.
			if _, ok := info.TypeOf(part).Underlying().(*types.Array); !ok {
				return true
			}

			part = parent
			continue
		case *ast.SelectorExpr:
			selection := info.Selections[parent]

			if selection == nil {
				return false
			}

			if selection.Kind() != types.FieldVal {
				signature, ok := selection.Obj().Type().(*types.Signature)

				if !ok || signature.Recv() == nil {
					return false
				}

				_, pointer := types.Unalias(signature.Recv().Type()).(*types.Pointer)

				return !pointer || selection.Indirect()
			}

			if selection.Indirect() {
				return true
			}

			if _, pointer := info.TypeOf(parent).Underlying().(*types.Pointer); pointer {
				return true
			}

			part = parent
			continue
		}

		return true
	}

	return true
}
