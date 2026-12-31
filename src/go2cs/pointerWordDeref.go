// pointerWordDeref.go - Gbtc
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

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

// normalizePointerWordDerefsInLoad rewrites a pointer taken out of a variable of type unsafe.Pointer or uintptr through
// the variable's own address into the conversion it is, before anything reads a function body: for `p unsafe.Pointer`,
//
//	*(**T)(unsafe.Pointer(&p))        becomes (*T)(p)
//	**(**T)(unsafe.Pointer(&p)) = v   becomes *(*T)(p) = v
//
// and for `p uintptr`, (*T)(unsafe.Pointer(p)). The two spellings mean the same: p's word is read as a *T. Go code
// writes the longer one to keep p from escaping to the heap (goccy/go-json's decoder writes every value that way).
// Converted, the longer one boxed p and read the word in a view of that box, which knows the number in p and not the
// variable p was made from: a field of a struct that holds a reference was not reached, and for T = unsafe.Pointer the
// store was refused (GO2CS2027). The conversion of p has the variable.
//
// A deref that is written to, `*(**T)(unsafe.Pointer(&p)) = q`, or whose address is taken, is the variable p and stays.
// A tree a test variant shares with its production package is rewritten once; the rewrite is idempotent.
func normalizePointerWordDerefsInLoad(loaded []*packages.Package) {
	visitUnsafePointerFiles(loaded, normalizePointerWordDerefs)
}

func normalizePointerWordDerefs(file *ast.File, info *types.Info) {
	if !derefsPointerToPointer(file) {
		return
	}

	places := map[ast.Expr]bool{}

	astutil.Apply(file, func(cursor *astutil.Cursor) bool {
		switch node := cursor.Node().(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				places[ast.Unparen(target)] = true
			}
		case *ast.RangeStmt:
			places[ast.Unparen(node.Key)] = true
			places[ast.Unparen(node.Value)] = true
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				places[ast.Unparen(node.X)] = true
			}
		case *ast.StarExpr:
			if conversion := pointerWordConversion(node, info); conversion != nil && !places[node] {
				cursor.Replace(conversion)
			}
		}

		return true
	}, nil)
}

// derefsPointerToPointer reports whether file has a deref of a conversion to a pointer to a pointer, `*(**T)(x)`, at all: astutil.Apply is a
// costly way to find out that it has not.
func derefsPointerToPointer(file *ast.File) (found bool) {
	ast.Inspect(file, func(node ast.Node) bool {
		if deref, ok := node.(*ast.StarExpr); ok && !found {
			if conversion, ok := ast.Unparen(deref.X).(*ast.CallExpr); ok {
				if pointer, ok := ast.Unparen(conversion.Fun).(*ast.StarExpr); ok {
					_, found = ast.Unparen(pointer.X).(*ast.StarExpr)
				}
			}
		}

		return !found
	})

	return found
}

// pointerWordConversion returns the conversion `(*T)(p)` that deref, `*(**T)(unsafe.Pointer(&p))`, is, or nil when it
// is not that shape or p is neither an unsafe.Pointer nor a uintptr.
func pointerWordConversion(deref *ast.StarExpr, info *types.Info) *ast.CallExpr {
	outer, ok := ast.Unparen(deref.X).(*ast.CallExpr)

	if !ok || len(outer.Args) != 1 || !info.Types[outer.Fun].IsType() {
		return nil
	}

	pointerToPointer, ok := ast.Unparen(outer.Fun).(*ast.StarExpr)

	if !ok {
		return nil
	}

	pointer, ok := ast.Unparen(pointerToPointer.X).(*ast.StarExpr)

	if !ok {
		return nil
	}

	inner, ok := ast.Unparen(outer.Args[0]).(*ast.CallExpr)

	if !ok || len(inner.Args) != 1 || !info.Types[inner.Fun].IsType() || !isUnsafePointerType(info.TypeOf(inner)) {
		return nil
	}

	address, ok := ast.Unparen(inner.Args[0]).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return nil
	}

	word := address.X
	argument := word

	switch wordType := info.TypeOf(word); {
	case isUnsafePointerType(wordType):
	case wordType != nil && types.Identical(types.Unalias(wordType), types.Typ[types.Uintptr]):
		call := &ast.CallExpr{Fun: inner.Fun, Lparen: inner.Lparen, Args: []ast.Expr{word}, Rparen: inner.Rparen}
		info.Types[call] = info.Types[inner]
		argument = call
	default:
		return nil
	}

	conversion := &ast.CallExpr{
		Fun:    &ast.ParenExpr{Lparen: pointerToPointer.Pos(), X: pointer, Rparen: pointerToPointer.End()},
		Lparen: outer.Lparen,
		Args:   []ast.Expr{argument},
		Rparen: outer.Rparen,
	}

	info.Types[conversion.Fun] = info.Types[pointer]

	// The conversion is a value of the deref's type; the deref was addressable, and a conversion is not.
	value := info.Types[outer]
	value.Type = info.TypeOf(deref)
	info.Types[conversion] = value

	return conversion
}
