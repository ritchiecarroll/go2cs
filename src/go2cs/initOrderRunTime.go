// initOrderRunTime.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// This file answers one question for collectMovedInitVars: does Go give a package variable its value while the program
// starts, in the variable's place in the initialization order, or has the linker laid the value out before?
//
// It matters once an initializer that runs something has been relocated. Every field initializer then runs before it,
// also one that Go runs later, and the relocated one can read that variable on a way that Go's order does not follow, a
// method behind an interface:
//
//	var banner = title(codecs["plain"]) // encode: if spaces == nil { return s }
//	var spaces = regexp.MustCompile(`\s+`)
//
// Go prints the text as it was, because spaces is still nil. So spaces has to move along. A value that the linker lays
// out must not: in Go, every initializer finds it set.
//
// The rules are those of the Go compiler (cmd/compile/internal/staticinit, StaticAssign). A composite literal is laid
// out with the parts that are constant, and its other parts are assigned in the variable's place. The C# text has one
// assignment for both, so such a variable keeps the place that it has by the other rules.

// initParts is what an initializer's value is made of.
type initParts struct {
	linked  bool // a part other than zero that the linker lays out
	runTime bool // a part that is computed while the program starts
}

func (p initParts) and(other initParts) initParts {
	return initParts{p.linked || other.linked, p.runTime || other.runTime}
}

// initPartsOf reads the parts of expr, assigned to a variable, field or element of type target.
func initPartsOf(info *types.Info, expr ast.Expr, target types.Type) initParts {
	expr = ast.Unparen(expr)
	fact := info.Types[expr]

	if fact.IsNil() {
		return initParts{}
	}

	if target != nil && fact.Type != nil && types.IsInterface(target) && !types.IsInterface(fact.Type) {
		// An interface's type word is laid out, and its data word points to the value.
		return initParts{linked: true}.and(initPartsOf(info, expr, nil))
	}

	if fact.Value != nil {
		return initParts{linked: !isZeroConstant(fact.Value)}
	}

	switch node := expr.(type) {
	case *ast.FuncLit:
		return initParts{linked: true} // at package level a literal captures nothing
	case *ast.Ident:
		if _, isFunc := info.Uses[node].(*types.Func); isFunc {
			return initParts{linked: true}
		}
	case *ast.SelectorExpr:
		if _, isFunc := info.Uses[node.Sel].(*types.Func); isFunc {
			if selection := info.Selections[node]; selection == nil || selection.Kind() == types.MethodExpr {
				return initParts{linked: true}
			}
		}
	case *ast.IndexExpr:
		if _, isFunc := fact.Type.(*types.Signature); isFunc && info.Types[node.Index].IsType() {
			return initParts{linked: true} // an instantiated function
		}
	case *ast.IndexListExpr:
		return initParts{linked: true}
	case *ast.UnaryExpr:
		if node.Op == token.AND {
			if literal, ok := ast.Unparen(node.X).(*ast.CompositeLit); ok {
				return initParts{linked: true}.and(compositeParts(info, literal, info.TypeOf(literal)))
			}

			return initParts{linked: hasLinkedAddress(info, node.X), runTime: !hasLinkedAddress(info, node.X)}
		}
	case *ast.CompositeLit:
		if pointer, ok := types.Unalias(fact.Type).Underlying().(*types.Pointer); ok {
			return initParts{linked: true}.and(compositeParts(info, node, pointer.Elem())) // the & that a list leaves out
		}

		return compositeParts(info, node, fact.Type)
	case *ast.CallExpr:
		return callParts(info, node, fact.Type)
	}

	return initParts{runTime: true}
}

