// inlineArrayFaces.go - Gbtc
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

// INLINE-ARRAY FACES (COORD 2026-11-13 06:50Z, ruling (a) on the D3 face question)
//
// An inline array (a go.arrays member) has no array<T> of its own, so the automatic rule keeps a seed out when an array
// field in its closure is used, in the declaring package's NON-TEST files, through a face the emission does not spell,
// and GO2CS2009 names the face and its site. The spelled faces are:
//
//   - an element (indexed, selected through, assigned, compound-assigned), len and cap, and range;
//   - the array read as a value (an argument, a result, a variable, an operand of ==, an interface): its array<T> copy,
//     x.f.ΔCopy() (inlineArrayValueRead.go);
//   - an array stored into the field, in an assignment or a struct literal: the member's own Assign and From;
//   - the field sliced, and the address of one of its elements, over the struct's own storage: Ꮡx.Ꮡf.ΔInlineSlice<E>()
//     (inlineArrayEmission.go), for an element that holds no Go reference and is itself no array.
//
// The address of the array (&x.f), an address below an element (&x.f[i].g), and a store into an array of arrays are not
// spelled.
//
// Forced mode does not consult the faces: an unspelled face there is a C# compile error, as 7.7.4 has it, and so is one
// in a _test.go file or in another package.

// collectUnspelledFaces records, per struct type (inlineTypeKey of the field's own struct), the first array-field use in
// file that an inline array cannot spell.
func collectUnspelledFaces(file *ast.File, fset *token.FileSet, info *types.Info, faces map[string]string) {
	var stack []ast.Node

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, n)

		if lit, ok := n.(*ast.CompositeLit); ok {
			collectStructLitFace(lit, fset, info, faces)
			return true
		}

		sel, ok := n.(*ast.SelectorExpr)

		if !ok {
			return true
		}

		owner, field, ok := arrayFieldOwner(sel, info)

		if !ok {
			return true
		}

		key, ok := inlineTypeKey(owner)

		if !ok {
			return true
		}

		if _, seen := faces[key]; seen {
			return true
		}

		if face := unspelledFace(sel, stack, info); face != "" {
			position := fset.Position(sel.Pos())
			faces[key] = fmt.Sprintf("field %s is %s at %s:%d:%d", field, face, filepath.Base(position.Filename), position.Line, position.Column)
		}

		return true
	})
}

// collectStructLitFace records the face of a struct literal that stores a whole array value into an array field. An
// inline array spells an array literal through the member's constructor (nested array literals likewise,
// inlineArrayEmission.go) and any other value (a variable, a dereference, a call) through From, except for an array of
// arrays, whose other values are unspelled. A literal's key is an identifier, not a selection, so the
// selection walk above never saw this store: x/sys/windows' RawSockaddrBth was admitted and SockaddrBth.sockaddr's
// literal handed array<byte> to its array2<byte> field, CS1503 on release-smoke win-x64 (COORD 2026-11-14 21:32Z).
func collectStructLitFace(lit *ast.CompositeLit, fset *token.FileSet, info *types.Info, faces map[string]string) {
	litType := info.TypeOf(lit)

	if litType == nil {
		return
	}

	st, ok := types.Unalias(litType).Underlying().(*types.Struct)

	if !ok {
		return
	}

	key, ok := inlineTypeKey(litType)

	if !ok {
		return
	}

	if _, seen := faces[key]; seen {
		return
	}

	for i, elt := range lit.Elts {
		field, value := structLitField(st, i, elt)

		if field < 0 {
			continue
		}

		array, isArray := st.Field(field).Type().Underlying().(*types.Array)

		if !isArray || array.Len() == 0 {
			continue
		}

		if inlineArrayStoreIsSpelled(array) {
			continue // the member made from the array<T> (inlineArrayFieldValue)
		}

		if stored := unspelledArrayLitValue(value, array); stored != nil {
			position := fset.Position(stored.Pos())
			faces[key] = fmt.Sprintf("field %s is a whole value stored by a struct literal at %s:%d:%d", st.Field(field).Name(),
				filepath.Base(position.Filename), position.Line, position.Column)

			return
		}
	}
}

