// inlineArrayNarrow.go - Gbtc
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

// THE NARROW RULE (COORD 2026-12-29 04:24Z)
//
// By default the automatic rule admits just the structs that go2cs 1.26.12.2 admits: those whose own package uses their array
// fields only by element, len, cap and range, passed whole as an interface argument, or through a method. This file is that check of 1.26.12.2.
// `-inline-arrays=+<pattern>` selects the wide rule for a package, which keeps out only what has no spelling (inlineArrayFaces.go).
// The spellings of the wide rule serve both.

// collectStructLitFace records the face of a struct literal that stores a whole array value into an array field. An
// inline array spells exactly one value there, an array literal, through the member's constructor (nested array
// literals likewise, inlineArrayEmission.go). Any other value (a variable, a dereference, a call) is a whole value
// stored, unspelled at I0 as an assignment to x.f is. A literal's key is an identifier, not a selection, so the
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

// narrowUnspelledFace names the use of the inline array subject (the top of stack: an array field selected, or an element of one that
// is itself an array) that the narrow rule keeps out, or returns "".
func narrowUnspelledFace(subject ast.Expr, stack []ast.Node, info *types.Info) string {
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
			return narrowUnspelledFace(top, stack[:at+1], info)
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

		return "a whole value passed as an argument"
	case *ast.RangeStmt:
		if ast.Unparen(p.X) == subject {
			return ""
		}
	case *ast.SliceExpr:
		if ast.Unparen(p.X) == subject {
			return "sliced (x.f[:])"
		}
	case *ast.UnaryExpr:
		if p.Op == token.AND {
			return "its address (&x.f)"
		}
	case *ast.SelectorExpr:
		return "" // x.f.m: a method of the array type, which go2cs does not declare on an unnamed array
	}

	return "a whole value (copied, stored, compared or returned)"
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