func compositeParts(info *types.Info, literal *ast.CompositeLit, literalType types.Type) initParts {
	parts := initParts{}
	value := func(element ast.Expr) ast.Expr {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			return pair.Value
		}

		return element
	}

	switch under := literalType.Underlying().(type) {
	case *types.Struct:
		for i, element := range literal.Elts {
			var field types.Type

			if pair, ok := element.(*ast.KeyValueExpr); ok {
				if name, ok := pair.Key.(*ast.Ident); ok && info.Uses[name] != nil {
					field = info.Uses[name].Type()
				}
			} else if i < under.NumFields() {
				field = under.Field(i).Type()
			}

			parts = parts.and(initPartsOf(info, value(element), field))
		}
	case *types.Array:
		for _, element := range literal.Elts {
			parts = parts.and(initPartsOf(info, value(element), under.Elem()))
		}
	case *types.Slice:
		parts.linked = true // the slice itself, also an empty one

		for _, element := range literal.Elts {
			parts = parts.and(initPartsOf(info, value(element), under.Elem()))
		}
	default:
		parts.runTime = true // a map, also an empty one
	}

	return parts
}

func callParts(info *types.Info, call *ast.CallExpr, result types.Type) initParts {
	if info.Types[ast.Unparen(call.Fun)].IsType() && len(call.Args) == 1 {
		argument := info.Types[call.Args[0]]

		if argument.Value != nil && argument.Value.Kind() == constant.String {
			if slice, ok := result.Underlying().(*types.Slice); ok && isByteOrRuneSlice(slice) {
				return initParts{linked: true}
			}
		}

		if argument.IsNil() || types.IsInterface(result) || types.Identical(argument.Type.Underlying(), result.Underlying()) {
			return initPartsOf(info, call.Args[0], result)
		}

		return initParts{runTime: true}
	}

	// The compiler takes the body of errors.New, a composite literal, in place of the call. It does so with any function
	// that is one short return statement; those calls keep the place that the order of what can be observed gives them.
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && orderInvisibleCall(info, call) {
		if callee, ok := info.Uses[selector.Sel].(*types.Func); ok && callee.FullName() == "errors.New" {
			return initParts{linked: true}
		}
	}

	return initParts{runTime: true}
}

// hasLinkedAddress reports whether the address of expr is fixed when the program is linked: a package variable or a field
// of one. So is that of an array's element at a constant index, but the C# pointer to one needs the array, which a
// relocated variable does not have yet.
func hasLinkedAddress(info *types.Info, expr ast.Expr) bool {
	switch node := ast.Unparen(expr).(type) {
	case *ast.Ident:
		variable, ok := info.Uses[node].(*types.Var)
		return ok && !variable.IsField()
	case *ast.SelectorExpr:
		selection := info.Selections[node]

		if selection == nil {
			_, ok := info.Uses[node.Sel].(*types.Var) // another package's variable
			return ok
		}

		return !selection.Indirect() && hasLinkedAddress(info, node.X)
	}

	return false
}

func isZeroConstant(value constant.Value) bool {
	switch value.Kind() {
	case constant.Bool:
		return !constant.BoolVal(value)
	case constant.String:
		return constant.StringVal(value) == ""
	}

	return constant.Sign(value) == 0
}

// writeMovedVarDecl writes the declaration of a relocated var, without the value that its init method gives it.
//
// An initializer that runs before that method may read the var on a way that Go's order does not follow (a method behind
// an interface), and finds the zero value in Go. For an array, or a struct with one in it, C#'s default is not that: it
// has no storage and length 0, so `copy(scratch[:], "ab")` copied nothing. Such a var is declared with its zero value, as
// one without an initializer is. The standard library keeps its text: its initializers run from the class's static
// constructor, and their order is not kept beyond what they read by name.
func (v *Visitor) writeMovedVarDecl(ident *ast.Ident, access, csTypeName, csIDName string, varType types.Type) {
	zero := ""

	if packageEmitsInitChain {
		if construction, constructed := strings.CutPrefix(v.zeroValueInitializer(varType), "new("); constructed {
			zero = fmt.Sprintf("new %s(%s", csTypeName, construction)
		}
	}

	if v.isAddressedGlobal(ident) {
		v.writeAddressedGlobalDecl(access, csTypeName, csIDName, zero, isInherentlyHeapAllocatedType(varType))
	} else if zero != "" {
		v.writeOutput("%s static %s %s = %s;", access, csTypeName, csIDName, zero)
	} else {
		v.writeOutput("%s static %s %s;", access, csTypeName, csIDName)
	}
}
