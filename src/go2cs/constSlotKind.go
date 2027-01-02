// constSlotKind.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A numeric constant whose KIND is not the kind of its slot. Go converts it exactly; the C# emission of the constant
// has the constant's own kind, and C# has no implicit conversion between the two:
//
//   - a COMPLEX constant with no imaginary part in a real slot, `var n int = 1i * 1i`: the slot takes the real value,
//     `nint n = -1`;
//   - a named FLOAT constant in a complex slot, `var c complex128 = math.Pi`: golib's UntypedFloat converts to a
//     complex type only explicitly, so the reference takes a cast, `(complex128)Δmath.Pi`.

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strconv"
	"strings"
)

// constSlotKindText renders a constant expression whose kind differs from its slot's as above, or answers "" for every
// expression whose own rendering converts. Parentheses are kept by their inner expression, which has the same type.
func (v *Visitor) constSlotKindText(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	if _, isParen := expr.(*ast.ParenExpr); isParen {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok {
		return ""
	}

	if basic.Info()&types.IsUntyped != 0 {
		// go/types leaves the count of a shift untyped, `x << (2 + 0i)`; it is an integer slot.
		if v.complexShiftCounts[expr] {
			return v.complexConstInRealSlot(expr, types.TypeAndValue{Type: types.Typ[types.Uint], Value: tv.Value}, types.Typ[types.Uint])
		}

		return ""
	}

	if basic.Info()&types.IsComplex != 0 {
		return v.realConstInComplexSlot(expr, tv, basic.Kind() == types.Complex64)
	}

	if basic.Info()&types.IsNumeric != 0 && v.isComplexKindConst(expr) {
		return v.complexConstInRealSlot(expr, tv, basic)
	}

	return ""
}

// isComplexKindConst reports whether an untyped constant expression has complex kind by its own operands, whatever
// type its slot gave it.
func (v *Visitor) isComplexKindConst(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Kind == token.IMAG
	case *ast.Ident, *ast.SelectorExpr:
		if !v.isUntypedNamedConstRef(e) {
			return false
		}

		declared, ok := v.namedConstRefType(e).(*types.Basic)

		return ok && declared.Kind() == types.UntypedComplex
	case *ast.ParenExpr:
		return v.isComplexKindConst(e.X)
	case *ast.UnaryExpr:
		return v.isComplexKindConst(e.X)
	case *ast.BinaryExpr:
		if e.Op == token.SHL || e.Op == token.SHR {
			return v.isComplexKindConst(e.X)
		}

		return v.isComplexKindConst(e.X) || v.isComplexKindConst(e.Y)
	case *ast.CallExpr:
		ident, ok := ast.Unparen(e.Fun).(*ast.Ident)

		if !ok || ident.Name != "complex" {
			return false
		}

		_, isBuiltin := v.info.ObjectOf(ident).(*types.Builtin)

		return isBuiltin
	}

	return false
}

// complexConstInRealSlot is the real value of a complex constant with no imaginary part, at the type of its slot. A
// bare imaginary literal in a float slot (`0i`) has its own rendering, `0D`.
func (v *Visitor) complexConstInRealSlot(expr ast.Expr, tv types.TypeAndValue, basic *types.Basic) string {
	value := constant.Real(tv.Value)

	if basic.Info()&types.IsFloat != 0 {
		if _, isLiteral := expr.(*ast.BasicLit); isLiteral {
			return ""
		}

		isFloat32 := basic.Kind() == types.Float32

		return v.constSlotLiteral(expr, exactFloatText(value, "", isFloat32), realLiteralSuffix(isFloat32))
	}

	value = constant.ToInt(value)

	if value.Kind() != constant.Int {
		return ""
	}

	i, fitsInt64 := constant.Int64Val(value)

	if fitsInt64 && i >= math.MinInt32 && i <= math.MaxInt32 {
		literal := v.constSlotLiteral(expr, strconv.FormatInt(i, 10), "")

		// `c * MyI(2)` with c = 1 + 0i: an `int` where nothing else says the type.
		if !v.namesType(expr) || v.constConversionArgs[expr] {
			return literal
		}

		return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), literal)
	}

	suffix := "L"

	if !fitsInt64 {
		suffix = "UL"
	}

	csType := convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false))

	return uncheckedIfBeyond32Bit(csType, v.withFoldedConstSource(expr, value.ExactString()+suffix), true)
}

// realConstInComplexSlot casts a named float constant, or its negation, to the complex type of its slot. The value goes
// in as a literal, which converts by itself, where the double the constant's wrapper holds would give another value: a
// complex64 part that rounds twice, and the negation of zero, which is zero in a Go constant.
func (v *Visitor) realConstInComplexSlot(expr ast.Expr, tv types.TypeAndValue, isComplex64 bool) string {
	value := constant.Real(tv.Value)

	// `min(frac, 1)`: golib orders its arguments, and a complex value has no order.
	if v.containsMinMaxCall(expr) {
		if constant.Sign(constant.Imag(tv.Value)) != 0 {
			return ""
		}

		literal := v.constSlotLiteral(expr, exactFloatText(value, "", isComplex64), realLiteralSuffix(isComplex64))

		// `max(frac, 1)` takes its type from the slot, which `0.75F` converts to. `complex(max(f, 1), 0)` has a type of its own, and
		// may stand where nothing else says so, in an `any` or a `:=`.
		if v.constConversionArgs[expr] || !v.bringsComplexType(expr) {
			return literal
		}

		return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), literal)
	}

	operand := expr
	unary, isUnary := expr.(*ast.UnaryExpr)

	if isUnary {
		operand = ast.Unparen(unary.X)
	}

	declared, ok := v.namedConstRefType(operand).(*types.Basic)

	if !ok || !v.isUntypedNamedConstRef(operand) || declared.Kind() == types.UntypedComplex {
		return ""
	}

	// The constant's own value: go/types has rounded the reference's to its slot already.
	_, roundsTwice := float32OnceRounded(v.namedConstValue(operand))

	if isComplex64 && roundsTwice || isUnary && constant.Sign(value) == 0 {
		return v.constSlotLiteral(expr, exactFloatText(value, "", isComplex64), realLiteralSuffix(isComplex64))
	}

	// golib's UntypedInt converts to a complex type implicitly, a defined complex type converts from an UntypedFloat
	// implicitly, and a conversion writes the cast itself.
	_, isDefined := types.Unalias(tv.Type).(*types.Named)

	if declared.Kind() != types.UntypedFloat || isDefined || v.constConversionArgs[expr] {
		return ""
	}

	return castOfSigned(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), v.convExprCore(expr, nil))
}

