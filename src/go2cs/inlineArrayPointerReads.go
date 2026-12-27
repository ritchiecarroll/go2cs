// inlineArrayPointerReads.go - Gbtc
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
	"path/filepath"
)

// AN ARRAY POINTER MADE FROM AN INLINE ARRAY'S ADDRESS (issue 100's review)
//
// `p := (*[4]uint32)(unsafe.Pointer(&rs[1].A))` is a pointer to an array, and an inline array is the struct's own memory:
// there is no array<T> behind p, so `*p`, `p[i]` in most places and `range p` panic by name (golib's NativeArrayBox).
// With the array outside, in an array<T>, p names that array and each of them is Go's. So the automatic rule keeps a
// type's arrays outside when a *[N]E is made from the address of one:
//
//   - at once, `(*[N]E)(unsafe.Pointer(&x.f))`, `(*[N]E)(unsafe.Pointer(&x.f[i]))`, `(*[N]T)(x.f[:])`: the type itself;
//   - out of sight, where the address, the element's address or the slice is kept or passed first: any type whose array
//     leaves that way in a package that makes a *[N]E from such a value.
//
// `(*[N]E)(p)[lo:hi]` makes a slice and no array pointer, and so does a variable that is only ever sliced; with p kept first,
// `(*[N]E)(p)[i]` and `*(*[N]E)(p)` read one element and a copy. All are the memory's own (unsafe.cs, the view doors), so
// none counts.
//
// The rule reads one package. An address or a slice that leaves for another package is not followed there.

// inlineArrayPointerReads is what one package's non-test files make a *[N]E from.
type inlineArrayPointerReads struct {
	pkg      *types.Package
	direct   map[string]string // inlineTypeKey -> the face: made at once from a field of that struct
	pointers map[string]string // a pointer's element type, by type string, or "unsafe.Pointer" or "uintptr" -> the first site
	slices   map[string]string // a slice's element type -> the first site
	elements map[string]bool   // a slice's element type, where the address of a slice's element is taken
	number   string            // the first unsafe.Pointer(n), n a number the package keeps
}

const (
	unsafePointerSource = "unsafe.Pointer"
	uintptrSource       = "uintptr"
)

func newInlineArrayPointerReads(pkg *types.Package) *inlineArrayPointerReads {
	return &inlineArrayPointerReads{pkg: pkg, direct: map[string]string{}, pointers: map[string]string{}, slices: map[string]string{}, elements: map[string]bool{}}
}

// collect records file's conversions to a pointer to an array.
func (r *inlineArrayPointerReads) collect(file *ast.File, fset *token.FileSet, info *types.Info) {
	var stack []ast.Node

	onlySliced := slicedOnly(file, info)

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, n)

		if unary, ok := n.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			if index, ok := ast.Unparen(unary.X).(*ast.IndexExpr); ok {
				if slice, ok := typeUnder[*types.Slice](info.TypeOf(index.X)); ok {
					r.elements[types.TypeString(slice.Elem(), nil)] = true
				}
			}

			return true
		}

		call, ok := n.(*ast.CallExpr)

		if !ok || len(call.Args) != 1 {
			return true
		}

		target, ok := info.Types[call.Fun]

		if !ok || !target.IsType() {
			return true
		}

		site := func() string {
			position := fset.Position(call.Pos())
			return fmt.Sprintf("%s:%d:%d", filepath.Base(position.Filename), position.Line, position.Column)
		}

		if isUnsafePointerType(target.Type) && r.number == "" {
			if source := addressSource(call.Args[0], info); source != nil && isUintptrType(info.TypeOf(source)) && info.Types[source].Value == nil {
				r.number = site()
			}
		}

		pointer, ok := typeUnder[*types.Pointer](target.Type)

		if !ok {
			return true
		}

		if _, ok := typeUnder[*types.Array](pointer.Elem()); !ok {
			return true
		}

		// Sliced at once, or kept in a variable that is only sliced, it is a slice of the memory; indexed or dereferenced at
		// once, one element or a copy of it.
		sliced, read := false, false

		for i := len(stack) - 2; i >= 0; i-- {
			if _, ok := stack[i].(*ast.ParenExpr); ok {
				continue
			}

			switch parent := stack[i].(type) {
			case *ast.SliceExpr:
				sliced = true
			case *ast.IndexExpr, *ast.StarExpr:
				read = true
			case *ast.AssignStmt:
				if parent.Tok == token.DEFINE && len(parent.Lhs) == len(parent.Rhs) {
					for j, value := range parent.Rhs {
						if name, ok := parent.Lhs[j].(*ast.Ident); ok && ast.Unparen(value) == call {
							sliced = onlySliced(info.Defs[name])
						}
					}
				}
			case *ast.ValueSpec:
				for j, value := range parent.Values {
					if ast.Unparen(value) == call && len(parent.Names) == len(parent.Values) {
						sliced = onlySliced(info.Defs[parent.Names[j]])
					}
				}
			}

			break
		}

		argType := info.TypeOf(call.Args[0])

		if slice, ok := typeUnder[*types.Slice](argType); ok {
			if sel := slicedArrayField(call.Args[0], info); sel != nil {
				r.markDirect(sel, info, "its address made a pointer to an array, (*[N]T)(x.f[:]),", site())
			} else {
				r.noteSource(r.slices, types.TypeString(slice.Elem(), nil), site())
			}

			return true
		}

		if argType == nil || !isUnsafePointerType(argType) || sliced {
			return true
		}

		source := addressSource(call.Args[0], info)

		if source == nil {
			return true
		}

		if unary, ok := source.(*ast.UnaryExpr); ok && unary.Op == token.AND {
			if sel, slice := addressedArrayField(unary.X, info); sel != nil {
				r.markDirect(sel, info, "its address made a pointer to an array, (*[N]T)(unsafe.Pointer(&x.f)),", site())
			} else if slice != nil && !read {
				r.noteSource(r.slices, types.TypeString(slice.Elem(), nil), site())
			}

			return true
		}

		if read {
			return true
		}

		switch sourceType := info.TypeOf(source); {
		case sourceType == nil || info.Types[source].Value != nil || info.Types[source].IsNil():
		case isUnsafePointerType(sourceType):
			r.noteSource(r.pointers, unsafePointerSource, site())
		case isUintptrType(sourceType):
			r.noteSource(r.pointers, uintptrSource, site())
		default:
			if from, ok := typeUnder[*types.Pointer](sourceType); ok {
				r.noteSource(r.pointers, types.TypeString(from.Elem(), nil), site())
			}
		}

		return true
	})
}

