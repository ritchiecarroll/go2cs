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
// The call stays where the statement calls another function after it that could change the argument (callOrder): Go reads the
// argument before that call. A kept call costs about 40 times the plain read, so a function that only computes (computingFunctions) is
// none of these.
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
	addresses, computing := parameterAddresses{}, computingFunctions{}

	visitUnsafePointerFiles(loaded, func(file *ast.File, info *types.Info) {
		addresses.find(file, info)
		computing.find(file, info)
	})

	visitUnsafePointerFiles(loaded, func(file *ast.File, info *types.Info) {
		normalizePointerWordDerefs(file, info, addresses, computing)
	})
}

// computingFunctions holds the functions that return a value computed from their parameters and do nothing else, such as `func
// Int32FromUint8(n uint8) int32 { return int32(n) }`. C code translated to Go writes its conversions as calls of them.
type computingFunctions map[types.Object]bool

func (computing computingFunctions) find(file *ast.File, info *types.Info) {
	for _, decl := range file.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok && function.Recv == nil && function.Body != nil && onlyComputes(function.Body, info) {
			computing[info.Defs[function.Name]] = true
		}
	}
}

// onlyComputes reports whether body holds nothing but returns and ifs over constants, local names, conversions and operators that
// cannot panic.
func onlyComputes(body ast.Node, info *types.Info) bool {
	computes := true

	isBasicType := func(t types.Type) bool {
		_, ok := t.Underlying().(*types.Basic)
		return ok
	}

	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case nil, *ast.BlockStmt, *ast.ReturnStmt, *ast.ParenExpr, *ast.BasicLit:
		case *ast.IfStmt:
			computes = computes && node.Init == nil
		case *ast.CallExpr:
			// The type is no operand, and a conversion to an array or from an interface is none of these.
			computes = computes && info.Types[node.Fun].IsType() && isBasicType(info.TypeOf(node)) && isBasicType(info.TypeOf(node.Args[0])) &&
				onlyComputes(node.Args[0], info)
			return false
		case *ast.UnaryExpr:
			computes = computes && node.Op != token.AND && node.Op != token.ARROW
		case *ast.BinaryExpr:
			switch node.Op {
			case token.QUO, token.REM, token.SHL, token.SHR:
				computes = false
			}
		case *ast.Ident:
			variable, ok := info.Uses[node].(*types.Var)
			isLocal := ok && variable.Parent() != variable.Pkg().Scope() && isBasicType(variable.Type())
			computes = computes && (isLocal || info.Types[node].Value != nil)
		default:
			computes = false
		}

		return computes
	})

	return computes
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

func normalizePointerWordDerefs(file *ast.File, info *types.Info, addresses parameterAddresses, computing computingFunctions) {
	if !derefsPointerToPointer(file) {
		return
	}

	places := map[ast.Expr]bool{}
	order := callOrder{info: info, addresses: addresses, computing: computing}

	astutil.Apply(file, func(cursor *astutil.Cursor) bool {
		order.path = append(order.path, cursor.Node())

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
			if conversion := pointerWordConversion(node, info, &order); conversion != nil && !places[node] {
				cursor.Replace(conversion)
			}
		}

		return true
	}, func(*astutil.Cursor) bool {
		order.path = order.path[:len(order.path)-1]
		return true
	})
}

// callOrder answers whether a call `up(x)` of a function that returns its parameter's address may be written as x: Go evaluates x
// when it calls up, before the calls that follow in the statement, and a plain x may be read after them.
type callOrder struct {
	info      *types.Info
	addresses parameterAddresses
	computing computingFunctions
	path      []ast.Node // from the file to the node that is visited

	function   *ast.FuncDecl // the function that changeable was made for
	changeable map[types.Object]bool
}

// argumentOf returns x where operand is `up(x)` and x has the same value after the calls that follow it, and nil for any other.
func (order *callOrder) argumentOf(operand ast.Expr) ast.Expr {
	argument := order.addresses.argumentOf(operand, order.info)

	if argument == nil || order.callFollows(argument) && !order.isStable(argument) {
		return nil
	}

	return argument
}

// callFollows reports whether the statement that argument is part of calls a function, or receives from a channel, after argument.
// A call that argument is an operand of is made with its value.
func (order *callOrder) callFollows(argument ast.Expr) (follows bool) {
	top := len(order.path) - 1

	for top > 0 {
		if _, ok := order.path[top].(ast.Expr); !ok {
			break
		}

		top--
	}

	var visit func(node ast.Node) bool

	visit = func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			// The left operand of `&&` and `||` is a finished value before the right one begins.
			if (node.Op == token.LAND || node.Op == token.LOR) && node.X.Pos() <= argument.Pos() && argument.End() <= node.X.End() {
				ast.Inspect(node.X, visit)
				return false
			}
		case ast.Stmt:
			// The body of an `if` or a `for`, and the statement in front of its condition, are not evaluated with it.
			return node == order.path[top]
		case *ast.UnaryExpr:
			follows = follows || node.Op == token.ARROW && node.Pos() >= argument.End()
		case *ast.CallExpr:
			follows = follows || node.Pos() >= argument.End() && order.canChangeVariables(node) && !order.onlyComputes(node)
		}

		return !follows
	}

	ast.Inspect(order.path[top], visit)

	return follows
}

