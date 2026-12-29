// constStepOutOfReach.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Go computes a constant expression exactly, whatever the size of its steps, and C# computes the operators that the
// converter writes in `int`, `long`, `double` or golib's UntypedInt. A step that none of them computes gives another value:
// `v + (big << 37)` past 64 bits, `v * MyF(3.0 << 31)`, `x / (n + 1<<64 - 1)`. An expression with such a step is written as
// Go's value, with its source beside it. One whose steps C# computes keeps its operators.

package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strings"
)

// constStepKind is what C# computes a step of a constant expression in.
type constStepKind int

const (
	constStepInteger constStepKind = iota
	constStepReal
	constStepTyped
	constStepOutOfReach
)

// foldedStepOutOfReach is the value of a constant expression of a type, where one of its steps is out of the reach of C#
// (constStepOf), and "" for every other expression. The outermost expression answers for its operands.
func (v *Visitor) foldedStepOutOfReach(expr ast.Expr) string {
	tv := v.info.Types[expr]

	if tv.Value == nil || tv.Type == nil {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsUntyped != 0 || basic.Info()&types.IsNumeric == 0 {
		return ""
	}

	isInteger, isComplex := basic.Info()&types.IsInteger != 0, basic.Info()&types.IsComplex != 0

	switch e := expr.(type) {
	case *ast.CallExpr:
		if !v.isConversionBetweenRealAndComplex(e) && !(isInteger && v.isComplexPart(e)) {
			return ""
		}
	case *ast.UnaryExpr, *ast.BinaryExpr:
		// golib's UntypedFloat has no conversion to uintptr
		if !v.isStepOutOfReach(expr, isInteger, isComplex) && !(basic.Kind() == types.Uintptr && v.constStepOf(expr) == constStepReal) {
			return ""
		}
	case *ast.Ident, *ast.SelectorExpr:
		// golib's UntypedFloat converts to every integer type but uintptr: `const page = 4e3; addr + page`.
		declared, ok := v.namedConstRefType(expr).(*types.Basic)

		if !ok || !isInteger || declared.Kind() != types.UntypedFloat {
			return ""
		}

		// its double is another whole number: `const k = 1<<62 + 1.0`
		if _, exact := constant.Float64Val(tv.Value); !exact {
			return "(" + v.foldedIntegerConst(expr, tv, basic) + ")"
		}

		if basic.Kind() != types.Uintptr {
			return ""
		}

		return "(nuint)" + v.convExprCore(expr, nil)
	default:
		return ""
	}

	switch {
	case isInteger:
		return v.foldedIntegerConst(expr, tv, basic)
	case isComplex:
		return v.foldedComplexConst(expr, tv, basic.Kind() == types.Complex64)
	}

	isFloat32 := basic.Kind() == types.Float32
	text := exactFloatText(tv.Value, "", isFloat32) + realLiteralSuffix(isFloat32)

	if v.constConversionArgs[expr] {
		return v.conversionOperand(expr, text)
	}

	return v.typedFloatConstFold(tv.Type, fmt.Sprintf("/* %s */ %s", strings.TrimSpace(v.getPrintedNode(expr)), text))
}

// isStepOutOfReach reports whether foldedStepOutOfReach takes an operator expression. One of integer literals alone is written as
// its value by overflowingConstLiteral and floatContextConstLiteral, where it needs to be. In a complex type an operand below zero
// gives a product that is zero a sign, `-2 * (small / big)`, and `+` has no operator on golib's complex64.
func (v *Visitor) isStepOutOfReach(expr ast.Expr, isInteger, isComplex bool) bool {
	unary, isUnary := expr.(*ast.UnaryExpr)

	zeroWithSign := isComplex && v.complexConstIsZero(expr) && v.hasConstStepBelowZero(expr)

	if constExprIsIntLiteralArithmetic(expr) {
		return zeroWithSign && !isSignedLiteral(expr) || !isInteger && (isComplex || isUnary && unary.Op == token.XOR) && (v.literalStepPastInt64(expr) || !fitsInt64(v.info.Types[expr].Value))
	}

	plusOfComplex64 := isComplex && isUnary && unary.Op == token.ADD && v.info.TypeOf(expr).Underlying().(*types.Basic).Kind() == types.Complex64

	// `-huge` is written as its value by convUnaryExpr, and a literal keeps its sign
	if isUnary && !isInteger && (v.signedBigConstLiteral(unary) != "" || isSignedLiteral(expr) && !plusOfComplex64) {
		return false
	}

	if plusOfComplex64 || zeroWithSign || isComplex && v.stepsRoundInComplexSlot(expr) {
		return true
	}

	return v.constStepOf(expr) == constStepOutOfReach || !isInteger && v.literalStepPastInt64(expr) || isInteger && v.containsComplexPart(expr)
}

// stepsRoundInComplexSlot reports whether the steps of a real constant in a complex slot, `-(0.1 * 0.1)`, give C# another value than
// Go's, which rounds once. The folds of the float constants go by the type and do not take it. In a complex64 the steps
// of a constant that has a name are not modelled.
func (v *Visitor) stepsRoundInComplexSlot(expr ast.Expr) bool {
	operand := ast.Unparen(expr)

	if unary, ok := operand.(*ast.UnaryExpr); ok {
		operand = ast.Unparen(unary.X)
	}

	tv := v.info.Types[expr]

	if _, isComputed := operand.(*ast.BinaryExpr); !isComputed || containsLiteralOf(expr, token.IMAG) || v.constStepOf(expr) != constStepReal || constant.Sign(constant.Imag(tv.Value)) != 0 {
		return false
	}

	isComplex64 := tv.Type.Underlying().(*types.Basic).Kind() == types.Complex64
	stepped, ok := 0.0, false

	if isLiteralConst(expr, true) {
		stepped, ok = v.steppedLiteralValue(expr, isComplex64)
	} else if !isComplex64 {
		stepped, ok = v.steppedEmittedValue(expr)
	}

	return !ok || math.Float64bits(stepped) != math.Float64bits(roundedConstFloat(constant.Real(tv.Value), isComplex64))
}

// isConversionBetweenRealAndComplex reports whether a constant is converted from a complex type to a real one or back,
// `complex128(uint8(9))`. Go has that conversion for constants alone.
func (v *Visitor) isConversionBetweenRealAndComplex(callExpr *ast.CallExpr) bool {
	if len(callExpr.Args) != 1 || !v.info.Types[callExpr.Fun].IsType() {
		return false
	}

	operand, ok := v.info.TypeOf(callExpr.Args[0]).Underlying().(*types.Basic)

	return ok && operand.Info()&types.IsUntyped == 0 && isComplexType(operand) != isComplexType(v.info.TypeOf(callExpr))
}

// isComplexPart reports whether a call is one of the builtins real and imag.
func (v *Visitor) isComplexPart(callExpr *ast.CallExpr) bool {
	callee, ok := ast.Unparen(callExpr.Fun).(*ast.Ident)

	if !ok || callee.Name != "real" && callee.Name != "imag" {
		return false
	}

	_, isBuiltin := v.info.ObjectOf(callee).(*types.Builtin)

	return isBuiltin
}

// containsComplexPart reports whether a constant expression has real or imag in it, outside any other call.
func (v *Visitor) containsComplexPart(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			found = found || v.isComplexPart(call)
			return false
		}

		return !found
	})

	return found
}