// slicedOnly answers whether a local variable that file declares is used for nothing but slices of it, `p[lo:hi]`.
func slicedOnly(file *ast.File, info *types.Info) func(types.Object) bool {
	var stack []ast.Node

	other := map[types.Object]bool{}

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, n)

		name, ok := n.(*ast.Ident)

		if !ok || info.Uses[name] == nil {
			return true
		}

		var used ast.Node = name

		for i := len(stack) - 2; i >= 0; i-- {
			if _, ok := stack[i].(*ast.ParenExpr); !ok {
				if slice, ok := stack[i].(*ast.SliceExpr); !ok || slice.X != used {
					other[info.Uses[name]] = true
				}

				break
			}

			used = stack[i]
		}

		return true
	})

	return func(object types.Object) bool {
		local, ok := object.(*types.Var)

		return ok && local.Parent() != nil && local.Pkg() != nil && local.Parent() != local.Pkg().Scope() && !other[object]
	}
}

func (r *inlineArrayPointerReads) noteSource(sources map[string]string, key string, site string) {
	if _, seen := sources[key]; !seen {
		sources[key] = site
	}
}

// markDirect records the face of sel's own struct.
func (r *inlineArrayPointerReads) markDirect(sel *ast.SelectorExpr, info *types.Info, face string, site string) {
	owner, field, ok := arrayFieldOwner(sel, info)

	if !ok {
		return
	}

	if key, ok := inlineTypeKey(owner); ok {
		if _, seen := r.direct[key]; !seen {
			r.direct[key] = fmt.Sprintf("field %s is %s at %s", field, face, site)
		}
	}
}

// madeFrom returns the site where the package makes a *[N]E from a value like the one the use of an array field at the top
// of stack leaves as, or "": subject is the field (`&x.f`, `x.f[:]`), or the element whose address is taken (`&x.f[i]`).
func (r *inlineArrayPointerReads) madeFrom(subject ast.Expr, stack []ast.Node, info *types.Info) string {
	var value ast.Expr = subject

	for i := len(stack) - 2; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.ParenExpr:
		case *ast.UnaryExpr:
			if p.Op != token.AND {
				return ""
			}
		case *ast.SliceExpr:
			if p.X != value {
				return ""
			}
		case *ast.IndexExpr:
			// An element read or stored, unless its address is what leaves.
			if p.X != value || i == 0 || !isAddressOf(stack[:i]) {
				return ""
			}
		case *ast.BinaryExpr:
			switch p.Op {
			case token.ADD, token.SUB, token.AND, token.OR, token.XOR, token.AND_NOT:
			default:
				return "" // compared
			}
		case *ast.CallExpr:
			if p.Fun == value {
				return ""
			}

			if target, ok := info.Types[p.Fun]; ok && target.IsType() {
				break
			}

			callee := calledObject(p.Fun, info)

			if builtin, ok := callee.(*types.Builtin); ok {
				// Its pointer or slice goes on through these; the others read it or copy it.
				switch builtin.Name() {
				case "Add", "Slice", "SliceData":
				case "append":
					if p.Args[0] != value {
						return ""
					}
				default:
					return ""
				}

				break
			}

			if function, ok := callee.(*types.Func); ok && function.Pkg() != r.pkg {
				return "" // another package's: not followed
			}

			return r.source(value, info)
		case *ast.StarExpr, *ast.SelectorExpr, *ast.ExprStmt, *ast.RangeStmt:
			// read through at once
			return ""
		default:
			return r.source(value, info)
		}

		value = stack[i].(ast.Expr)
	}

	return ""
}

