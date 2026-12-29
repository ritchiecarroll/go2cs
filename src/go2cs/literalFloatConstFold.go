// literalFloatConstFold.go - Gbtc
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
	"math"
	"strings"
)

// foldedNegatedZeroConst renders a unary minus whose constant value has a zero the run-time negation would sign, in
// the `/* <go> */ <value>` form the other constant folds use, and returns "" otherwise. A Go constant is exact and has no
// negative zero, but C# negates the operand at run width and keeps the sign:
//   - a float `-0.0` is 0 in Go, and `x := -0.0` reads `1/x` as +Inf; C# reads -0 and -Inf. It renders as its operand
//     without the minus, `/* -0.0 */ 0.0D` (core is the expression's own rendering, which must lead with that minus);
//   - a complex constant with a zero part, `-3.5i` or `-(1+0i)`, is `(0-3.5i)` and `(-1+0i)` in Go; C# negates the
//     zero part to -0. It renders from its exact halves (exactComplexConstString), `/* -3.5i */ (-3.5D).i()` and
//     `/* -half */ (-0.5D + 0D.i())`, with a cast to a defined type.
func (v *Visitor) foldedNegatedZeroConst(expr *ast.UnaryExpr, core string) string {
	if expr.Op != token.SUB {
		return ""
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || (tv.Value.Kind() != constant.Float && tv.Value.Kind() != constant.Complex) {
		return ""
	}

	operand := v.info.Types[expr.X]

	if operand.Value == nil {
		return ""
	}

	printed := strings.TrimSpace(v.getPrintedNode(expr))
	zero := v.floatConstIsZero(tv)

	if tv.Value.Kind() == constant.Complex {
		zero = constant.Sign(constant.Real(tv.Value)) == 0 && constant.Sign(constant.Imag(tv.Value)) == 0
	}

	// A zero value drops the minus whatever the operand's kind: `var w float64 = -0` renders the integer as `-0D`,
	// negated at float width.
	if zero && strings.HasPrefix(core, "-") && (tv.Value.Kind() == constant.Float || operand.Value.Kind() != constant.Complex) {
		return fmt.Sprintf("/* %s */ %s", printed, strings.TrimSpace(core[1:]))
	}

	switch tv.Value.Kind() {
	case constant.Complex:
		// A nonzero complex value is negated at run width only when the operand is itself complex: `var c C128 = -1`
		// negates the integer 1, which C# converts to (-1, 0) with no signed zero, and keeps its form.
		if operand.Value.Kind() != constant.Complex {
			return ""
		}

		if constant.Sign(constant.Real(tv.Value)) != 0 && constant.Sign(constant.Imag(tv.Value)) != 0 {
			return ""
		}

		text, ok := exactComplexConstString(tv.Value, v.concreteNumericCSType(tv.Type) == "complex64")

		if !ok {
			return ""
		}

		if _, defined := types.Unalias(tv.Type).(*types.Named); defined {
			text = castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), text)
		} else if constant.Sign(constant.Real(tv.Value)) != 0 {
			// The sum stands where one negated operand stood: `-half * z`.
			text = "(" + text + ")"
		}

		return fmt.Sprintf("/* %s */ %s", printed, text)
	}

	return ""
}

// floatConstIsZero reports whether a constant is zero at the width of its type: go/types keeps the operand of
// `float32(-1e-60)` at its exact value, and float32 holds that as 0.
func (v *Visitor) floatConstIsZero(tv types.TypeAndValue) bool {
	if constant.Sign(tv.Value) == 0 {
		return true
	}

	return (isFloat32Type(tv.Type) || isFloat64Type(tv.Type)) && roundedConstFloat(tv.Value, isFloat32Type(tv.Type)) == 0
}

