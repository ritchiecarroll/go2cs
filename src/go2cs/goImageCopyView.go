// goImageCopyView.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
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

// THE GO-IMAGE COPY VIEW (docs/phase4/DESIGN-reinterpret-seam.md, COORD ruling (A))
//
// Go's record-decoding idiom views a struct's bytes and copies through the view:
//
//	copy((*[unsafe.Sizeof(d)]byte)(unsafe.Pointer(&d))[:], data)
//
// When the struct is REFERENCE-BEARING (a fixed array inside it is a managed array<T>, or it holds a reference),
// its box has no address, the uintptr route hands out an order token, and the first dereference of the view
// panics (arm 2a). golib's GoImage<S> copies through the struct's Go-layout image instead, so a slice of such a
// view that is a DIRECT argument of copy emits as
//
//	copy(@unsafe.GoImage(Ꮡd).slice(), data)
//
// keeping copy at the site. The shape, kept to what the census found (one site, syscall's darwin
// getdirentries_test.go:67):
//   - the slice's operand is `(*[N]E)(unsafe.Pointer(P))`, with E byte and N equal to unsafe.Sizeof(*P);
//   - *P is a struct that is reference-bearing in go2cs's model;
//   - the slice expression is an argument of the builtin copy itself.
//
// THE LAST USE OF THE VARIABLE is the second form. A program that hands a struct to the kernel as bytes keeps the view:
//
//	prog := unix.SockFprog{Len: n, Filter: f}
//	b := (*[unix.SizeofSockFprog]byte)(unsafe.Pointer(&prog))[:unix.SizeofSockFprog]
//	return so.Set(c, b)
//
// Nothing names prog after the view is taken, so nothing can tell its bytes from a separate copy of them: the view
// emits as `@unsafe.GoImageBytes(Ꮡprog).slice(…)`, an ordinary slice of the struct's Go-layout image, each pointer in it
// the address of what it points to (goImageLastUse says when, and refuses whenever it cannot see that).
//
// Every other use of such a view (of a variable named again, indexed, another element type or length) keeps the route
// it had, whose dereference refuses by name.

// markGoImageCopyArgs records the arguments of a builtin copy call that take the Go-image route, before the call's
// arguments are converted.
func (v *Visitor) markGoImageCopyArgs(callExpr *ast.CallExpr) {
	ident, ok := ast.Unparen(callExpr.Fun).(*ast.Ident)

	if !ok || len(callExpr.Args) != 2 {
		return
	}

	if builtin, ok := v.info.Uses[ident].(*types.Builtin); !ok || builtin.Name() != "copy" {
		return
	}

	for _, arg := range callExpr.Args {
		sliceExpr, ok := ast.Unparen(arg).(*ast.SliceExpr)

		if !ok {
			continue
		}

		if _, ok := v.goImageViewOperand(sliceExpr); ok {
			if v.goImageCopySlices == nil {
				v.goImageCopySlices = map[*ast.SliceExpr]bool{}
			}

			v.goImageCopySlices[sliceExpr] = true
		}
	}
}

// goImageViewOperand reports P when the slice's operand is the Go-image view shape `(*[N]byte)(unsafe.Pointer(P))`.
func (v *Visitor) goImageViewOperand(sliceExpr *ast.SliceExpr) (ast.Expr, bool) {
	conversion, ok := ast.Unparen(sliceExpr.X).(*ast.CallExpr)

	if !ok || len(conversion.Args) != 1 {
		return nil, false
	}

	p, srcPtr, targetPtr := v.pointerConversionSource(conversion, conversion.Args[0])

	// Only through an unsafe.Pointer conversion: a direct (*U)(p) is a same-underlying-type conversion, never a view.
	if p == nil || p == conversion.Args[0] {
		return nil, false
	}

	targetArray, ok := types.Unalias(targetPtr.Elem()).Underlying().(*types.Array)

	if !ok {
		return nil, false
	}

	if basic, ok := targetArray.Elem().Underlying().(*types.Basic); !ok || basic.Kind() != types.Uint8 {
		return nil, false
	}

	pointee := srcPtr.Elem()

	if _, ok := pointee.Underlying().(*types.Struct); !ok || !goImageReferenceBearing(pointee, map[types.Type]bool{}) {
		return nil, false
	}

	sizes := types.SizesFor("gc", platformArch(v.options.targetPlatform))

	if sizes == nil {
		sizes = types.SizesFor("gc", "amd64")
	}

	if targetArray.Len() != sizes.Sizeof(pointee) {
		return nil, false
	}

	return p, true
}

// goImageReferenceBearing reports whether a Go type holds a managed reference in go2cs's model: a fixed array (an
// array<T> holds its T[]), a string, or any pointer, slice, map, channel, func, interface or unsafe.Pointer.
func goImageReferenceBearing(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}

	seen[t] = true

	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String || u.Kind() == types.UnsafePointer
	case *types.Array:
		return true
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if goImageReferenceBearing(u.Field(i).Type(), seen) {
				return true
			}
		}

		return false
	default:
		return true
	}
}

