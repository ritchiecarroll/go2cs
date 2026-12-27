// appendElementCasts.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
)

// The element type of an append, in C#. golib's append infers T from the VALUES when the destination is a defined slice
// type: `append<S, T>(S s, params ReadOnlySpan<T>)` learns nothing about T from S, and `append<T>(ISlice, params T[])`
// answers a slice<T>. A value Go converts on the way in renders at C#'s own type, so over
//
//	type Names []Name; type Ints []int; type Flags []Flag; type Strs []string
//
// `append(names, "c")` inferred @string, `append(ints, 1+2)` int and `append(flags, x > 2)` bool: a slice of another type, which
// did not convert back (CS0029). Where the result was a value of its own, `return append(names, "c")` to an `any`, the call built
// and golib's ISlice form stopped the program on the element (InvalidCastException). `append(strs, "")` inferred the UTF-8 span
// (CS9244), and two kinds of value beside each other nothing (CS1503).
// castAppendValues gives such a value the element's type: `append(names, (Name)((@string)"c"))`.
//
// A func literal is such a value where its C# type is not the element's: `append(cleanups, () => default)` over
// `type Cleanups []func() error`, and every literal over `type Chain []Middleware`, whose element is a delegate of its own.
//
// It marks only what C# cannot find: a call whose values bind keeps its text. A call that passes a stack buffer
// (stackAppendHints.go) has T from the buffer, as an unnamed slice has it from its own type. Literals and named constants of a
// numeric element have their cast already (isUntypedNumericConstArg), as have nil, an interface's values and a defined composite's.

// castAppendValues marks the values of an append to a slice of elem that take a cast to elem.
func (v *Visitor) castAppendValues(callExpr *ast.CallExpr, sliceType types.Type, elem types.Type, context *CallExprContext) {
	_, definedSlice := types.Unalias(sliceType).(*types.Named)
	_, typeParamSlice := types.Unalias(sliceType).(*types.TypeParam)
	definedSlice = (definedSlice || typeParamSlice) && packageStackAppendSites[callExpr] == nil
	_, definedElem := types.Unalias(elem).(*types.Named)

	mark := func(i int) {
		if context.castArgToType == nil {
			context.castArgToType = make(map[int]string)
		}

		context.castArgToType[i] = convertToCSTypeName(v.getAliasQualifiedTypeName(elem, false))
	}

	basic, ok := elem.Underlying().(*types.Basic)

	if !ok {
		if !definedSlice {
			return
		}

		signature, funcElem := elem.Underlying().(*types.Signature)
		castsToElem := !definedElem && appendCastsToUnnamed(elem)

		for i := 1; i < len(callExpr.Args); i++ {
			if _, cast := context.castArgToType[i]; cast {
				continue
			}

			// A value of a type defined over the slice's unnamed element, `append(rows, Row{…})` over `type Rows [][]string`.
			_, definedValue := types.Unalias(v.info.TypeOf(callExpr.Args[i])).(*types.Named)

			literal, isLiteral := ast.Unparen(callExpr.Args[i]).(*ast.FuncLit)

			// A variadic literal or declared function has C#'s own delegate type, never golib's Funcꓸꓸꓸ: over
			// `type Filters []func(msg string, args ...any) bool` the ISlice form stopped the program on it.
			if funcElem && signature.Variadic() && v.funcExprNeverRendersNull(callExpr.Args[i]) {
				mark(i)
				continue
			}

			if castsToElem && definedValue || funcElem && isLiteral && (definedElem || !v.funcLitHasItsType(literal)) {
				mark(i)
			}
		}

		return
	}

	for i := 1; i < len(callExpr.Args); i++ {
		arg := callExpr.Args[i]

		if _, cast := context.castArgToType[i]; cast || !v.isUntypedAppendValue(arg) || !definedElem && v.appendValueHasType(arg, basic) {
			continue
		}

		bare := v.appendsBareString(arg)

		// An unnamed []E says T itself, and takes each value that converts to E.
		if !definedSlice && !v.appendValueNeedsCast(arg, basic, definedElem, bare && i > 1) {
			continue
		}

		if _, isLiteral := arg.(*ast.BasicLit); bare && isLiteral {
			context.u8StringArgOK[i] = false
			context.useGoStringArg[i] = true

			if !definedElem {
				continue
			}
		} else if bare && definedElem {
			if context.castArgViaGoString == nil {
				context.castArgViaGoString = make(map[int]bool)
			}

			context.castArgViaGoString[i] = true
		}

		mark(i)
	}
}