// foldedComplexConst is the value of a constant expression of a complex type, cast to it unless a conversion stands around it.
func (v *Visitor) foldedComplexConst(expr ast.Expr, tv types.TypeAndValue, isComplex64 bool) string {
	text, ok := exactComplexConstString(tv.Value, isComplex64)

	if !ok {
		return ""
	}

	if constant.Sign(constant.Imag(tv.Value)) == 0 {
		text = exactFloatText(constant.Real(tv.Value), "", isComplex64) + realLiteralSuffix(isComplex64)
	}

	if v.constConversionArgs[expr] {
		return v.conversionOperand(expr, text)
	}

	text = fmt.Sprintf("/* %s */ %s", strings.TrimSpace(v.getPrintedNode(expr)), text)

	return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), text)
}

// conversionOperand is a folded constant as the operand of a conversion, with its source beside it. C# reads `(MyF)-0.5F` as a
// subtraction (CS0075).
func (v *Visitor) conversionOperand(expr ast.Expr, text string) string {
	if text[0] == '-' {
		text = "(" + text + ")"
	}

	return fmt.Sprintf("/* %s */ %s", strings.TrimSpace(v.getPrintedNode(expr)), text)
}

// constStepOf reports what C# computes the constant expression expr in. Out of its reach are an operand and a result of integer
// arithmetic that no 64-bit type holds, and an operator on whole numbers whose operand C# has as a real one: a shift, `%`, a
// bitwise operator or `^` of a float literal, a named float constant, `real(c)` or `max(2, 1.0)`.
func (v *Visitor) constStepOf(expr ast.Expr) constStepKind {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		if e.Kind == token.INT || e.Kind == token.CHAR {
			return constStepInteger
		}

		return constStepReal
	case *ast.Ident, *ast.SelectorExpr:
		declared, ok := v.namedConstRefType(e).(*types.Basic)

		switch {
		case !ok || declared.Info()&types.IsUntyped == 0:
			return constStepTyped
		case declared.Info()&types.IsInteger != 0:
			return constStepInteger
		}

		// the double of a whole number like `1<<62 + 3.0` is another one
		value := constant.ToInt(v.info.Types[e].Value)

		if _, exact := constant.Float64Val(value); value.Kind() == constant.Int && !exact {
			return constStepOutOfReach
		}

		return constStepReal
	case *ast.CallExpr:
		if !v.containsMinMaxCall(e) {
			if v.isComplexPart(e) || v.isComplexKindConst(e) {
				return constStepReal
			}

			return constStepTyped
		}

		if v.info.Types[e.Fun].IsType() {
			return constStepTyped
		}

		return constStepReal
	case *ast.UnaryExpr:
		operand := v.constStepOf(e.X)

		if operand == constStepReal && e.Op == token.XOR {
			return constStepOutOfReach
		}

		return v.constStepWithin(e, operand, v.constStepWithin(e.X, operand, operand))
	case *ast.BinaryExpr:
		left := v.constStepOf(e.X)

		if e.Op == token.SHL || e.Op == token.SHR {
			if v.isComplexKindConst(e.Y) && !v.complexShiftCounts[ast.Unparen(e.Y)] || v.constStepOf(e.Y) == constStepOutOfReach {
				return constStepOutOfReach
			}

			// a character is a rune, of 32 bits, and so is a shift of it
			if v.constValueExceeds(e.Y, 31) && containsLiteralOf(e.X, token.CHAR) {
				return constStepOutOfReach
			}

			if left == constStepReal {
				// `3.0 << n` is written `3 << n`, in int
				if _, whole := v.floatLiteralShiftOperand(e.X); !whole || v.constValueExceeds(e, math.MaxInt32) {
					return constStepOutOfReach
				}

				return constStepInteger
			}

			return v.constStepWithin(e, left, v.constStepWithin(e.X, left, left))
		}

		right := v.constStepOf(e.Y)

		if left == constStepOutOfReach || right == constStepOutOfReach {
			return constStepOutOfReach
		}

		if left == constStepReal || right == constStepReal {
			switch e.Op {
			case token.ADD, token.SUB, token.MUL, token.QUO:
				return constStepReal
			}

			return constStepOutOfReach
		}

		result := left

		if right == constStepTyped {
			result = right
		}

		return v.constStepWithin(e, result, v.constStepWithin(e.X, left, v.constStepWithin(e.Y, right, result)))
	}

	return constStepTyped
}

