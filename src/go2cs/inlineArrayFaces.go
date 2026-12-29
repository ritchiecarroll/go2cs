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
// interface and, for a plain array (inlineArrayIsPlain: elements that are not arrays), also
//
//   - the whole array read as a value: copied, passed, returned, compared (inlineArrayValueRead.go);
//   - a value stored into it, by `=` or by a struct literal (inlineArrayStoreSpelled);
//   - a slice of it, its address and an element's (inlineArraySliceBase, inlineArrayAddress). The *[N]T is golib's array
//     over the struct's own bytes (ArrayMemory.cs), whoever holds it.
//
// An array of a defined type (`type addr [4]byte`) is plain too, and so are its methods (inlineArrayNamed.go). The address of an
// array of arrays stays unspelled, and so does one below its element.
//
// Forced mode does not consult the faces: an unspelled face there is a C# compile error, as 7.7.4 has it, and so is one
// in a _test.go file or in another package.

// collectUnspelledFaces records, per struct type (inlineTypeKey of the field's own struct), the first array-field use in
// file that an inline array cannot spell or, unless wide, that the narrow rule keeps out (inlineArrayNarrow.go).
func collectUnspelledFaces(file *ast.File, fset *token.FileSet, info *types.Info, wide bool, faces map[string]string) {
	var stack []ast.Node

	face := unspelledFace

	if !wide {
		face = narrowUnspelledFace
	}

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, n)

		if lit, ok := n.(*ast.CompositeLit); ok && !wide {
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

		if why := face(sel, stack, info); why != "" {
			position := fset.Position(sel.Pos())
			faces[key] = fmt.Sprintf("field %s is %s at %s:%d:%d", field, why, filepath.Base(position.Filename), position.Line, position.Column)
		}

		return true
	})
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
// one that is itself an array) when an inline array cannot spell it, or returns "". What has no spelling needs a pointer to, or a
// slice over, an array of arrays: golib's holds a reference to each inner array, and none lies in the struct.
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
	plain := inlineArrayIsPlain(info.TypeOf(subject))

	switch p := parent.(type) {
	case *ast.IndexExpr:
		if ast.Unparen(p.X) != subject {
			return "" // the array is the index of a map: a key, read as a value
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

		// A promoted method needs the address of the embedded field that has it, which no spelling here names.
		if next, _ := up(at - 1); next != nil {
			if sel, ok := next.(*ast.SelectorExpr); ok && ast.Unparen(sel.X) == top {
				if method := info.Selections[sel]; method != nil && method.Kind() == types.MethodVal && len(method.Index()) > 1 && methodTakesPointer(method) {
					return "an element's address (a promoted pointer-receiver method of x.f[i])"
				}
			}
		}

		// An element that is itself an array (x.m[i] of a nested array, every one of which is held inline) has a whole
		// array's faces.
		if _, isArray := inlineArrayTypeOf(info.TypeOf(top)); isArray {
			return unspelledFace(top, stack[:at+1], info)
		}

		return ""
	case *ast.RangeStmt:
		if ast.Unparen(p.X) == subject {
			return ""
		}

		return "a whole value a range assigns (for x.f = range y)"
	case *ast.SliceExpr:
		if !plain && ast.Unparen(p.X) == subject {
			return "an array of arrays, sliced (x.f[:])"
		}
	case *ast.UnaryExpr:
		if p.Op == token.AND && !plain {
			return "an array of arrays, its address (&x.f)"
		}
	case *ast.SelectorExpr:
		// x.f.m, a method of the array's defined type. One with a pointer receiver takes the array's address.
		if method := info.Selections[p]; method != nil && !plain && methodTakesPointer(method) {
			return "an array of arrays, its address (a pointer-receiver method of x.f)"
		}
	}

	return ""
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