// unspelledArrayLitValue returns the first value, at or below value, that initializes an inline array of type array
// without being an array literal, or nil when every one is a literal (an element of a nested array is itself inline).
func unspelledArrayLitValue(value ast.Expr, array *types.Array) ast.Expr {
	lit, isLit := ast.Unparen(value).(*ast.CompositeLit)

	if !isLit {
		return value
	}

	inner, isArray := array.Elem().Underlying().(*types.Array)

	if !isArray || inner.Len() == 0 {
		return nil
	}

	for _, elt := range lit.Elts {
		if kv, isKeyed := elt.(*ast.KeyValueExpr); isKeyed {
			elt = kv.Value
		}

		if stored := unspelledArrayLitValue(elt, inner); stored != nil {
			return stored
		}
	}

	return nil
}

// arrayFieldOwner returns the struct type that declares the array field sel selects (the last struct on the selection's
// path, so a promoted field answers for the embedded struct that declares it), and the field's name.
func arrayFieldOwner(sel *ast.SelectorExpr, info *types.Info) (types.Type, string, bool) {
	selection := info.Selections[sel]

	if selection == nil || selection.Kind() != types.FieldVal {
		return nil, "", false
	}

	if _, ok := selection.Obj().Type().Underlying().(*types.Array); !ok {
		return nil, "", false
	}

	owner := selection.Recv()
	path := selection.Index()

	for _, index := range path[:len(path)-1] {
		if pointer, ok := owner.Underlying().(*types.Pointer); ok {
			owner = pointer.Elem()
		}

		st, ok := owner.Underlying().(*types.Struct)

		if !ok {
			return nil, "", false
		}

		owner = st.Field(index).Type()
	}

	if pointer, ok := owner.Underlying().(*types.Pointer); ok {
		owner = pointer.Elem()
	}

	return owner, selection.Obj().Name(), true
}

// unspelledFace names the face of the inline array subject (the top of stack: an array field selected, or an element of
// one that is itself an array) when an inline array cannot spell it, or returns "".
func unspelledFace(subject ast.Expr, stack []ast.Node, info *types.Info) string {
	// The nearest enclosing node that is not a parenthesis, from index from down.
	up := func(from int) (ast.Node, int) {
		for i := from; i >= 0; i-- {
			if _, ok := stack[i].(*ast.ParenExpr); !ok {
				return stack[i], i
			}
		}

		return nil, -1
	}

	parent, at := up(len(stack) - 2)

	switch p := parent.(type) {
	case *ast.IndexExpr:
		if ast.Unparen(p.X) != subject {
			return "" // the array is the index, which cannot type-check
		}

		// Climb from the element through the field selections and nested indexes below it (x.f[i].g, x.f[i][j]): an
		// address taken anywhere on that path is an address into the inline storage (C1's review, m5).
		var top ast.Expr = p

		for {
			next, nextAt := up(at - 1)

			if below, ok := next.(*ast.SelectorExpr); ok && ast.Unparen(below.X) == top {
				if field := info.Selections[below]; field != nil && field.Kind() == types.FieldVal {
					top, at = below, nextAt
					continue
				}
			}

			if below, ok := next.(*ast.IndexExpr); ok && ast.Unparen(below.X) == top {
				top, at = below, nextAt
				continue
			}

			break
		}

		grand, _ := up(at - 1)

		switch g := grand.(type) {
		case *ast.UnaryExpr:
			if g.Op == token.AND && top == p {
				if inlineArrayElementIsPlain(subject, info) {
					return "" // an element of the slice x.f[:] (inlineArrayElementAddress)
				}

				return "an element's address (&x.f[i])"
			}

			if g.Op == token.AND {
				return "an address below an element (&x.f[i].g, &x.f[i][j])"
			}
		case *ast.SliceExpr:
			if ast.Unparen(g.X) == top {
				return "an element sliced (x.f[i][:])"
			}
		case *ast.SelectorExpr:
			if method := info.Selections[g]; method != nil && method.Kind() == types.MethodVal && ast.Unparen(g.X) == top {
				if signature, ok := method.Obj().Type().(*types.Signature); ok && signature.Recv() != nil {
					if _, pointerRecv := signature.Recv().Type().Underlying().(*types.Pointer); pointerRecv {
						if _, elemIsPointer := info.TypeOf(top).Underlying().(*types.Pointer); !elemIsPointer {
							return "an element's address (a pointer-receiver method of x.f[i])"
						}
					}
				}
			}
		}

		// An element that is itself an array (x.m[i] of a nested array, every one of which is held inline) has a whole
		// array's faces: boxed into an interface parameter it is spelled, stored or compared it is not.
		if _, isArray := info.TypeOf(top).Underlying().(*types.Array); isArray {
			return unspelledFace(top, stack[:at+1], info)
		}

		return ""
	case *ast.CallExpr:
		// len and cap read the constant length; unsafe.Sizeof, Offsetof and Alignof are compile-time constants.
		if builtin := calledBuiltin(p.Fun, info); builtin != nil {
			switch builtin.Name() {
			case "len", "cap", "Sizeof", "Offsetof", "Alignof":
				return ""
			}
		}

		if signature, ok := info.TypeOf(p.Fun).(*types.Signature); ok {
			for i, arg := range p.Args {
				if ast.Unparen(arg) != subject {
					continue
				}

				if parameter := parameterType(signature, i); parameter != nil && types.IsInterface(parameter) {
					return "" // boxed into an interface: the whole inline array, by value
				}
			}
		}

		return "" // an argument: the array<T> copy of a value read (inlineArrayValueRead)
	case *ast.RangeStmt:
		if ast.Unparen(p.X) == subject {
			return ""
		}

		return "a range target"
	case *ast.SliceExpr:
		if ast.Unparen(p.X) == subject {
			if inlineArrayElementIsPlain(subject, info) {
				return "" // a slice over the struct's own storage (inlineArraySliceBase)
			}

			return "sliced (x.f[:])"
		}
	case *ast.AssignStmt:
		// A store of one array into the field is the member's in-place copy, as golib's array<T> spells it.
		if inlineArrayIsOperand(p.Rhs, subject) {
			return ""
		}

		if inlineArrayStoreIsSpelled(info.TypeOf(subject)) {
			return ""
		}

		return "a whole nested array stored"
	case *ast.UnaryExpr:
		if p.Op == token.AND {
			// unsafe.Pointer(&x.f) names the member's own bytes, which are Go's array.
			outer, _ := up(at - 1)

			if call, ok := outer.(*ast.CallExpr); ok && len(call.Args) == 1 && isUnsafePointerType(info.TypeOf(call.Fun)) {
				return ""
			}

			return "its address (&x.f)"
		}
	case *ast.SelectorExpr:
		return "" // x.f.m: a method of the array type, which go2cs does not declare on an unnamed array
	}

	return "" // read as a value: its array<T> copy (inlineArrayValueRead)
}