// goImageCopySlice emits a marked slice as a window of the Go-image view, or reports false for any other slice.
func (v *Visitor) goImageCopySlice(sliceExpr *ast.SliceExpr) (string, bool) {
	door := "GoImage"
	p, isView := v.goImageViewOperand(sliceExpr)

	if !v.goImageCopySlices[sliceExpr] {
		if !isView || !v.goImageLastUse(p) {
			return "", false
		}

		door = "GoImageBytes"
	}

	view := fmt.Sprintf("@unsafe.%s(%s)", door, v.convExpr(p, nil))
	bound := func(expr ast.Expr) string {
		text := v.convExpr(expr, nil)

		if tv, ok := v.info.Types[expr]; ok {
			if basic, ok := tv.Type.Underlying().(*types.Basic); !ok || basic.Info()&types.IsUntyped == 0 && basic.Kind() != types.Int {
				return "(nint)(" + text + ")"
			}
		}

		return text
	}

	low := "0"

	if sliceExpr.Low != nil {
		low = bound(sliceExpr.Low)
	}

	switch {
	case sliceExpr.Slice3:
		return fmt.Sprintf("%s.slice(%s, %s, %s)", view, low, bound(sliceExpr.High), bound(sliceExpr.Max)), true
	case sliceExpr.High != nil:
		return fmt.Sprintf("%s.slice(%s, %s)", view, low, bound(sliceExpr.High)), true
	case sliceExpr.Low != nil:
		return fmt.Sprintf("%s.slice(%s)", view, low), true
	default:
		return view + ".slice()", true
	}
}

// goImageLastUse reports whether p is `&x`, x a local struct variable whose address the program takes here and nowhere
// else, and which nothing reads or writes after this expression. The bytes of x are then the view's alone.
//
// It answers no whenever it cannot see that: a variable of the package or a named result; a view in a function literal
// or a loop that x was declared outside of, which can run again; any use of x in a function literal, which can run later;
// a goto; and any earlier use that could keep x's address (`&x.f`, a method call, a slice of an array field).
func (v *Visitor) goImageLastUse(p ast.Expr) bool {
	address, ok := ast.Unparen(p).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return false
	}

	ident, ok := ast.Unparen(address.X).(*ast.Ident)

	if !ok {
		return false
	}

	x, ok := v.info.Uses[ident].(*types.Var)

	// A struct that C# lays out with no reference in it has an address, and the view doors alias it.
	if !ok || x.IsField() || !v.managedStructLayout(x.Type()) {
		return false
	}

	decl := v.currentFuncDecl

	if x.Pos() < decl.Pos() || x.Pos() >= decl.End() || goImageNamesResult(decl.Type, x) {
		return false
	}

	parents := v.currentFuncParents()

	for node := parents[ident]; node != nil && node != ast.Node(decl); node = parents[node] {
		var body *ast.BlockStmt

		switch n := node.(type) {
		case *ast.FuncLit:
			// A parameter of the literal is declared before its body and lives as long as one call.
			if x.Pos() < n.Pos() || goImageNamesResult(n.Type, x) {
				return false
			}
		case *ast.ForStmt:
			body = n.Body
		case *ast.RangeStmt:
			body = n.Body
		case *ast.DeferStmt, *ast.GoStmt:
			return false
		}

		// A variable of the loop's own clause is carried from one turn to the next.
		if body != nil && (x.Pos() < body.Pos() || x.Pos() >= body.End()) {
			return false
		}
	}

	last := true

	ast.Inspect(decl.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.BranchStmt:
			last = last && n.Tok != token.GOTO
		case *ast.Ident:
			if n != ident && v.info.Uses[n] == types.Object(x) && !v.goImagePlainUse(n, x, ident.Pos()) {
				last = false
			}
		}

		return last
	})

	return last
}

// managedStructLayout reports whether t is a struct whose C# form holds a managed reference, so that a box over one has
// no address.
func (v *Visitor) managedStructLayout(t types.Type) bool {
	if packageInlineAdmission.admits(t) {
		return csManagedFieldInline(t, 0)
	}

	return csManagedField(t, 0)
}

// goImagePlainUse reports whether use, a mention of x, comes before the view and is a read or a write that keeps no
// address of x.
func (v *Visitor) goImagePlainUse(use *ast.Ident, x *types.Var, view token.Pos) bool {
	parents := v.currentFuncParents()

	// `unsafe.Sizeof(x)` is a constant: nothing reads x.
	for node := parents[use]; node != nil; node = parents[node] {
		if expr, ok := node.(ast.Expr); ok && v.info.Types[expr].Value != nil {
			return true
		}
	}

	if use.Pos() > view {
		return false
	}

	// A use inside a function literal that x is declared outside of can run at any time.
	for node := parents[use]; node != nil; node = parents[node] {
		if literal, ok := node.(*ast.FuncLit); ok && x.Pos() < literal.Pos() {
			return false
		}
	}

	// Climb from x to the whole place the program names, `x.f.g` or `x.a[i]`, and see what is done with it. What lies
	// behind a pointer or a slice in x is not x's storage.
	var place ast.Expr = use

	for {
		held := v.info.TypeOf(place).Underlying()
		_, array := held.(*types.Array)

		switch parent := parents[place].(type) {
		case *ast.ParenExpr:
			place = parent
		case *ast.SelectorExpr:
			switch held.(type) {
			case *types.Pointer, *types.Interface:
				return true
			}

			// A method call can take its receiver's address.
			if selection, ok := v.info.Selections[parent]; !ok || selection.Kind() != types.FieldVal {
				return false
			}

			place = parent
		case *ast.IndexExpr:
			if parent.X != place || !array {
				return true
			}

			place = parent
		case *ast.UnaryExpr:
			return parent.Op != token.AND
		case *ast.SliceExpr:
			return parent.X != place || !array
		default:
			return true
		}
	}
}

// goImageNamesResult reports whether x is a named result of a function type: a return reads it.
func goImageNamesResult(funcType *ast.FuncType, x *types.Var) bool {
	return funcType.Results != nil && x.Pos() >= funcType.Results.Pos() && x.Pos() < funcType.Results.End()
}