// canChangeVariables reports whether call runs code of the program: no conversion, and none of the builtins that only compute.
func (order *callOrder) canChangeVariables(call *ast.CallExpr) bool {
	if order.info.Types[call.Fun].IsType() {
		return false
	}

	var name *ast.Ident

	switch function := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		name = function
	case *ast.SelectorExpr:
		name = function.Sel
	default:
		return true
	}

	switch function := order.info.Uses[name].(type) {
	case *types.Builtin:
		switch function.Name() {
		case "append", "clear", "close", "copy", "delete", "panic", "print", "println", "recover":
			return true
		}

		return false
	case *types.Func:
		return !order.addresses[function]
	}

	return true
}

// onlyComputes reports whether call is of one of the computingFunctions.
func (order *callOrder) onlyComputes(call *ast.CallExpr) bool {
	return order.computing[calleeFunc(order.info, call)]
}

// isStable reports whether no call can change the value of expr: it is computed from constants, addresses, results of calls, and local
// variables that no pointer and no function literal reaches to change them.
func (order *callOrder) isStable(expr ast.Expr) bool {
	expr = ast.Unparen(expr)

	if tv := order.info.Types[expr]; tv.Value != nil || tv.IsNil() {
		return true
	}

	switch expr := expr.(type) {
	case *ast.Ident:
		variable, ok := order.info.Uses[expr].(*types.Var)
		return ok && !order.changeableVariables()[variable] && variable.Parent() != variable.Pkg().Scope()
	case *ast.BinaryExpr:
		return order.isStable(expr.X) && order.isStable(expr.Y)
	case *ast.UnaryExpr:
		if _, ok := ast.Unparen(expr.X).(*ast.Ident); ok && expr.Op == token.AND {
			return true
		}

		return expr.Op != token.AND && expr.Op != token.ARROW && order.isStable(expr.X)
	case *ast.CallExpr:
		// The result of a function is a value, which operandOrder.go takes in the order of the calls.
		if order.canChangeVariables(expr) {
			return true
		}

		return len(expr.Args) == 1 && order.info.Types[expr.Fun].IsType() && order.isStable(expr.Args[0])
	}

	return false
}

// changeableVariables returns the variables of the function that is visited whose address is taken, or that a function literal
// inside their scope assigns.
func (order *callOrder) changeableVariables() map[types.Object]bool {
	var function *ast.FuncDecl

	for _, node := range order.path {
		if decl, ok := node.(*ast.FuncDecl); ok {
			function = decl
		}
	}

	if order.changeable != nil && order.function == function {
		return order.changeable
	}

	order.function, order.changeable = function, map[types.Object]bool{}

	if function == nil {
		return order.changeable
	}

	variable := func(expr ast.Expr) types.Object {
		if name, ok := ast.Unparen(expr).(*ast.Ident); ok {
			if object, ok := order.info.Uses[name].(*types.Var); ok {
				return object
			}
		}

		return nil
	}

	var visit func(root ast.Node, literal *ast.FuncLit)

	visit = func(root ast.Node, literal *ast.FuncLit) {
		assign := func(targets ...ast.Expr) {
			for _, target := range targets {
				if object := variable(target); object != nil && literal != nil && (object.Pos() < literal.Pos() || object.Pos() >= literal.End()) {
					order.changeable[object] = true
				}
			}
		}

		ast.Inspect(root, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncLit:
				if node != literal {
					visit(node, node)
					return false
				}
			case *ast.AssignStmt:
				assign(node.Lhs...)
			case *ast.IncDecStmt:
				assign(node.X)
			case *ast.RangeStmt:
				assign(node.Key, node.Value)
			case *ast.UnaryExpr:
				if object := variable(node.X); object != nil && node.Op == token.AND {
					order.changeable[object] = true
				}
			case *ast.SelectorExpr:
				// A method with a pointer receiver takes the address of the variable it is called on.
				if object, selection := variable(node.X), order.info.Selections[node]; object != nil && selection != nil && selection.Kind() == types.MethodVal {
					if _, isPointer := object.Type().Underlying().(*types.Pointer); !isPointer {
						order.changeable[object] = true
					}
				}
			}

			return true
		})
	}

	visit(function, nil)

	return order.changeable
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
func pointerWordConversion(deref *ast.StarExpr, info *types.Info, order *callOrder) *ast.CallExpr {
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

	argument := wordOfVariable(outer, info, order)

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
func wordOfVariable(conversion *ast.CallExpr, info *types.Info, order *callOrder) ast.Expr {
	operand := conversion.Args[0]
	word := addressedWord(operand, info)

	if word == nil {
		word = order.argumentOf(operand)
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