// foldedSignedZeroConst renders a typed float constant whose value is zero and whose C# arithmetic would give it a
// minus sign, in the `/* <go> */ <value>` form the other constant folds use, and returns "" otherwise:
//   - a product or a quotient with one negative operand: `float32(0) * -1.5` and `zero / -2`;
//   - a negative constant its type rounds to zero, converted or named in a slot of that type: `float32(tiny)` and
//     `var f float32 = tiny` with tiny -1e-60.
//
// Go rounds a constant to its type and has no negative zero, where C# signs the zero as the run-time operation does.
// The literal-only expression is foldedInexactLiteralFloatConst's, which compares its steps by bit pattern.
func (v *Visitor) foldedSignedZeroConst(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || !(isFloat32Type(tv.Type) || isFloat64Type(tv.Type)) || !v.floatConstIsZero(tv) {
		return ""
	}

	isNegative := func(operand ast.Expr) bool {
		tv, ok := v.info.Types[operand]

		return ok && tv.Value != nil && tv.Value.Kind() != constant.Complex && constant.Sign(tv.Value) < 0
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		if e.Op != token.MUL && e.Op != token.QUO || isLiteralConst(e, true) || isNegative(e.X) == isNegative(e.Y) {
			return ""
		}
	case *ast.CallExpr:
		if len(e.Args) != 1 || !isNegative(e.Args[0]) {
			return ""
		}
	case *ast.Ident, *ast.SelectorExpr:
		if !v.namesNegativeUntypedConst(expr) {
			return ""
		}
	default:
		return ""
	}

	isFloat32 := isFloat32Type(tv.Type)
	suffix := "D"

	if isFloat32 {
		suffix = "F"
	}

	return v.typedFloatConstFold(tv.Type, fmt.Sprintf("/* %s */ 0%s", strings.TrimSpace(v.getPrintedNode(expr)), suffix))
}

// namesNegativeUntypedConst reports whether expr is a reference to an untyped constant below zero. It reads the constant
// itself, because the value recorded for expr is already rounded to the type of its slot.
func (v *Visitor) namesNegativeUntypedConst(expr ast.Expr) bool {
	name, ok := expr.(*ast.Ident)

	if selector, isSelector := expr.(*ast.SelectorExpr); isSelector {
		name, ok = selector.Sel, true
	}

	if !ok || !v.isUntypedNamedConstRef(expr) {
		return false
	}

	named, isConst := v.info.Uses[name].(*types.Const)

	return isConst && constant.Sign(named.Val()) < 0
}