// bringsComplexType reports whether an operand of a constant expression is complex wherever the expression stands: an imaginary
// literal, a constant declared as one, a call of complex, or a conversion.
func (v *Visitor) bringsComplexType(expr ast.Expr) bool {
	found := v.isComplexKindConst(expr)

	ast.Inspect(expr, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.CallExpr:
			found = found || v.info.Types[e.Fun].IsType()
			return false
		case *ast.Ident:
			if declared, ok := v.info.ObjectOf(e).(*types.Const); ok {
				basic, isBasic := declared.Type().Underlying().(*types.Basic)
				found = found || isBasic && basic.Info()&types.IsComplex != 0
			}
		}

		return !found
	})

	return found
}

// containsMinMaxCall reports whether a constant expression calls the min or max builtin.
func (v *Visitor) containsMinMaxCall(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if ident, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && (ident.Name == "min" || ident.Name == "max") {
				_, isBuiltin := v.info.ObjectOf(ident).(*types.Builtin)
				found = found || isBuiltin
			}
		}

		return !found
	})

	return found
}

// minMaxConstBeyondOperand is the value of a constant min or max call that has an operand the call's type does not hold,
// `min('z' << 32, 3)`, and "" for every other call. The operands take a cast to the call's type, which would cut such an
// operand: `(rune)('z' << 32)` is 0. An operand of whole literals past int32 beside a float, `max(1.5, 1<<32)`,
// is a step in int as it stands.
func (v *Visitor) minMaxConstBeyondOperand(callExpr *ast.CallExpr, callType types.Type) string {
	basic, ok := callType.Underlying().(*types.Basic)
	value := v.info.Types[callExpr].Value

	if !ok || value == nil || basic.Info()&(types.IsInteger|types.IsFloat) == 0 {
		return ""
	}

	for _, arg := range callExpr.Args {
		operand := v.info.Types[arg].Value

		if operand != nil && (!constRepresentableAs(operand, basic) || !fitsInt32(constant.ToInt(operand)) && v.isUntypedFloatOfWholeLiterals(arg)) {
			literal := v.complexConstInRealSlot(callExpr, types.TypeAndValue{Type: callType, Value: value}, basic)

			// A value beyond int32 has its cast already.
			if basic.Info()&types.IsInteger != 0 && !fitsInt32(constant.ToInt(value)) {
				return literal
			}

			return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(callType, false)), literal)
		}
	}

	return ""
}

// isUntypedFloatOfWholeLiterals reports whether an operator expression of integer literals is an untyped float: beside `1.5`, Go gives
// `1<<32` that kind, and none of the folds of integer steps takes it.
func (v *Visitor) isUntypedFloatOfWholeLiterals(expr ast.Expr) bool {
	basic, ok := v.info.TypeOf(expr).(*types.Basic)

	return ok && basic.Kind() == types.UntypedFloat && constExprIsIntLiteralArithmetic(expr)
}

// unsignedConstDeleteKey is the key of `delete(m, 2)` with a cast to the map's key type, and "" where the call needs none.
// golib's delete infers its key type from the map and the key, and C# has no conversion from the int that `2` is to an unsigned
// type, or to a defined type over one, that inference takes (CS0411). A constant that has a name brings a type that converts.
func (v *Visitor) unsignedConstDeleteKey(callExpr *ast.CallExpr) string {
	mapType, ok := coreTypeOf(v.info.TypeOf(callExpr.Args[0])).(*types.Map)

	if !ok || v.info.Types[callExpr.Args[1]].Value == nil {
		return ""
	}

	key, ok := mapType.Key().Underlying().(*types.Basic)

	if !ok || key.Info()&types.IsUnsigned == 0 {
		return ""
	}

	switch ast.Unparen(callExpr.Args[1]).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.CallExpr:
		return ""
	}

	csKey := convertToCSTypeName(v.getAliasQualifiedTypeName(mapType.Key(), false))
	text := v.convExpr(callExpr.Args[1], nil)

	if strings.HasPrefix(text, "("+csKey+")") {
		return text
	}

	return castOf(csKey, text)
}

// constSlotLiteral is a constant's literal text, with its Go source beside it where it names a constant. A name is an
// operand that takes no parentheses of its own, so a negative value in its place brings them: `(nint)(-1)`.
func (v *Visitor) constSlotLiteral(expr ast.Expr, text, suffix string) string {
	text += suffix

	if text[0] == '-' && !v.needsParentheses(expr) {
		text = "(" + text + ")"
	}

	return v.withFoldedConstSource(expr, text)
}

// realLiteralSuffix is the C# suffix of a float32 or float64 literal.
func realLiteralSuffix(isFloat32 bool) string {
	if isFloat32 {
		return "F"
	}

	return "D"
}
