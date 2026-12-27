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
// An inline array (a go.arrays member) is the struct's own memory, not golib's array<T>, so each use of one has its own
// spelling, and the automatic rule keeps a seed out when an array field in its closure is used, in the declaring
// package's NON-TEST files, through a face that has none; GO2CS2009 names the face and its site. The spelled faces are an
// element (indexed, selected through, assigned, compound-assigned), len and cap, range, the whole array boxed into an
// interface and, for a plain array (inlineArrayIsPlain: no name of its own, elements that are not arrays), also
//
//   - the whole array read as a value: copied, passed, returned, compared (inlineArrayValueRead.go);
//   - a value stored into it, by `=` or by a struct literal (inlineArrayStoreSpelled);
//   - a slice of it, and an element's address (inlineArraySliceBase, inlineArrayAddress);
//   - its address converted at once, unsafe.Pointer(&x.f);
//
// the last two only where the package makes no pointer to an array from it (inlineArrayPointerReads.go).
//
// Its address used in any other way is a *[N]T that has no array<T> behind it: *p would panic, so it stays unspelled,
// as does an address below an element.
//
// Forced mode does not consult the faces: an unspelled face there is a C# compile error, as 7.7.4 has it, and so is one
// in a _test.go file or in another package.

// collectUnspelledFaces records, per struct type (inlineTypeKey of the field's own struct), the first array-field use in
// file that an inline array cannot spell.
func collectUnspelledFaces(file *ast.File, fset *token.FileSet, info *types.Info, reads *inlineArrayPointerReads, faces map[string]string) {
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

		if face := unspelledFace(sel, stack, info, reads); face != "" {
			position := fset.Position(sel.Pos())
			faces[key] = fmt.Sprintf("field %s is %s at %s:%d:%d", field, face, filepath.Base(position.Filename), position.Line, position.Column)
		}

		return true
	})
}

// collectStructLitFace records the face of a struct literal that stores a whole array value into an array field. A plain
// array (inlineArrayIsPlain) takes any value there. An array of arrays, or one of a defined type, spells exactly one, an
// array literal, through the member's constructor (nested array literals likewise, inlineArrayEmission.go). Any other
// value (a variable, a dereference, a call) is a whole value stored. A literal's key is an identifier, not a selection, so the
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

		if inlineArrayIsPlain(st.Field(field).Type()) {
			continue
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
func unspelledFace(subject ast.Expr, stack []ast.Node, info *types.Info, reads *inlineArrayPointerReads) string {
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
	plain := inlineArrayIsPlain(info.TypeOf(subject))

	switch p := parent.(type) {
	case *ast.IndexExpr:
		if ast.Unparen(p.X) != subject {
			// The array is the index of a map: a key, read as a value.
			if plain {
				return ""
			}

			return "a whole value (copied, stored, compared or returned)"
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
				if plain {
					return madeArrayPointer("an element's address (&x.f[i])", reads.madeFrom(subject, stack, info))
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
			return unspelledFace(top, stack[:at+1], info, reads)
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

		if plain {
			return ""
		}

		return "a whole value passed as an argument"
	case *ast.RangeStmt:
		if ast.Unparen(p.X) == subject {
			return ""
		}

		return "a whole value a range assigns (for x.f = range y)"
	case *ast.SliceExpr:
		if plain && ast.Unparen(p.X) == subject {
			return madeArrayPointer("sliced (x.f[:])", reads.madeFrom(subject, stack, info))
		}

		if ast.Unparen(p.X) == subject {
			return "sliced (x.f[:])"
		}
	case *ast.UnaryExpr:
		if p.Op == token.AND {
			// unsafe.Pointer(&x.f), the address of its first element
			if converted, _ := up(at - 1); plain {
				if call, isCall := converted.(*ast.CallExpr); isCall && isUnsafePointerConversion(call, info) {
					return madeArrayPointer("its address (unsafe.Pointer(&x.f))", reads.madeFrom(subject, stack, info))
				}
			}

			return "its address (&x.f)"
		}
	case *ast.SelectorExpr:
		return "" // x.f.m: a method of the array type, which go2cs does not declare on an unnamed array
	}

	if plain {
		return ""
	}

	return "a whole value (copied, stored, compared or returned)"
}

// madeArrayPointer names a face that is spelled but for site, where the package makes a pointer to an array from such a value.
func madeArrayPointer(face string, site string) string {
	if site == "" {
		return ""
	}

	return fmt.Sprintf("%s, which the package makes a pointer to an array from at %s,", face, site)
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
