// headerValueStore.go - Gbtc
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
	"slices"
)

// A SLICE OR STRING STORED INTO A HEADER THE PROGRAM BUILT
//
// golib reads `*(*[]byte)(unsafe.Pointer(&h))`, h a header struct of the program's own, through a box that follows h and
// builds the slice h's words name (HeaderValueBox). A slice stored through that pointer stays with it: h keeps its words,
// where Go replaces them. So the conversion warns (GO2CS2029) at the store, and where the pointer goes on to code that
// may store through it: an argument, a result, a field, an element, a channel, an interface or a package variable. A
// header whose address goes on as an unsafe.Pointer or as a pointer to the header is warned about only when a function of
// the same package that takes it stores through it, since such a pointer is mostly read. The function may be a literal, a
// method value, or the value of a variable of the file. A header that is a view of a slice or string variable commits the
// store, so a pointer whose header is not seen is not warned about.
//
// An INTERFACE read out of a header, `*(*any)(unsafe.Pointer(&h))` (golib's InterfaceValueBox), is the same: it follows h,
// and one stored through a pointer kept in a variable is warned about. The direct store, `*(*any)(unsafe.Pointer(&h)) = v`,
// is written to the header (interfaceIntoHeader).

// interfaceIntoHeader renders the assignment target `*(*I)(unsafe.Pointer(&h))`, I an interface and h an interface header
// the program built, through golib's InterfaceSlot, which writes the words of the interface it is given to h.
func (v *Visitor) interfaceIntoHeader(star *ast.StarExpr) (string, bool) {
	if !v.storesIntoHeader(star) {
		return "", false
	}

	return fmt.Sprintf("%s.Into(%s).Value", headerStoreClass, v.convExpr(star.X, nil)), true
}

func (v *Visitor) storesIntoHeader(star *ast.StarExpr) bool {
	cast, isCast := ast.Unparen(star.X).(*ast.CallExpr)

	if !isCast || len(cast.Args) != 1 || !v.callExprIsTypeConversion(cast) || !types.IsInterface(v.info.TypeOf(star)) {
		return false
	}

	addressed, variables := newPointerFlow(cast, v.info).origin(cast)

	return len(addressed) == 1 && len(variables) == 0 && isInterfaceHeaderStruct(v.info.TypeOf(addressed[0]))
}

// pointerFlow follows a pointer expression back, through conversions and variables, to what it is the address of. It
// knows the values given to variables within one node: a file, or a function's declaration.
type pointerFlow struct {
	info     *types.Info
	assigned map[types.Object][]ast.Expr
}

func newPointerFlow(node ast.Node, info *types.Info) *pointerFlow {
	flow := &pointerFlow{info: info, assigned: map[types.Object][]ast.Expr{}}

	add := func(name ast.Expr, value ast.Expr) {
		if ident, isIdent := ast.Unparen(name).(*ast.Ident); isIdent {
			if obj := info.ObjectOf(ident); obj != nil {
				flow.assigned[obj] = append(flow.assigned[obj], value)
			}
		}
	}

	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) == len(node.Rhs) {
				for i := range node.Lhs {
					add(node.Lhs[i], node.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if len(node.Names) == len(node.Values) {
				for i := range node.Names {
					add(node.Names[i], node.Values[i])
				}
			}
		}

		return true
	})

	return flow
}

// origin answers the expressions whose address pointer may be, one for each address a variable it is a value of was given,
// and those variables.
func (f *pointerFlow) origin(pointer ast.Expr) (addressed []ast.Expr, variables []types.Object) {
	var follow func(pointer ast.Expr)

	follow = func(pointer ast.Expr) {
		switch pointer := ast.Unparen(pointer).(type) {
		case *ast.UnaryExpr:
			if pointer.Op == token.AND {
				addressed = append(addressed, ast.Unparen(pointer.X))
			}
		case *ast.CallExpr:
			if len(pointer.Args) != 1 {
				return
			}

			if fun := f.info.Types[pointer.Fun]; fun.IsType() {
				follow(pointer.Args[0])
			} else if fun.IsBuiltin() && types.ExprString(pointer.Fun) == "new" {
				addressed = append(addressed, pointer.Args[0])
			}
		case *ast.Ident:
			obj := f.info.ObjectOf(pointer)

			if obj == nil || slices.Contains(variables, obj) {
				return
			}

			variables = append(variables, obj)

			for _, value := range f.assigned[obj] {
				follow(value)
			}
		}
	}

	follow(pointer)

	return addressed, variables
}