// appendCastsToUnnamed reports whether a C# cast converts a value of a type defined over elem to elem. An interface takes an
// adapter where the argument is written, and a func a delegate wrap.
func appendCastsToUnnamed(elem types.Type) bool {
	switch types.Unalias(elem).(type) {
	case *types.Slice, *types.Map, *types.Array, *types.Struct, *types.Chan, *types.Pointer:
		return true
	}

	return false
}

// appendValueNeedsCast reports whether an untyped value appended to an unnamed slice does not convert to its element type where
// T is inferred: a C# string, which a bare string renders as past the first value (the call's params array has no span), to a
// defined string type; an int to an unsigned or a narrow kind, where golib's ISlice form took the ints and threw at run time.
func (v *Visitor) appendValueNeedsCast(expr ast.Expr, basic *types.Basic, definedElem bool, isCSharpString bool) bool {
	switch basic.Kind() {
	case types.Int8, types.Int16, types.Uint8, types.Uint16:
		return true
	case types.Uint, types.Uint32, types.Uint64, types.Uintptr:
		return v.appendsInt32(expr) && !hasNamedUntypedConstLeaf(v.info, expr)
	}

	return definedElem && isCSharpString
}

// appendValueHasType reports whether an untyped value renders at the C# type of the basic kind it is appended to: a double, an
// int, a long past int32, an @string, a bool. A named constant in it makes a number golib's UntypedInt or UntypedFloat.
func (v *Visitor) appendValueHasType(expr ast.Expr, basic *types.Basic) bool {
	info := basic.Info()

	switch {
	case info&types.IsString != 0:
		return !v.appendsBareString(expr)
	case info&types.IsBoolean != 0:
		return true
	case hasNamedUntypedConstLeaf(v.info, expr):
		return false
	}

	switch basic.Kind() {
	case types.Float32, types.Float64:
		return !v.appendsInteger(expr)
	case types.Complex128:
		return true
	case types.Int32:
		literal, isLiteral := ast.Unparen(expr).(*ast.BasicLit)

		return !isLiteral || literal.Kind == token.INT
	case types.Int64:
		return !v.appendsInt32(expr)
	case types.Uint, types.Uint32, types.Uint64, types.Uintptr:
		// A shift casts its left operand where it is written.
		shift, isBinary := ast.Unparen(expr).(*ast.BinaryExpr)

		return !v.appendsInt32(expr) || isBinary && shift.Op == token.SHL
	}

	return false
}

// isUntypedAppendValue reports whether Go converts expr from an untyped constant, or from the untyped bool of a comparison, to
// the element's type.
func (v *Visitor) isUntypedAppendValue(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return true
		case token.LAND, token.LOR:
			return v.isUntypedAppendValue(e.X) && v.isUntypedAppendValue(e.Y)
		}
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			return v.isUntypedAppendValue(e.X)
		}
	}

	return v.isUntypedConstExpr(expr)
}

// funcLitHasItsType reports whether C# finds a func literal's own type from its body: a literal without results has it, and one
// whose every return gives values of the declared types. An untyped constant or nil has another type or none, a concrete value
// is not the interface it is returned as, and a body without a return gives nothing. Where the arms of an interface result
// differ, convFuncLit writes the result type itself.
func (v *Visitor) funcLitHasItsType(literal *ast.FuncLit) bool {
	signature, ok := v.info.TypeOf(literal).(*types.Signature)

	if !ok || signature.Results().Len() == 0 {
		return ok
	}

	results := signature.Results()

	if declaredIsInterface, isEmpty := isInterface(results.At(0).Type()); results.Len() == 1 && declaredIsInterface && !isEmpty {
		if armTypes, _, _ := v.funcLitReturnArmTypes(literal); len(armTypes) > 1 {
			return true
		}
	}

	hasReturn, hasTypes := false, true

	ast.Inspect(literal.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			hasReturn = true
			hasTypes = hasTypes && v.returnHasResultTypes(n, results)
		}

		return hasTypes
	})

	return hasReturn && hasTypes
}