// inlineArrayElementIsPlain reports whether array is an array expression whose element a slice over the struct's own
// storage carries (inlineSliceElementIsPlain).
func inlineArrayElementIsPlain(array ast.Expr, info *types.Info) bool {
	arrayType, ok := info.TypeOf(array).Underlying().(*types.Array)
	return ok && inlineSliceElementIsPlain(arrayType.Elem())
}

// inlineArrayStoreIsSpelled reports whether a store of a whole array value into an inline array of type t is spelled:
// golib's array<T> holds the elements a member holds, except where each is itself an array.
func inlineArrayStoreIsSpelled(t types.Type) bool {
	array, ok := t.Underlying().(*types.Array)

	if !ok {
		return false
	}

	_, nested := array.Elem().Underlying().(*types.Array)

	return !nested
}

// inlineArrayIsOperand reports whether subject is one of exprs, parentheses aside.
func inlineArrayIsOperand(exprs []ast.Expr, subject ast.Expr) bool {
	for _, expr := range exprs {
		if ast.Unparen(expr) == subject {
			return true
		}
	}

	return false
}

// calledBuiltin returns the builtin a call's function names (len, or unsafe.Offsetof through its package), or nil.
func calledBuiltin(fun ast.Expr, info *types.Info) *types.Builtin {
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		builtin, _ := info.Uses[f].(*types.Builtin)
		return builtin
	case *ast.SelectorExpr:
		builtin, _ := info.Uses[f.Sel].(*types.Builtin)
		return builtin
	}

	return nil
}

// parameterType returns the type the i-th argument binds to, the variadic element included.
func parameterType(signature *types.Signature, i int) types.Type {
	params := signature.Params()

	if params.Len() == 0 {
		return nil
	}

	if signature.Variadic() && i >= params.Len()-1 {
		if slice, ok := params.At(params.Len() - 1).Type().(*types.Slice); ok {
			return slice.Elem()
		}
	}

	if i < params.Len() {
		return params.At(i).Type()
	}

	return nil
}