// foldedFloatConstComparison folds a comparison of float constants to its Go value when the C# the converter would
// emit computes a different answer, and returns "" otherwise. Go compares constants exactly: `0.1+0.2 == 0.3` is true
// and `4.9e-324 == 5e-324` false. C# compares the operands as emitted: a literal-only operand at its stepped value
// (`0.1D + 0.2D` is 0.30000000000000004) and two literals that round to one double (both 5e-324) as equal. As with
// foldedInexactLiteralFloatConst, an operand form whose C# value already gives Go's answer is kept, because it reads
// like the Go; an operand whose emitted value cannot be modelled here (named-constant arithmetic) always folds, which
// gives Go's answer in either case. A complex operand goes to complexConstComparisonAgrees.
func (v *Visitor) foldedFloatConstComparison(expr *ast.BinaryExpr) string {
	if !isComparisonOp(expr.Op) {
		return ""
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Bool {
		return ""
	}

	left, right := v.info.Types[expr.X], v.info.Types[expr.Y]

	if left.Value == nil || right.Value == nil {
		return ""
	}

	goResult := constant.BoolVal(tv.Value)

	// C# has no operand to compare for a constant past float64 (constPastFloat64.go).
	if v.usesConstPastFloat64(expr) {
		return fmt.Sprintf("/* %s */ %t", strings.TrimSpace(v.getPrintedNode(expr)), goResult)
	}

	if isComplexType(left.Type) || isComplexType(right.Type) {
		if v.complexConstComparisonAgrees(expr, goResult) {
			return ""
		}

		return fmt.Sprintf("/* %s */ %t", strings.TrimSpace(v.getPrintedNode(expr)), goResult)
	}

	if left.Value.Kind() != constant.Float && right.Value.Kind() != constant.Float {
		return ""
	}

	isFloat32 := isFloat32Type(left.Type) || isFloat32Type(right.Type)
	l, okL := v.emittedConstFloatValue(expr.X, isFloat32)
	r, okR := v.emittedConstFloatValue(expr.Y, isFloat32)

	if okL && okR && compareFloats(expr.Op, l, r) == goResult {
		return ""
	}

	return fmt.Sprintf("/* %s */ %t", strings.TrimSpace(v.getPrintedNode(expr)), goResult)
}

// complexConstComparisonAgrees reports whether the C# comparison of two constants, one of them complex, is known to give
// goResult.
//
// Two untyped constants do only when each names an untyped COMPLEX constant (`xi == xc`), golib's UntypedComplex on
// both sides, and their rounded parts compare as the exact ones do. That wrapper beside a literal has two `==`
// candidates or none (CS9342, CS0019), and beside an UntypedInt it converts to an integer first: `2 == 0.3i` through
// two named constants was true.
//
// With a typed constant on one side Go rounds both to its type, and a constant reference, a literal, a conversion of
// either and an operator expression (complexConstLiteral folds it) each hold those parts. A call of complex and a
// conversion of anything else do not: C# computes the arguments, and `complex(0, tenth*3)` is 0.30000000000000004i.
func (v *Visitor) complexConstComparisonAgrees(expr *ast.BinaryExpr, goResult bool) bool {
	if v.onlyUntypedConstants(expr.X) && v.onlyUntypedConstants(expr.Y) {
		if !v.namesComplexConst(expr.X) || !v.namesComplexConst(expr.Y) {
			return false
		}

		left, right := v.info.Types[expr.X].Value, v.info.Types[expr.Y].Value

		equal := roundedConstFloat(constant.Real(left), false) == roundedConstFloat(constant.Real(right), false) &&
			roundedConstFloat(constant.Imag(left), false) == roundedConstFloat(constant.Imag(right), false)

		return equal == (goResult == (expr.Op == token.EQL))
	}

	for _, operand := range []ast.Expr{expr.X, expr.Y} {
		if _, isCall := ast.Unparen(operand).(*ast.CallExpr); isCall && !v.convertsNameOrLiteral(operand) {
			return false
		}
	}

	return true
}

// namesComplexConst reports whether expr is a reference to a named constant of a complex type, the untyped one included.
func (v *Visitor) namesComplexConst(expr ast.Expr) bool {
	var name *ast.Ident

	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = e
	case *ast.SelectorExpr:
		name = e.Sel
	default:
		return false
	}

	named, ok := v.info.Uses[name].(*types.Const)

	return ok && isComplexType(named.Type())
}

// convertsNameOrLiteral reports whether expr is a constant reference or a literal, in any number of conversions.
func (v *Visitor) convertsNameOrLiteral(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.BasicLit:
		return true
	case *ast.CallExpr:
		isConversion, _ := v.isTypeConversion(e)

		return isConversion && len(e.Args) == 1 && v.convertsNameOrLiteral(e.Args[0])
	}

	return false
}

// isComplexType reports whether t's underlying type is a complex type, the untyped one included.
func isComplexType(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsComplex != 0
}

// emittedConstFloatValue is the value C# computes for a constant comparison operand: a literal-only expression's
// stepped value, and a constant reference or conversion's single rounding at the width. ok is false for any other form.
func (v *Visitor) emittedConstFloatValue(expr ast.Expr, isFloat32 bool) (float64, bool) {
	if isLiteralConstArithmetic(expr) {
		return v.steppedLiteralValue(expr, isFloat32)
	}

	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident, *ast.SelectorExpr:
	case *ast.CallExpr:
		if isConversion, _ := v.isTypeConversion(e); !isConversion {
			return 0, false
		}
	default:
		// Named-constant float arithmetic at float64 steps as steppedEmittedValue models it; one naming an untyped
		// integer constant is not modelled (UntypedInt arithmetic is integer) and the comparison folds.
		if !isFloat32 && !v.containsUntypedNamedIntegerConstRef(expr) {
			return v.steppedEmittedValue(expr)
		}

		return 0, false
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil {
		return 0, false
	}

	return roundedConstFloat(tv.Value, isFloat32), true
}