// source returns the site where the package makes a *[N]E from a value of e's type.
func (r *inlineArrayPointerReads) source(e ast.Expr, info *types.Info) string {
	t := info.TypeOf(e)

	switch {
	case t == nil:
		return ""
	case isUnsafePointerType(t):
		return r.pointers[unsafePointerSource]
	case isUintptrType(t):
		if site := r.pointers[uintptrSource]; site != "" || r.number == "" {
			return site
		}

		return r.pointers[unsafePointerSource]
	}

	ofPointer := func(elem types.Type) string {
		if site := r.pointers[types.TypeString(elem, nil)]; site != "" {
			return site
		}

		return r.pointers[unsafePointerSource]
	}

	if pointer, ok := typeUnder[*types.Pointer](t); ok {
		return ofPointer(pointer.Elem())
	}

	if slice, ok := typeUnder[*types.Slice](t); ok {
		key := types.TypeString(slice.Elem(), nil)

		if site := r.slices[key]; site != "" || !r.elements[key] {
			return site
		}

		return ofPointer(slice.Elem())
	}

	return ""
}

// addressSource returns the expression a pointer value was made from, through the conversions to unsafe.Pointer and uintptr,
// unsafe.Add and the arithmetic around it, or nil when nothing here is a pointer.
func addressSource(e ast.Expr, info *types.Info) ast.Expr {
	for {
		e = ast.Unparen(e)

		switch node := e.(type) {
		case *ast.CallExpr:
			if builtin := calledBuiltin(node.Fun, info); builtin != nil && builtin.Name() == "Add" && len(node.Args) == 2 {
				e = node.Args[0]
				continue
			}

			target, ok := info.Types[node.Fun]

			if !ok || !target.IsType() || len(node.Args) != 1 || !isUnsafePointerType(target.Type) && !isUintptrType(target.Type) {
				return e
			}

			e = node.Args[0]
		case *ast.BinaryExpr:
			// p + n: the operand that is an address, and the left one when both are only numbers.
			if source := addressSource(node.X, info); source == nil || info.Types[source].Value != nil {
				e = node.Y
				continue
			}

			e = node.X
		default:
			return e
		}
	}
}

// addressedArrayField returns the selection of the array field whose storage x, the operand of an &, is in: x.f itself or an
// element of it, x.f[i]. Where x is an element of a slice it returns that slice's type instead.
func addressedArrayField(x ast.Expr, info *types.Info) (*ast.SelectorExpr, *types.Slice) {
	for {
		x = ast.Unparen(x)

		switch node := x.(type) {
		case *ast.IndexExpr:
			if sel := slicedArrayField(node.X, info); sel != nil {
				return sel, nil
			}

			if slice, ok := typeUnder[*types.Slice](info.TypeOf(node.X)); ok {
				return nil, slice
			}

			x = node.X
		case *ast.SelectorExpr:
			if _, _, ok := arrayFieldOwner(node, info); ok {
				return node, nil
			}

			return nil, nil
		default:
			return nil, nil
		}
	}
}

// slicedArrayField returns the selection of the array field that e slices, `x.f[lo:hi]`, or nil.
func slicedArrayField(e ast.Expr, info *types.Info) *ast.SelectorExpr {
	slice, ok := ast.Unparen(e).(*ast.SliceExpr)

	if !ok {
		return nil
	}

	for {
		inner, ok := ast.Unparen(slice.X).(*ast.SliceExpr)

		if !ok {
			break
		}

		slice = inner
	}

	if sel, ok := ast.Unparen(slice.X).(*ast.SelectorExpr); ok {
		if _, _, ok := arrayFieldOwner(sel, info); ok {
			return sel
		}
	}

	return nil
}

// isAddressOf reports whether the node above the top of stack, parentheses aside, takes an address.
func isAddressOf(stack []ast.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		if _, ok := stack[i].(*ast.ParenExpr); ok {
			continue
		}

		unary, ok := stack[i].(*ast.UnaryExpr)

		return ok && unary.Op == token.AND
	}

	return false
}

// calledObject returns the function, builtin or variable a call names, or nil.
func calledObject(fun ast.Expr, info *types.Info) types.Object {
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return info.Uses[f]
	case *ast.SelectorExpr:
		return info.Uses[f.Sel]
	case *ast.IndexExpr:
		return calledObject(f.X, info)
	case *ast.IndexListExpr:
		return calledObject(f.X, info)
	}

	return nil
}

func isUintptrType(t types.Type) bool {
	basic, ok := typeUnder[*types.Basic](t)
	return ok && basic.Kind() == types.Uintptr
}

// typeUnder returns t's underlying type as U.
func typeUnder[U types.Type](t types.Type) (U, bool) {
	if t == nil {
		var none U
		return none, false
	}

	u, ok := t.Underlying().(U)

	return u, ok
}
