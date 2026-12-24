// pointerVariableAddress.go - Gbtc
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

// pointerVariableRewrite is what one rewrite of the syntax owes the type information of each package that holds the file.
type pointerVariableRewrite func(info *types.Info)

// foldPointerVariableAddressesInLoad replaces, in every package of the load, a pointer read or stored through the address of
// an unsafe.Pointer variable by the variable itself:
//
//	*(**T)(unsafe.Pointer(&p))       is  (*T)(p)
//	*(**T)(unsafe.Pointer(&p)) = q   is  p = unsafe.Pointer(q)
//
// The two forms are one program in Go: the word of p is read, or written, under the type *T. goccy/go-json writes them so for
// the compiler's escape analysis, `**(**unsafe.Pointer)(unsafe.Pointer(&p)) = v`. In C# p holds an object, not a word, so the
// address route needs a view of the variable for each T, and a store through it has nowhere to go. A read of a uintptr
// variable is folded too, to (*T)(unsafe.Pointer(p)); a store into one is not.
//
// It runs once a load, before anything reads a function body. A tree that a test variant shares with its production package
// is rewritten once, and each package's information records the new nodes.
func foldPointerVariableAddressesInLoad(loaded []*packages.Package) {
	rewrites := map[*ast.File][]pointerVariableRewrite{}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil {
			return
		}

		for _, file := range pkg.Syntax {
			fileRewrites, rewritten := rewrites[file]

			if !rewritten {
				rewrites[file] = foldPointerVariableAddresses(file, pkg.TypesInfo)
				continue
			}

			for _, record := range fileRewrites {
				record(pkg.TypesInfo)
			}
		}
	})
}

// foldPointerVariableAddresses rewrites one file, records the new nodes in info and answers the records, in order, for the
// other packages that hold the file.
func foldPointerVariableAddresses(file *ast.File, info *types.Info) []pointerVariableRewrite {
	var rewrites []pointerVariableRewrite

	apply := func(record pointerVariableRewrite) {
		record(info)
		rewrites = append(rewrites, record)
	}

	// The dereferences that are a target or an address's operand: the variable's storage is meant, not the pointer in it.
	storage := map[ast.Expr]bool{}

	astutil.Apply(file, func(cursor *astutil.Cursor) bool {
		switch node := cursor.Node().(type) {
		case *ast.AssignStmt:
			for i, target := range node.Lhs {
				storage[ast.Unparen(target)] = true

				if node.Tok != token.ASSIGN || len(node.Lhs) != len(node.Rhs) {
					continue
				}

				variable, _, pointer := pointerVariableAddress(ast.Unparen(target), info)

				if variable == nil || !isUnsafePointerVariable(info.TypeOf(variable)) {
					continue
				}

				value := node.Rhs[i]
				node.Lhs[i] = variable

				if tv := info.Types[ast.Unparen(value)]; tv.IsNil() {
					apply(func(info *types.Info) { retype(info, ast.Unparen(value), value, info.TypeOf(variable)) })
					continue
				}

				call := &ast.CallExpr{Fun: pointer.Fun, Lparen: value.Pos(), Args: []ast.Expr{value}, Rparen: value.End()}
				node.Rhs[i] = call
				apply(func(info *types.Info) { info.Types[call] = info.Types[pointer] })
			}
		case *ast.RangeStmt:
			storage[ast.Unparen(node.Key)] = true
			storage[ast.Unparen(node.Value)] = true
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				storage[ast.Unparen(node.X)] = true
			}
		}

		return true
	}, func(cursor *astutil.Cursor) bool {
		star, isStar := cursor.Node().(*ast.StarExpr)

		if !isStar || storage[star] {
			return true
		}

		variable, conversion, pointer := pointerVariableAddress(star, info)

		if variable == nil {
			return true
		}

		// (**T) gives its inner *T, which go/types recorded as a type.
		elem := ast.Unparen(conversion.Fun).(*ast.StarExpr).X
		fun := &ast.ParenExpr{Lparen: elem.Pos(), X: elem, Rparen: elem.End()}
		argument := variable
		var word *ast.CallExpr

		if !isUnsafePointerVariable(info.TypeOf(variable)) {
			word = &ast.CallExpr{Fun: pointer.Fun, Lparen: pointer.Lparen, Args: []ast.Expr{variable}, Rparen: pointer.Rparen}
			argument = word
		}

		call := &ast.CallExpr{Fun: fun, Lparen: conversion.Lparen, Args: []ast.Expr{argument}, Rparen: conversion.Rparen}

		apply(func(info *types.Info) {
			info.Types[fun] = info.Types[elem]

			// The conversion's record is a value's, as the new one's is; the dereference's is a variable's.
			value := info.Types[conversion]
			value.Type = info.TypeOf(star)
			info.Types[call] = value

			if word != nil {
				info.Types[word] = info.Types[pointer]
			}
		})

		cursor.Replace(call)

		return true
	})

	return rewrites
}

// retype records target as the type of the untyped nil node, and of the parenthesized node that holds it.
func retype(info *types.Info, node, outer ast.Expr, target types.Type) {
	for _, expr := range []ast.Expr{node, outer} {
		if tv, ok := info.Types[expr]; ok {
			tv.Type = target
			info.Types[expr] = tv
		}
	}
}

// pointerVariableAddress returns p, the conversion to **T and the conversion to unsafe.Pointer when expr is
// `*(**T)(unsafe.Pointer(&p))` with p an unsafe.Pointer or a uintptr variable; nil otherwise.
func pointerVariableAddress(expr ast.Expr, info *types.Info) (variable ast.Expr, conversion *ast.CallExpr, pointer *ast.CallExpr) {
	star, isStar := expr.(*ast.StarExpr)

	if !isStar {
		return nil, nil, nil
	}

	conversion = typeConversion(star.X, info)

	if conversion == nil {
		return nil, nil, nil
	}

	outer, isPointer := ast.Unparen(conversion.Fun).(*ast.StarExpr)

	if !isPointer {
		return nil, nil, nil
	}

	if _, isPointer = ast.Unparen(outer.X).(*ast.StarExpr); !isPointer {
		return nil, nil, nil
	}

	if pointer = typeConversion(conversion.Args[0], info); pointer == nil || !isUnsafePointerVariable(info.TypeOf(pointer)) {
		return nil, nil, nil
	}

	address, isAddress := ast.Unparen(pointer.Args[0]).(*ast.UnaryExpr)

	if !isAddress || address.Op != token.AND {
		return nil, nil, nil
	}

	variable = ast.Unparen(address.X)

	if of := info.TypeOf(variable); !isUnsafePointerVariable(of) && !types.Identical(of, types.Typ[types.Uintptr]) {
		return nil, nil, nil
	}

	return variable, conversion, pointer
}

// typeConversion returns expr as a call when it converts its one argument to a type; nil otherwise.
func typeConversion(expr ast.Expr, info *types.Info) *ast.CallExpr {
	call, isCall := ast.Unparen(expr).(*ast.CallExpr)

	if !isCall || len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
		return nil
	}

	return call
}

// isUnsafePointerVariable reports whether t is unsafe.Pointer itself, not a type defined over it.
func isUnsafePointerVariable(t types.Type) bool {
	return t != nil && types.Identical(t, types.Typ[types.UnsafePointer])
}