// isFloat32Type reports whether t's underlying type is float32.
func isFloat32Type(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Float32
}

// compareFloats applies a comparison operator to two float64 values as C# does.
func compareFloats(op token.Token, l, r float64) bool {
	switch op {
	case token.EQL:
		return l == r
	case token.NEQ:
		return l != r
	case token.LSS:
		return l < r
	case token.LEQ:
		return l <= r
	case token.GTR:
		return l > r
	case token.GEQ:
		return l >= r
	}

	return false
}

// foldedInexactLiteralFloatConst folds a float constant expression built ONLY from literals
// (`1 - .999`, `0.1 + 0.2`) when C# would compute a different value than Go, and returns "" otherwise.
//
// Go evaluates a constant expression exactly and rounds once, to the expression's type. The converter
// keeps a pure-literal expression in its operator form (`1D - .999D`), which C# evaluates one operation
// at a time, rounding after each step. For most expressions the two agree (`1.5 * 2.0`), and the
// operator form is kept, because it reads like the Go. Where they differ, a decimal with no exact
// binary form makes the step-by-step result land off Go's value: `1 - .999` is 0.001 in Go and
// 0.0010000000000000009 in C# (internal/trace/traceviewer's quantiles). Only then is the expression
// folded, in the same `/* <go> */ <value>` form foldedNamedFloatConstLiteral uses, so the Go text stays
// beside the value. An expression with a named constant is foldedNamedFloatConstLiteral's case.
func (v *Visitor) foldedInexactLiteralFloatConst(expr *ast.BinaryExpr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || !isLiteralConst(expr, true) || v.keptLiteralFloatConsts[expr] {
		return ""
	}

	targetCSType := v.concreteNumericCSType(tv.Type)
	isFloat32 := targetCSType == "float32"
	isWhole := isFloat32 && tv.Value.Kind() == constant.Int // an operand's value, which go/types leaves an integer

	if targetCSType != "float64" && !isFloat32 || tv.Value.Kind() != constant.Float && !isWhole {
		return ""
	}

	// The decision is made once, for the outermost literal expression: emission reaches it before its
	// operands. When it stays in operator form its nested literal operations stay too, so the value C#
	// computes is exactly the stepped value checked here.
	stepped, ok := v.steppedLiteralOperation(expr, isFloat32)

	// Compared by bit pattern: a Go constant has no negative zero, so a step that lands on -0 (`-0.0 * 1`) differs
	// from Go's 0 though the two compare equal as floats. An expression whose steps are not modelled always folds.
	if ok && math.Float64bits(stepped) == math.Float64bits(roundedConstFloat(tv.Value, isFloat32)) {
		v.keepNestedLiteralFloatConsts(expr)
		return ""
	}

	// The bit operations, which are not modelled, are exact on whole numbers.
	if isWhole && !ok {
		return ""
	}

	suffix := "D"

	if isFloat32 {
		suffix = "F"
	}

	return fmt.Sprintf("/* %s */ %s%s", strings.TrimSpace(v.getPrintedNode(expr)), exactFloatText(tv.Value, "", isFloat32), suffix)
}

// keepNestedLiteralFloatConsts marks every literal operation nested inside expr as kept in operator form.
func (v *Visitor) keepNestedLiteralFloatConsts(expr *ast.BinaryExpr) {
	ast.Inspect(expr, func(n ast.Node) bool {
		if nested, ok := n.(*ast.BinaryExpr); ok && nested != expr {
			if v.keptLiteralFloatConsts == nil {
				v.keptLiteralFloatConsts = map[*ast.BinaryExpr]bool{}
			}

			v.keptLiteralFloatConsts[nested] = true
		}

		return true
	})
}