// headerValuePointee answers T where t is a *T and T a slice, a string or an interface, and nil otherwise.
func headerValuePointee(t types.Type) types.Type {
	if t == nil {
		return nil
	}

	if ptr, isPointer := t.Underlying().(*types.Pointer); isPointer && isHeaderValue(ptr.Elem()) {
		return ptr.Elem()
	}

	return nil
}

// headerValueStores calls visit for each pointer in node that a slice or a string of type value is stored through, with
// the target stored to, or that may be stored through where it goes, with a nil target.
func (f *pointerFlow) headerValueStores(node ast.Node, visit func(pointer ast.Expr, value types.Type, target ast.Expr)) {
	stored := func(targets ...ast.Expr) {
		for _, target := range targets {
			if target == nil {
				continue
			}

			if star, isStar := ast.Unparen(target).(*ast.StarExpr); isStar && isHeaderValue(f.info.TypeOf(star)) {
				visit(star.X, f.info.TypeOf(star), target)
			}
		}
	}

	passed := func(pointers ...ast.Expr) {
		for _, pointer := range pointers {
			if value := headerValuePointee(f.info.TypeOf(pointer)); value != nil {
				visit(pointer, value, nil)
			}
		}
	}

	results := map[types.Object]bool{}

	// A value given to a variable is followed through the variable, unless the variable is an interface, a result of the
	// function, or the package's, which another file may use.
	given := func(target ast.Expr, value ast.Expr) {
		if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent {
			variable, isVariable := f.info.ObjectOf(ident).(*types.Var)

			if !isVariable || !types.IsInterface(variable.Type()) && !results[variable] && variable.Parent() != variable.Pkg().Scope() {
				return
			}
		}

		passed(value)
	}

	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncType:
			if node.Results != nil {
				for _, field := range node.Results.List {
					for _, name := range field.Names {
						results[f.info.Defs[name]] = true
					}
				}
			}
		case *ast.AssignStmt:
			stored(node.Lhs...)

			if len(node.Lhs) == len(node.Rhs) {
				for i := range node.Lhs {
					given(node.Lhs[i], node.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if len(node.Names) == len(node.Values) {
				for i := range node.Names {
					given(node.Names[i], node.Values[i])
				}
			}
		case *ast.RangeStmt:
			stored(node.Key, node.Value)
		case *ast.ReturnStmt:
			passed(node.Results...)
		case *ast.SendStmt:
			passed(node.Value)
		case *ast.CompositeLit:
			for _, element := range node.Elts {
				if pair, isPair := element.(*ast.KeyValueExpr); isPair {
					element = pair.Value
				}

				passed(element)
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				passed(node.X)
			}
		case *ast.CallExpr:
			fun := f.info.Types[node.Fun]

			if !fun.IsType() || types.IsInterface(fun.Type) {
				passed(node.Args...)
			}
		case *ast.SelectorExpr:
			if f.pointerReceiver(node) != nil {
				passed(node.X)
			}
		}

		return true
	})
}

// pointerReceiver answers the receiver of the method selector names, where it is declared on a pointer.
func (f *pointerFlow) pointerReceiver(selector *ast.SelectorExpr) *types.Var {
	method, isFunc := f.info.Uses[selector.Sel].(*types.Func)

	if !isFunc {
		return nil
	}

	receiver := method.Origin().Signature().Recv()

	if receiver == nil {
		return nil
	}

	if _, isPointer := receiver.Type().Underlying().(*types.Pointer); !isPointer {
		return nil
	}

	return receiver
}

// calledFunction is a function whose body is in the package being converted: a declared one or a literal.
type calledFunction struct {
	node       ast.Node
	body       *ast.BlockStmt
	parameters []*types.Var
}