// returnHasResultTypes reports whether a return gives values that render at the C# types of the results. A return without values
// gives the named results.
func (v *Visitor) returnHasResultTypes(statement *ast.ReturnStmt, results *types.Tuple) bool {
	if len(statement.Results) == 0 {
		return true
	}

	if len(statement.Results) != results.Len() {
		return types.Identical(v.info.TypeOf(statement.Results[0]), results)
	}

	for i, result := range statement.Results {
		declared := results.At(i).Type()

		if isPlainBool := types.Identical(declared, types.Typ[types.Bool]); isPlainBool && v.isUntypedConstExpr(result) {
			continue
		} else if !isPlainBool && isComparison(result) {
			// A comparison is a C# bool, whatever bool type go/types gives it.
			return false
		}

		if v.info.Types[result].IsNil() || v.isUntypedConstExpr(result) || !types.Identical(v.info.TypeOf(result), declared) {
			return false
		}

		// A func literal, a method value and a declared function have no C# type of their own inside a tuple.
		if _, isFunc := declared.Underlying().(*types.Signature); isFunc && results.Len() > 1 {
			return false
		}

		if inner, isLiteral := ast.Unparen(result).(*ast.FuncLit); isLiteral && !v.funcLitHasItsType(inner) {
			return false
		}
	}

	return true
}

// isComparison reports whether expr is a comparison, in parentheses or not.
func isComparison(expr ast.Expr) bool {
	binary, isBinary := ast.Unparen(expr).(*ast.BinaryExpr)

	return isBinary && isComparisonOp(binary.Op)
}

// appendsInteger reports whether an untyped constant expression over a floating-point element renders as a C# integer: a
// quotient, a remainder, a shift or bits of integers, which keep Go's integer arithmetic, a rune, and a sum, a difference or a
// product of those alone. An integer literal beside any of them renders as a double, which makes the whole one.
func (v *Visitor) appendsInteger(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return e.Kind == token.CHAR
	case *ast.UnaryExpr:
		return v.appendsInteger(e.X)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.MUL:
			return v.appendsInteger(e.X) && v.appendsInteger(e.Y)
		}

		// A shift past int32 is folded to a double.
		return isUntypedInteger(v.info.TypeOf(e.X)) && isUntypedInteger(v.info.TypeOf(e.Y)) && (e.Op != token.SHL || v.appendsInt32(expr))
	}

	return false
}

// isUntypedInteger reports whether t is the type of an untyped integer or rune constant.
func isUntypedInteger(t types.Type) bool {
	basic, ok := t.(*types.Basic)

	return ok && basic.Info()&types.IsUntyped != 0 && basic.Info()&types.IsInteger != 0
}

// appendsBareString reports whether an untyped string constant renders with no @string in it: the empty literal, which the
// literal pre-pass leaves, any literal in parentheses, and a concatenation of literals. A named constant is an @string.
func (v *Visitor) appendsBareString(expr ast.Expr) bool {
	value := v.info.Types[expr].Value

	if value == nil || value.Kind() != constant.String {
		return false
	}

	if _, isLiteral := expr.(*ast.BasicLit); isLiteral {
		return constant.StringVal(value) == ""
	}

	return !hasNamedUntypedConstLeaf(v.info, expr)
}

// appendsInt32 reports whether an integer constant has a value C# types as int.
func (v *Visitor) appendsInt32(expr ast.Expr) bool {
	value := v.info.Types[expr].Value

	if value == nil {
		return false
	}

	number, exact := constant.Int64Val(constant.ToInt(value))

	return exact && number >= math.MinInt32 && number <= math.MaxInt32
}