// isLiteralConstArithmetic reports whether expr is +, -, * or / over integer and float literals only.
func isLiteralConstArithmetic(expr ast.Expr) bool {
	return isLiteralConst(expr, false)
}

// isLiteralConst reports whether expr is +, -, * or / over integer and float literals only, and with integerOperations
// also the operators Go defines for integers alone: `0.1 * (1 << 3) * 0.3`.
func isLiteralConst(expr ast.Expr, integerOperations bool) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Kind == token.INT || e.Kind == token.FLOAT
	case *ast.ParenExpr:
		return isLiteralConst(e.X, integerOperations)
	case *ast.UnaryExpr:
		return (e.Op == token.SUB || e.Op == token.ADD || integerOperations && e.Op == token.XOR) && isLiteralConst(e.X, integerOperations)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			return isLiteralConst(e.X, integerOperations) && isLiteralConst(e.Y, integerOperations)
		case token.SHL, token.SHR, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT:
			return integerOperations && isLiteralConst(e.X, true) && isLiteralConst(e.Y, true)
		}
	}

	return false
}

// roundedConstFloat is Go's value for a constant at the target width: exact, rounded once. A negative one that rounds
// to zero is 0: go/constant's own rounding gives it a minus sign, and Go's constant has none.
func roundedConstFloat(val constant.Value, isFloat32 bool) float64 {
	rounded, _ := constant.Float64Val(constant.ToFloat(val))

	if isFloat32 {
		f32, _ := constant.Float32Val(constant.ToFloat(val))
		rounded = float64(f32)
	}

	if rounded == 0 {
		return 0
	}

	return rounded
}

// steppedLiteralValue is the value the emitted C# produces for a literal-only sub-expression: a
// literal is parsed to the nearest double (float for float32), a pair of integer operands stays C#
// integer arithmetic and so is exact (7 / 2 is 3, as in Go) but for a sum or a product in a float32, and a float
// operation rounds after each step.
func (v *Visitor) steppedLiteralValue(expr ast.Expr, isFloat32 bool) (float64, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.steppedLiteralValue(e.X, isFloat32)
	case *ast.UnaryExpr:
		if e.Op == token.XOR {
			return 0, false
		}

		value, ok := v.steppedLiteralValue(e.X, isFloat32)

		if e.Op == token.SUB {
			value = -value
		}

		return value, ok
	case *ast.BasicLit:
		tv, ok := v.info.Types[e]

		if !ok || tv.Value == nil {
			return 0, false
		}

		return roundedConstFloat(tv.Value, isFloat32), true
	case *ast.BinaryExpr:
		tv, ok := v.info.Types[e]

		if !ok || tv.Value == nil {
			return 0, false
		}

		return v.steppedLiteralOperation(e, isFloat32)
	}

	return 0, false
}