func declaredFunction(function *types.Func, info *types.Info) (called calledFunction, ok bool) {
	function = function.Origin()
	declaration := fieldAccessFuncDecl(function, info)

	if declaration == nil || declaration.Body == nil {
		return calledFunction{}, false
	}

	return calledFunction{declaration, declaration.Body, parametersOf(function.Signature())}, true
}

func parametersOf(signature *types.Signature) (parameters []*types.Var) {
	for i := range signature.Params().Len() {
		parameters = append(parameters, signature.Params().At(i))
	}

	return parameters
}

// functionsOf answers the functions fun may name: a declared function or method, a function literal, or the ones a variable
// was given.
func (f *pointerFlow) functionsOf(fun ast.Expr, variables []types.Object) (functions []calledFunction) {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return f.functionsOf(fun.X, variables)
	case *ast.IndexListExpr:
		return f.functionsOf(fun.X, variables)
	case *ast.FuncLit:
		if signature, isSignature := f.info.TypeOf(fun).(*types.Signature); isSignature {
			return []calledFunction{{fun, fun.Body, parametersOf(signature)}}
		}
	case *ast.Ident:
		switch object := f.info.ObjectOf(fun).(type) {
		case *types.Func:
			if called, ok := declaredFunction(object, f.info); ok {
				return []calledFunction{called}
			}
		case *types.Var:
			if slices.Contains(variables, types.Object(object)) {
				return nil
			}

			for _, value := range f.assigned[object] {
				functions = append(functions, f.functionsOf(value, append(slices.Clone(variables), object))...)
			}
		}
	case *ast.SelectorExpr:
		if method, isFunc := f.info.Uses[fun.Sel].(*types.Func); isFunc {
			if called, ok := declaredFunction(method, f.info); ok {
				// `(*header).set(&h, v)` names the receiver first.
				if selection := f.info.Selections[fun]; selection != nil && selection.Kind() == types.MethodExpr {
					called.parameters = append([]*types.Var{method.Origin().Signature().Recv()}, called.parameters...)
				}

				return []calledFunction{called}
			}
		}
	}

	return functions
}

// headerArguments calls visit for each argument in node, and each receiver a method takes the address of, that a function
// of the package being converted stores a slice or a string through, as an unsafe.Pointer or a pointer to another type.
// of answers whether an argument is one to ask about. seen holds the functions being asked, so recursion ends.
func (f *pointerFlow) headerArguments(node ast.Node, seen []ast.Node, of func(argument ast.Expr) bool, visit func(argument ast.Expr, value types.Type)) {
	ask := func(argument ast.Expr, called calledFunction, parameter *types.Var) {
		if headerValuePointee(parameter.Type()) != nil || slices.Contains(seen, called.node) || !of(argument) {
			return
		}

		flow := newPointerFlow(called.node, f.info)
		ofParameter := func(pointer ast.Expr) bool {
			_, variables := flow.origin(pointer)
			return slices.Contains(variables, types.Object(parameter))
		}

		flow.headerValueStores(called.body, func(pointer ast.Expr, value types.Type, _ ast.Expr) {
			if ofParameter(pointer) {
				visit(argument, value)
			}
		})

		flow.headerArguments(called.body, append(slices.Clone(seen), called.node), ofParameter, func(_ ast.Expr, value types.Type) {
			visit(argument, value)
		})
	}

	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			for _, called := range f.functionsOf(node.Fun, nil) {
				for i := range min(len(node.Args), len(called.parameters)) {
					ask(node.Args[i], called, called.parameters[i])
				}
			}
		case *ast.SelectorExpr:
			// A method's receiver, called here or bound to a value.
			receiver := f.pointerReceiver(node)

			if selection := f.info.Selections[node]; receiver == nil || selection == nil || selection.Kind() != types.MethodVal {
				return true
			}

			argument := node.X

			if _, isPointer := f.info.TypeOf(argument).Underlying().(*types.Pointer); !isPointer {
				argument = &ast.UnaryExpr{OpPos: argument.Pos(), Op: token.AND, X: argument}
			}

			for _, called := range f.functionsOf(node, nil) {
				ask(argument, called, receiver)
			}
		}

		return true
	})
}