// containsLiteralOf reports whether an expression has a literal of a kind in it, `'a' << n`.
func containsLiteralOf(expr ast.Expr, kind token.Token) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		literal, ok := n.(*ast.BasicLit)
		found = found || ok && literal.Kind == kind

		return !found
	})

	return found
}

// constStepWithin answers otherwise for a step that is no integer, or whose value a 64-bit type holds. The value of an operator
// expression in a real slot is rounded already, so one at the end of int64 may stand for one past it: `^(255 + 1<<63)`.
func (v *Visitor) constStepWithin(step ast.Expr, kind, otherwise constStepKind) constStepKind {
	value := v.info.Types[step].Value

	if kind != constStepInteger || value == nil {
		return otherwise
	}

	value = constant.ToInt(value)

	if value.Kind() != constant.Int {
		return otherwise
	}

	atInt64 := constant.Compare(value, token.EQL, constant.MakeInt64(math.MinInt64)) && isRealSlot(v.info.TypeOf(step))

	switch step.(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr:
		if atInt64 {
			return constStepOutOfReach
		}
	}

	if _, fits := constant.Int64Val(value); fits {
		return otherwise
	}

	if _, fits := constant.Uint64Val(value); fits {
		return otherwise
	}

	return constStepOutOfReach
}

// namesType reports whether a constant expression says a type itself, with a conversion or with a constant that has one.
func (v *Visitor) namesType(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.CallExpr:
			found = found || v.info.Types[e.Fun].IsType()
		case *ast.Ident:
			if declared, ok := v.info.Uses[e].(*types.Const); ok {
				basic, isBasic := declared.Type().(*types.Basic)
				found = found || !isBasic || basic.Info()&types.IsUntyped == 0
			}
		}

		return !found
	})

	return found
}

// isRealSlot reports whether a constant of type t was rounded to a float or a complex type.
func isRealSlot(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsUntyped == 0 && basic.Info()&(types.IsFloat|types.IsComplex) != 0
}

// complexConstIsZero reports whether a constant is zero at the width of its complex type. go/types keeps the operand of
// `complex64(-1e-60)` at its exact value.
func (v *Visitor) complexConstIsZero(expr ast.Expr) bool {
	tv := v.info.Types[expr]
	isComplex64 := tv.Type.Underlying().(*types.Basic).Kind() == types.Complex64

	return roundedConstFloat(constant.Real(tv.Value), isComplex64) == 0 && roundedConstFloat(constant.Imag(tv.Value), isComplex64) == 0
}

// hasConstStepBelowZero reports whether an operand of a constant expression is a real number below zero, or a zero with a minus.
func (v *Visitor) hasConstStepBelowZero(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if step, ok := n.(ast.Expr); ok && !found {
			value := v.info.Types[step].Value
			unary, isUnary := step.(*ast.UnaryExpr)
			isReal := value != nil && (value.Kind() == constant.Int || value.Kind() == constant.Float)
			found = isReal && (constant.Sign(value) < 0 || isUnary && unary.Op == token.SUB && constant.Sign(value) == 0)
		}

		return !found
	})

	return found
}