// steppedEmittedValue is the float64 value the emitted C# computes for a float constant expression that names
// untyped constants: an untyped FLOAT constant renders as an UntypedFloat holding its double, a typed float64
// constant and a conversion of a constant are each their single rounding, a literal is its nearest double, a
// literal-only sub-expression is steppedLiteralValue's, and each operation rounds. ok is false for any other
// leaf, an untyped integer, rune or complex constant included.
func (v *Visitor) steppedEmittedValue(expr ast.Expr) (float64, bool) {
	if isLiteralConstArithmetic(expr) {
		return v.steppedLiteralValue(expr, false)
	}

	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.steppedEmittedValue(e.X)
	case *ast.UnaryExpr:
		value, ok := v.steppedEmittedValue(e.X)

		switch e.Op {
		case token.SUB:
			return -value, ok
		case token.ADD:
			return value, ok
		}

		return 0, false
	case *ast.Ident, *ast.SelectorExpr:
		ident, _ := e.(*ast.Ident)

		if sel, ok := e.(*ast.SelectorExpr); ok {
			ident = sel.Sel
		}

		constObj, ok := v.info.Uses[ident].(*types.Const)

		if !ok {
			return 0, false
		}

		basic, ok := constObj.Type().Underlying().(*types.Basic)

		if !ok || (basic.Kind() != types.UntypedFloat && basic.Kind() != types.Float64) {
			return 0, false
		}

		return roundedConstFloat(constObj.Val(), false), true
	case *ast.CallExpr:
		if isConversion, _ := v.isTypeConversion(e); !isConversion {
			return 0, false
		}

		tv, ok := v.info.Types[e]

		if !ok || tv.Value == nil || !isFloat64Type(tv.Type) {
			return 0, false
		}

		return roundedConstFloat(tv.Value, false), true
	case *ast.BinaryExpr:
		l, okL := v.steppedEmittedValue(e.X)
		r, okR := v.steppedEmittedValue(e.Y)

		if !okL || !okR {
			return 0, false
		}

		switch e.Op {
		case token.ADD:
			return l + r, true
		case token.SUB:
			return l - r, true
		case token.MUL:
			return l * r, true
		case token.QUO:
			return l / r, true
		}
	}

	return 0, false
}

// isFloat64Type reports whether t's underlying type is float64.
func isFloat64Type(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Float64
}

// steppedLiteralOperation applies the expression's own operator to its operands' stepped values.
// A shift or a remainder is C# integer arithmetic (or a literal, where the shift overflows int), exact until it meets a
// float operand. A bit operation is not modelled: it can render through UntypedFloat, whose steps are double steps.
func (v *Visitor) steppedLiteralOperation(e *ast.BinaryExpr, isFloat32 bool) (float64, bool) {
	switch e.Op {
	case token.SHL, token.SHR, token.REM:
		tv, ok := v.info.Types[e]

		if !ok || tv.Value == nil {
			return 0, false
		}

		return roundedConstFloat(tv.Value, isFloat32), true
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		return 0, false
	}

	left, right := v.info.Types[e.X].Value, v.info.Types[e.Y].Value

	if left == nil || right == nil {
		return 0, false
	}

	// The quotient of two integers stays C# integer arithmetic, which matches Go's exact integer result. So does any other
	// operation of theirs in a float64, or it is written as its value (past int32). In a float32 the literals are float32
	// ones, which hold no odd number past 2^24: `16777217F - 7F` is 16777209 where Go has 16777210.
	if left.Kind() == constant.Int && right.Kind() == constant.Int && (e.Op == token.QUO || !isFloat32) {
		op := e.Op

		if op == token.QUO {
			op = token.QUO_ASSIGN // go/constant's truncating integer division
		}

		result, exact := constant.Int64Val(constant.BinaryOp(left, op, right))

		if !exact {
			return 0, false
		}

		return roundedConstFloat(constant.MakeInt64(result), isFloat32), true
	}

	l, okL := v.steppedLiteralValue(e.X, isFloat32)
	r, okR := v.steppedLiteralValue(e.Y, isFloat32)

	if !okL || !okR {
		return 0, false
	}

	if isFloat32 {
		a, b := float32(l), float32(r)

		switch e.Op {
		case token.ADD:
			return float64(float32(a + b)), true
		case token.SUB:
			return float64(float32(a - b)), true
		case token.MUL:
			return float64(float32(a * b)), true
		case token.QUO:
			return float64(float32(a / b)), true
		}

		return 0, false
	}

	switch e.Op {
	case token.ADD:
		return float64(l + r), true
	case token.SUB:
		return float64(l - r), true
	case token.MUL:
		return float64(l * r), true
	case token.QUO:
		return float64(l / r), true
	}

	return 0, false
}