// reportLostHeaderValueStores warns (GO2CS2029) at each place in file where a slice or a string is stored through a pointer
// converted from the address of a header the program built, and where such a pointer goes on to code that may store
// through it.
func (v *Visitor) reportLostHeaderValueStores(file *ast.File) {
	flow := newPointerFlow(file, v.info)

	headerOf := func(pointer ast.Expr, value types.Type) ast.Expr {
		addressed, _ := flow.origin(pointer)

		for _, header := range addressed {
			if isHeaderMemoryOf(v.info.TypeOf(header), value) {
				return header
			}
		}

		return nil
	}

	warn := func(position ast.Expr, what string, header ast.Expr) {
		reportWarningDiagnostic(v.fset.Position(position.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
			"a store %s does not reach the header it points to, %s: the converted pointer reads the slice, string or interface the "+
				"header's words name, and keeps one stored through it to itself. Store the header's own fields instead. A read, and "+
				"a store to an element, are not affected", what, types.ExprString(header)))
	}

	flow.headerValueStores(file, func(pointer ast.Expr, value types.Type, target ast.Expr) {
		if header := headerOf(pointer, value); header == nil {
			return
		} else if star, isStar := ast.Unparen(target).(*ast.StarExpr); isStar && v.storesIntoHeader(star) {
			return
		} else if target != nil {
			warn(target, "to "+types.ExprString(target), header)
		} else {
			warn(pointer, "through "+types.ExprString(pointer), header)
		}
	})

	anySlice, anyFace := types.NewSlice(types.Typ[types.Byte]), types.Universe.Lookup("any").Type()
	warned := map[ast.Expr]bool{}

	flow.headerArguments(file, nil, func(argument ast.Expr) bool {
		return headerOf(argument, anySlice) != nil || headerOf(argument, anyFace) != nil
	}, func(argument ast.Expr, value types.Type) {
		if header := headerOf(argument, value); header != nil && !warned[argument] {
			warned[argument] = true
			warn(argument, "through "+types.ExprString(argument), header)
		}
	})
}

// isHeaderValue reports whether t is a type golib builds from a header's words: a slice, a string or an interface.
func isHeaderValue(t types.Type) bool {
	if t == nil {
		return false
	}

	if types.IsInterface(t) {
		_, isTypeParam := types.Unalias(t).(*types.TypeParam)
		return !isTypeParam
	}

	if _, isSlice := t.Underlying().(*types.Slice); isSlice {
		return true
	}

	basic, isBasic := t.Underlying().(*types.Basic)

	return isBasic && basic.Kind() == types.String
}

// isHeaderMemoryOf reports whether golib reads a slice or string of type value out of a header of type t (HeaderValues):
// a uintptr, an unsafe.Pointer or a pointer and one or two integers of a word; a string and an integer, for a slice only;
// or an array of uintptr. An interface is read out of the two words of isInterfaceHeaderStruct.
func isHeaderMemoryOf(t types.Type, value types.Type) bool {
	if t == nil {
		return false
	}

	if types.IsInterface(value) {
		return isInterfaceHeaderStruct(t)
	}

	isWord := func(t types.Type, kinds ...types.BasicKind) bool {
		basic, isBasic := types.Unalias(t).(*types.Basic)

		return isBasic && slices.Contains(kinds, basic.Kind())
	}

	if array, isArray := t.Underlying().(*types.Array); isArray {
		return isWord(array.Elem(), types.Uintptr)
	}

	st, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || st.NumFields() < 2 || st.NumFields() > 3 {
		return false
	}

	for i := 1; i < st.NumFields(); i++ {
		if !isWord(st.Field(i).Type(), types.Int, types.Uint, types.Uintptr, types.Int64, types.Uint64) {
			return false
		}
	}

	first := types.Unalias(st.Field(0).Type())

	if isWord(first, types.String) {
		_, isSlice := value.Underlying().(*types.Slice)

		return isSlice && st.NumFields() == 2
	}

	_, isPointer := first.(*types.Pointer)

	return isPointer || isWord(first, types.UnsafePointer, types.Uintptr)
}
