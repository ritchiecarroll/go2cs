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
// A function that only returns its parameter's address is that address: with `func up(n uintptr) unsafe.Pointer { return
// unsafe.Pointer(&n) }`, `**(**int32)(up(bp + 8))` is `*(*int32)(unsafe.Pointer(bp + 8))`. C code translated to Go in 2026 reads and
// writes every variable so, and each time the parameter would be boxed, its place numbered, and the number looked up again.
//
// A T that is an array, or a struct that holds one, is taken out of any other word the same way: for `w unsafe.Pointer`,
//
//	*(**T)(w)   becomes (*T)(*(*unsafe.Pointer)(w))
//
// which reads w's word as the pointer it holds. C code translated to Go reads its variables so, from memory it has
// from elsewhere.
// A pointer to a pointer has no place for the array's length, nor does it say that the program lays T over memory
// (inlineArrayAdmission.go); the conversion has both.
//
// A deref that is written to, `*(**T)(unsafe.Pointer(&p)) = q`, or whose address is taken, is the variable p and stays.
// A tree a test variant shares with its production package is rewritten once; the rewrite is idempotent.
func normalizePointerWordDerefsInLoad(loaded []*packages.Package) {
	addresses := parameterAddresses{}

	visitUnsafePointerFiles(loaded, addresses.find)

	visitUnsafePointerFiles(loaded, func(file *ast.File, info *types.Info) {
		normalizePointerWordDerefs(file, info, addresses)
	})
}

// parameterAddresses holds the functions `func up(p P) unsafe.Pointer { return unsafe.Pointer(&p) }`, P uintptr or unsafe.Pointer.
type parameterAddresses map[types.Object]bool

func (addresses parameterAddresses) find(file *ast.File, info *types.Info) {
	for _, decl := range file.Decls {
		function, ok := decl.(*ast.FuncDecl)

		if !ok || function.Recv != nil || function.Body == nil || len(function.Body.List) != 1 {
			continue
		}

		signature, ok := info.TypeOf(function.Name).(*types.Signature)

		if !ok || signature.Params().Len() != 1 || signature.Variadic() || signature.TypeParams().Len() != 0 {
			continue
		}

		result, ok := function.Body.List[0].(*ast.ReturnStmt)

		if !ok || len(result.Results) != 1 {
			continue
		}

		if name, ok := ast.Unparen(addressedWord(result.Results[0], info)).(*ast.Ident); ok && info.Uses[name] == signature.Params().At(0) {
			addresses[info.Defs[function.Name]] = true
		}
	}
}

// argumentOf returns x where operand is `up(x)`, up one of these functions, and nil for any other.
func (addresses parameterAddresses) argumentOf(operand ast.Expr, info *types.Info) ast.Expr {
	call, ok := ast.Unparen(operand).(*ast.CallExpr)

	if !ok || len(call.Args) != 1 {
		return nil
	}

	var name *ast.Ident

	switch function := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		name = function
	case *ast.SelectorExpr:
		name = function.Sel
	default:
		return nil
	}

	// A constant, `up(0)`, is a word only as up's argument.
	if !addresses[info.Uses[name]] || info.Types[call.Args[0]].Value != nil {
		return nil
	}

	return call.Args[0]
}

func normalizePointerWordDerefs(file *ast.File, info *types.Info, addresses parameterAddresses) {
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
			if conversion := pointerWordConversion(node, info, addresses); conversion != nil && !places[node] {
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
func pointerWordConversion(deref *ast.StarExpr, info *types.Info, addresses parameterAddresses) *ast.CallExpr {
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

	argument := wordOfVariable(outer, info, addresses)

	if argument == nil {
		argument = wordOfArrayPointer(outer, info.TypeOf(pointer.X), info)
	}

	if argument == nil {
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

// wordOfVariable returns p, as an unsafe.Pointer, for the conversion `(**T)(unsafe.Pointer(&p))` whose p is an unsafe.Pointer or a
// uintptr, and nil for any other.
func wordOfVariable(conversion *ast.CallExpr, info *types.Info, addresses parameterAddresses) ast.Expr {
	operand := conversion.Args[0]
	word := addressedWord(operand, info)

	if word == nil {
		word = addresses.argumentOf(operand, info)
	}

	if word == nil || isUnsafePointerType(info.TypeOf(word)) {
		return word
	}

	call := ast.Unparen(operand).(*ast.CallExpr)
	pointer := &ast.CallExpr{Fun: unsafePointerName(conversion.Fun, info), Lparen: call.Lparen, Args: []ast.Expr{word}, Rparen: call.Rparen}
	info.Types[pointer] = info.Types[call]

	return pointer
}

// unsafePointerName names the type unsafe.Pointer where like, a type too, stands.
func unsafePointerName(like ast.Expr, info *types.Info) *ast.Ident {
	object := types.Unsafe.Scope().Lookup("Pointer")
	name := &ast.Ident{NamePos: like.Pos(), Name: object.Name()}
	tv := info.Types[like]
	tv.Type = object.Type()
	info.Types[name] = tv
	info.Uses[name] = object

	return name
}

// addressedWord returns p for `unsafe.Pointer(&p)` whose p is an unsafe.Pointer or a uintptr, and nil for any other.
func addressedWord(operand ast.Expr, info *types.Info) ast.Expr {
	conversion, ok := ast.Unparen(operand).(*ast.CallExpr)

	if !ok || len(conversion.Args) != 1 || !info.Types[conversion.Fun].IsType() || !isUnsafePointerType(info.TypeOf(conversion)) {
		return nil
	}

	address, ok := ast.Unparen(conversion.Args[0]).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return nil
	}

	if t := info.TypeOf(address.X); t == nil || !isUnsafePointerType(t) && !types.Identical(types.Unalias(t), types.Typ[types.Uintptr]) {
		return nil
	}

	return address.X
}

// wordOfArrayPointer returns `*(*unsafe.Pointer)(w)` for the conversion `(**T)(w)`, w an unsafe.Pointer, whose T is an array or a
// struct that holds one, and nil for any other.
func wordOfArrayPointer(conversion *ast.CallExpr, pointee types.Type, info *types.Info) ast.Expr {
	operand := conversion.Args[0]

	if pointee == nil || !isUnsafePointerType(info.TypeOf(operand)) {
		return nil
	}

	switch underlying := pointee.Underlying().(type) {
	case *types.Array:
	case *types.Struct:
		if !structHoldsArray(underlying, 0) {
			return nil
		}
	default:
		return nil
	}

	record := func(expr ast.Expr, like ast.Expr, t types.Type) {
		tv := info.Types[like]
		tv.Type = t
		info.Types[expr] = tv
	}

	word := types.Typ[types.UnsafePointer]
	name := unsafePointerName(conversion.Fun, info)
	pointer := &ast.StarExpr{Star: conversion.Fun.Pos(), X: name}
	pointerType := &ast.ParenExpr{Lparen: conversion.Fun.Pos(), X: pointer, Rparen: conversion.Fun.End()}
	wordPointer := &ast.CallExpr{Fun: pointerType, Lparen: conversion.Lparen, Args: conversion.Args, Rparen: conversion.Rparen}
	load := &ast.StarExpr{Star: conversion.Pos(), X: wordPointer}

	record(pointer, conversion.Fun, types.NewPointer(word))
	record(pointerType, conversion.Fun, types.NewPointer(word))
	record(wordPointer, conversion, types.NewPointer(word))
	record(load, conversion, word)

	return load
}
