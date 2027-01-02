// convBinaryExpr.go - Gbtc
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
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// isComputedConstOperand reports whether expr is a COMPUTED constant expression — one that carries a
// constant Go value but is neither a bare literal nor a named-constant reference (a binary/unary
// expression such as `(1 << k) - 1` or `^(pageSize - 1)`). Because it can involve a non-const native
// value (e.g. a `(int)` cast), it emits as a non-constant C# expression and so does not benefit from
// C#'s implicit constant conversion — under a native-int bitwise operator it must be cast explicitly.
func (v *Visitor) isComputedConstOperand(expr ast.Expr) bool {
	if tv, ok := v.info.Types[expr]; !ok || tv.Value == nil {
		return false
	}

	// A literal or a (named-)constant reference is handled by C#'s constant conversion / the
	// named-const-ref cast; only a computed expression needs this explicit cast.
	switch expr.(type) {
	case *ast.BasicLit, *ast.Ident, *ast.SelectorExpr:
		return false
	}

	return true
}

// containsUntypedNamedConstRef reports whether any subexpression is a reference to a named
// untyped numeric constant (see isUntypedNamedConstRef) — used to distinguish a computed
// constant operand that renders with a golib `Untyped*` wrapper somewhere inside
// (`4 * goarch.PtrSize`) from pure-literal constant arithmetic (`2 * 3`), which needs no cast.
func (v *Visitor) containsUntypedNamedConstRef(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		if e, ok := n.(ast.Expr); ok && v.isUntypedNamedConstRef(e) {
			found = true
			return false
		}

		return true
	})

	return found
}

// untypedConstCompoundShiftOperand reports whether a shift by a NON-constant count has a COMPUTED constant left
// operand over named untyped constants, `(bias + 1) << s`. Go shifts such an operand at the type its context gives
// the shift (int unless the context says otherwise) and wraps there, while its C# rendering is golib's UntypedInt,
// which cannot see that type: `(bias+1)<<s < 0` with the result at bit 63 is true in Go and depends on the wrapper's
// reading in C#, and an interface box holds the wrapper rather than an int. A bare literal or constant reference takes
// the retype through isUntypedNumericConstArg already.
func (v *Visitor) untypedConstCompoundShiftOperand(binaryExpr *ast.BinaryExpr) bool {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Value != nil {
		return false
	}

	// A NAMED result type (`var c U32 = (bias + 1) << s`) shifts through the named type's own route, which owns every
	// untyped-constant operand in that context; this predicate keeps the predeclared contexts.
	if _, named := types.Unalias(tv.Type).(*types.Named); named {
		return false
	}

	left := ast.Unparen(binaryExpr.X)

	switch left.(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr:
	default:
		return false
	}

	// A bare literal under a sign (`-1 << s`) takes the existing retype through isUntypedNumericConstArg; a NAMED
	// constant under a sign (`-bias << s`) renders as the wrapper, so it stays here.
	if v.isUntypedNumericConstArg(left) && !v.containsUntypedNamedConstRef(left) {
		return false
	}

	if tv, ok := v.info.Types[binaryExpr.X]; !ok || tv.Value == nil {
		return false
	}

	// An operand foldedMixedConstShiftOperand folds is emitted as its value, already cast to the shift's type.
	if _, folded := v.foldedMixedConstShiftOperand(binaryExpr); folded {
		return false
	}

	// Untyped constants only: named ones render as the UntypedInt wrapper, and literals alone (`(4 - 1) << s`,
	// `(1<<4 - 1) << shift`) as C#'s 32-bit int arithmetic, which a shift by a count past 31 masks. A typed constant or
	// a conversion inside already carries its type.
	return v.onlyUntypedConstants(binaryExpr.X)
}

// onlyUntypedConstants reports whether a constant expression is built from untyped literals and untyped named constants
// alone: no typed constant reference and no conversion. The count of a shift has a type of its own, which is not the shift's.
func (v *Visitor) onlyUntypedConstants(expr ast.Expr) bool {
	untyped := true

	ast.Inspect(expr, func(n ast.Node) bool {
		if !untyped {
			return false
		}

		switch node := n.(type) {
		case *ast.BinaryExpr:
			if node.Op == token.SHL || node.Op == token.SHR {
				untyped = v.onlyUntypedConstants(node.X)
				return false
			}
		case *ast.CallExpr:
			untyped = false
		case *ast.Ident:
			if c, ok := v.info.Uses[node].(*types.Const); ok {
				if b, ok := c.Type().Underlying().(*types.Basic); !ok || b.Info()&types.IsUntyped == 0 {
					untyped = false
				}
			}
		}

		return untyped
	})

	return untyped
}

// containsUntypedNamedIntegerConstRef reports whether any subexpression is a named untyped
// INTEGER constant that will be emitted as an UntypedInt wrapper. It is narrower than
// containsUntypedNamedConstRef because an UntypedFloat wrapper preserves fractional operands;
// UntypedInt is the wrapper whose arithmetic overload can truncate a float literal before the
// destination's float type is applied.
func (v *Visitor) containsUntypedNamedIntegerConstRef(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		if callExpr, ok := n.(*ast.CallExpr); ok {
			if isConversion, _ := v.isTypeConversion(callExpr); isConversion {
				return false
			}
		}

		if e, ok := n.(ast.Expr); ok && v.isUntypedNamedIntegerConstRef(e) {
			found = true
			return false
		}

		return true
	})

	return found
}

// foldedNamedFloatConstLiteral returns the single-rounded folded literal — with a `/* <gofmt> */`
// comment, like the package-level const fold in visitValueSpec — for a COMPUTED float-kind constant
// operand that references a NAMED untyped-float const (`100000 * Pi`, `1 / Ln10`), rendered at the
// resolved float width; it returns "" for anything else. The runtime C# arithmetic the converter
// would otherwise emit (a `double`/`float` cast of the operand) rounds a SECOND time and can land a
// ULP off Go's single arbitrary-precision fold — `(float64)(100000D * Pi)` = 314159.2653589793
// (−1 ULP) where Go's `float64(100000*Pi)` = 314159.26535897935. Folding at the target width matches
// Go's single round; a float32 target rounds the EXACT constant straight to float32 inside
// exactFloatText (constant.Float32Val), NEVER via a float64 intermediate — that would double-round
// differently than Go's single round-to-float32. Excluded (kept on their existing form):
//   - a bare named-const REFERENCE (`Ln10`, an ident/selector) — it already renders as a
//     single-rounded golib `UntypedFloat` wrapper cast, so folding it would only churn a readable
//     reference into a magic number.
//   - an int-valued or complex constant, and a pure-literal float const (`1.5 * 2.0`, no named ref).
//     C# evaluates the latter one operation at a time, which matches Go only when no step rounds
//     differently: `1.5 * 2.0` does and keeps its operator form, `1 - .999` does not and is folded
//     by foldedInexactLiteralFloatConst (literalFloatConstFold.go).
//
// `targetCSType` is the resolved float C# type name ("float64"/"float32"); any other value is "".
func (v *Visitor) foldedNamedFloatConstLiteral(operand ast.Expr, targetCSType string) string {
	isFloat32 := targetCSType == "float32"

	if targetCSType != "float64" && !isFloat32 {
		return ""
	}

	tv, ok := v.info.Types[operand]

	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Float {
		return ""
	}

	if !v.isComputedConstOperand(operand) || !v.containsUntypedNamedConstRef(operand) {
		return ""
	}

	suffix := "D"

	if isFloat32 {
		suffix = "F"
	}

	return fmt.Sprintf("/* %s */ %s%s", strings.TrimSpace(v.getPrintedNode(operand)), exactFloatText(tv.Value, "", isFloat32), suffix)
}

// floatConstStepsToGoValue reports whether the emitted float64 arithmetic of a float constant expression naming only
// untyped FLOAT constants (steppedEmittedValue) already lands on Go's constant by bit pattern. Such an expression keeps
// the form Go wrote, the rule the literal-only fold has (foldedInexactLiteralFloatConst): `math.Pi / 2` steps to Go's
// double and stays, `a1 + b2` steps to 0.30000000000000004 and folds. An expression naming an untyped INTEGER constant
// outside a conversion is never reported (UntypedInt's arithmetic is integer: `.5 * REP` truncates), nor is a float32
// one (the wrapper's double arithmetic then rounds twice); both keep folding. One named only inside a conversion is
// modelled, since the conversion is one rounding: `float64(small) / 4` steps to Go's 250 and keeps its form.
func (v *Visitor) floatConstStepsToGoValue(expr ast.Expr) bool {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Float || !isFloat64Type(tv.Type) || v.containsUntypedNamedIntegerConstRef(expr) {
		return false
	}

	stepped, ok := v.steppedEmittedValue(expr)

	return ok && math.Float64bits(stepped) == math.Float64bits(roundedConstFloat(tv.Value, false))
}

// foldedTypedNamedConstLiteral folds a typed float constant expression that names an untyped constant to Go's
// value rounded once at the type's width (foldedNamedFloatConstLiteral), and keeps a NAMED float type with a
// cast: concreteNumericCSType answers the underlying type, so without the cast `Radians(math.Pi) / 2` became a
// bare double, and in an `any` slot its String method never ran and %T printed float64. It returns "" when the
// fold does not apply.
func (v *Visitor) foldedTypedNamedConstLiteral(expr ast.Expr) string {
	if !v.containsUntypedNamedConstRef(expr) || v.floatConstStepsToGoValue(expr) {
		return ""
	}

	tv, ok := v.info.Types[expr]

	if !ok {
		return ""
	}

	targetCSType := v.concreteNumericCSType(tv.Type)

	if targetCSType == "" {
		return ""
	}

	lit := v.foldedNamedFloatConstLiteral(expr, targetCSType)

	if lit == "" {
		return ""
	}

	return v.typedFloatConstFold(tv.Type, lit)
}

// typedFloatConstFold gives a folded float literal its type back when that is a NAMED float type (see
// foldedTypedNamedConstLiteral).
func (v *Visitor) typedFloatConstFold(t types.Type, lit string) string {
	if _, isNamed := types.Unalias(t).(*types.Named); isNamed {
		typeName := convertToCSTypeName(v.getAliasQualifiedTypeName(t, false))

		if aliased, ok := v.foreignAliasedTypeName(t); ok {
			typeName = aliased
		}

		return fmt.Sprintf("((%s)(%s))", typeName, lit)
	}

	return lit
}

// foldedMixedIntegerConstLiteral folds a constant expression that go/types types as a (non-float)
// INTEGER — explicitly (`uint64(1.0 / (retainExtraPercent / 100.0))`) or by its context (an operand
// compared against a uint64, an int64 assignment) — when it mixes a NAMED untyped-int constant with a
// float operand (a float literal or a named untyped-float constant). It returns "" for anything else.
// The named int constant emits as an UntypedInt wrapper, and C# then binds the WRONG operator for a
// double literal: UntypedInt's own (the literal converted to UntypedInt, truncated: 10 / 100.0 is 0,
// then 1 / 0 throws). Beside a named untyped-FLOAT constant, golib's implicit UntypedInt -> UntypedFloat
// widening (the mixed-untyped-arithmetic seat, 9598083d48) binds UntypedFloat's operator, so such a pair
// computes in float64 rather than int32. That widening reaches these sites too, but float64 rounds where
// Go's constant is exact (a product past 2^53 loses its low bits, the widening seat's stated limit). So
// the fold runs FIRST and stays the answer at every site it takes, whichever operator C# would bind
// otherwise: Go's constant is exact
// and, under an integer type, integral, so the fold renders that value in the float fold's comment form,
// typed the way overflowingConstLiteral types its folds.
// A pure-integer expression keeps its emission, and so does one whose float parts are all whole numbers
// (`1e3 * 60`): C# evaluates those correctly.
//
// The SECOND trigger is pure-integer arithmetic around a named untyped-int constant whose UntypedInt
// (int64) evaluation reaches a different value than Go's exact constant: an intermediate that leaves
// int64 (`maxUint64 / 5`) or a shift count of 64 or more (`(div1e8m*5^8) % (1<<64) - 1`, internal/strconv's
// compile-time assert). See untypedIntEvaluationDiffers. Arithmetic whose int64 evaluation agrees with
// Go keeps its operators.
//
// The THIRD trigger is a step that is not a whole number, `0.29 * 100` or `rate * 100` (see hasFractionalConstStep).
// The emitted arithmetic runs in double, which has no implicit conversion to an integer (`time.Sleep(0.1 * 1e9)`), and
// a conversion truncates what double rounded down: `int(0.29 * 100)` was 28 where Go's constant is exactly 29.
//
// The FOURTH trigger is a quotient with a whole floating literal in it, `6 / 2.0`: the literal keeps its `2.0D`, so that
// C# divides as Go does, and the `double` result has no implicit conversion to the integer type either (CS0266).
func (v *Visitor) foldedMixedIntegerConstLiteral(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsInteger == 0 || basic.Info()&types.IsUntyped != 0 {
		return ""
	}

	mixed := v.containsUntypedNamedIntegerConstRef(expr) && (v.containsFloatConstOperand(expr) || v.untypedIntEvaluationDiffers(expr))

	// A mask past int64 in a signed slot, `chk(int64(c & 0xffffffffffffffff))`: its operands are a `long` and a `nuint`,
	// which no C# operator takes together (CS0019). A shift past it, `c / (1<<63)`, is an `int` that is below zero, in the
	// unsigned slots of 32 bits and less too. The wider ones give the shift their type.
	if !mixed && basic.Kind() != types.Uint && basic.Kind() != types.Uint64 && basic.Kind() != types.Uintptr && v.containsUntypedNamedIntegerConstRef(expr) {
		mixed = v.literalStepPastInt64(expr)
	}

	if !mixed && !v.hasFractionalConstStep(expr) && !v.hasFloatQuotient(expr) {
		return ""
	}

	return v.foldedIntegerConst(expr, tv, basic)
}

// foldedIntegerConst is the value of a constant expression of an integer type, with its source beside it.
func (v *Visitor) foldedIntegerConst(expr ast.Expr, tv types.TypeAndValue, basic *types.Basic) string {
	val := constant.ToInt(tv.Value)

	if val.Kind() != constant.Int {
		return ""
	}

	comment := "/* " + strings.TrimSpace(v.getPrintedNode(expr)) + " */ "
	csType := v.getCSharpTypeName(basic)
	named, isNamed := tv.Type.(*types.Named)

	if basic.Info()&types.IsUnsigned != 0 {
		u, exact := constant.Uint64Val(val)

		if !exact {
			return ""
		}

		lit := comment + strconv.FormatUint(u, 10) + "UL"

		switch {
		case v.typedShiftCounts[expr] && u <= math.MaxInt32:
			// the shift casts its count
			return lit
		case csType == "nuint" || csType == "uintptr":
			return v.castToNamedType(expr, tv.Type, uncheckedIfBeyond32Bit("nuint", lit, u > math.MaxUint32))
		case isNamed:
			return "(" + v.scopeCheckedCSTypeName(named) + ")(" + lit + ")"
		case csType == "uint64":
			return lit
		default:
			return "(" + csType + ")(" + lit + ")"
		}
	}

	i, exact := constant.Int64Val(val)

	if !exact {
		return ""
	}

	lit := comment + strconv.FormatInt(i, 10) + "L"

	switch {
	case basic.Kind() == types.Int:
		return v.castToNamedType(expr, tv.Type, uncheckedIfBeyond32Bit("nint", lit, i > math.MaxInt32 || i < math.MinInt32))
	case isNamed:
		return "(" + v.scopeCheckedCSTypeName(named) + ")(" + lit + ")"
	case basic.Kind() == types.Int64:
		return lit
	default:
		return "(" + csType + ")(" + lit + ")"
	}
}

// literalStepPastInt64 reports whether a proper subexpression of the constant expression expr is written in literals alone
// and has a value past int64. A named constant past int64 is an UntypedInt, whose operators carry it.
func (v *Visitor) literalStepPastInt64(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		step, ok := n.(ast.Expr)

		if !ok || found || step == expr {
			return !found
		}

		if value := v.info.Types[step].Value; value != nil && !v.containsUntypedNamedConstRef(step) {
			value = constant.ToInt(value)
			_, fitsInt64 := constant.Int64Val(value)
			found = value.Kind() == constant.Int && !fitsInt64
		}

		return !found
	})

	return found
}

// typeFractionalShiftCount gives the count of a shift, `x << (0.29 * 100)`, the type Go converts it to: uint. go/types
// checks that the constant fits uint and leaves its recorded type untyped float, which no integer fold reads.
func (v *Visitor) typeFractionalShiftCount(count ast.Expr) {
	tv, ok := v.info.Types[count]

	if !ok || tv.Value == nil {
		return
	}

	basic, ok := tv.Type.(*types.Basic)

	if !ok || basic.Info()&types.IsUntyped == 0 {
		return
	}

	if !v.hasFractionalConstStep(count) && v.constStepOf(count) != constStepOutOfReach {
		return
	}

	if v.typedShiftCounts == nil {
		v.typedShiftCounts = map[ast.Expr]bool{}
	}

	v.typedShiftCounts[count] = true

	tv.Type = types.Typ[types.Uint]
	v.info.Types[count] = tv

	if paren, ok := count.(*ast.ParenExpr); ok {
		v.typeFractionalShiftCount(paren.X)
	}
}

// hasFractionalConstStep reports whether any subexpression of the constant expression expr is a real number that is not
// a whole one: a literal (`0.29`), a named constant (`rate`) or a quotient (`7.0 / 2`). It does not look inside a
// conversion or a call, whose result has a type of its own.
func (v *Visitor) hasFractionalConstStep(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isCall := n.(*ast.CallExpr); isCall {
			return false
		}

		if step, ok := n.(ast.Expr); ok {
			if tv, ok := v.info.Types[step]; ok && tv.Value != nil && tv.Value.Kind() == constant.Float {
				found = constant.ToInt(tv.Value).Kind() != constant.Int
			}
		}

		return !found
	})

	return found
}

// hasFloatQuotient reports whether a constant expression divides with a float literal or a named untyped-float constant
// on either side, not looking inside a call: a step that C# computes in double.
func (v *Visitor) hasFloatQuotient(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if _, isCall := n.(*ast.CallExpr); found || isCall {
			return false
		}

		if binary, ok := n.(*ast.BinaryExpr); ok && binary.Op == token.QUO {
			found = v.containsFloatConstOperand(binary)
		}

		return !found
	})

	return found
}

// containsFloatConstOperand reports whether any subexpression is a FLOAT literal or a reference to a
// named untyped-float constant, not looking inside a type conversion (whose operand is typed by it),
// exactly as containsUntypedNamedIntegerConstRef walks.
func (v *Visitor) containsFloatConstOperand(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		if callExpr, ok := n.(*ast.CallExpr); ok {
			if isConversion, _ := v.isTypeConversion(callExpr); isConversion {
				return false
			}
		}

		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.FLOAT {
			found = true
			return false
		}

		if e, ok := n.(ast.Expr); ok && v.isUntypedNamedFloatConstRef(e) {
			found = true
			return false
		}

		return true
	})

	return found
}

// isUntypedNamedFloatConstRef is the untyped-FLOAT subset of isUntypedNamedConstRef.
func (v *Visitor) isUntypedNamedFloatConstRef(expr ast.Expr) bool {
	if !v.isUntypedNamedConstRef(expr) {
		return false
	}

	var sel *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		sel = e
	case *ast.SelectorExpr:
		sel = e.Sel
	default:
		return false
	}

	if constObj, ok := v.info.ObjectOf(sel).(*types.Const); ok {
		if basic, ok := constObj.Type().(*types.Basic); ok {
			return basic.Kind() == types.UntypedFloat
		}
	}

	return false
}

// isUntypedNamedConstRef reports whether the expression is a reference (ident or selector) to an
// untyped numeric constant — which the converter emits as a golib `Untyped*` wrapper. It is false
// for literals (those render as ordinary C# literals and follow normal numeric promotion rules).
func (v *Visitor) isUntypedNamedConstRef(expr ast.Expr) bool {
	var sel *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		sel = e
	case *ast.SelectorExpr:
		sel = e.Sel
	default:
		return false
	}

	if constObj, ok := v.info.ObjectOf(sel).(*types.Const); ok {
		// A TIGHTENED local const is declared at its concrete type — no wrapper, so none
		// of the wrapper-driven casts apply (see performUntypedConstAnalysis).
		if _, tightened := v.tightenedConsts[constObj]; tightened {
			return false
		}

		if basic, ok := constObj.Type().(*types.Basic); ok {
			return basic.Info()&types.IsUntyped != 0 && basic.Info()&types.IsNumeric != 0
		}
	}

	return false
}

// lossyUntypedFloatComparand reports whether constOperand is a BARE named untyped FLOAT or COMPLEX
// constant compared with an operand of a type a double cannot hold exactly: float32 and complex64
// (Go rounds the constant to the narrower width first) and the 64-bit and native integers (Go compares
// the constant's exact integer value). Go converts the constant to the operand's type and compares at
// that type; the emitted UntypedFloat/UntypedComplex wrapper instead converts implicitly from the
// operand through C#'s chained built-in widening, so its DOUBLE operator runs -- float32(0.1) <= 0.1
// reads false, int64(2^53+1) > 2^53 reads false. An untyped INTEGER constant is not in scope: its
// BigInteger-backed form is cast at the reference itself (bigIntegerConstMaterialization), and casting
// here again would double that cast.
func (v *Visitor) lossyUntypedFloatComparand(constOperand ast.Expr, otherType types.Type) bool {
	if !v.isUntypedNamedConstRef(constOperand) || otherType == nil {
		return false
	}

	var sel *ast.Ident

	switch e := constOperand.(type) {
	case *ast.Ident:
		sel = e
	case *ast.SelectorExpr:
		sel = e.Sel
	}

	constObj, ok := v.info.ObjectOf(sel).(*types.Const)

	if !ok {
		return false
	}

	if basic, ok := constObj.Type().(*types.Basic); !ok || (basic.Kind() != types.UntypedFloat && basic.Kind() != types.UntypedComplex) {
		return false
	}

	other, ok := otherType.Underlying().(*types.Basic)

	if !ok || other.Info()&types.IsUntyped != 0 {
		return false
	}

	switch other.Kind() {
	case types.Complex128:
		return constObj.Type().(*types.Basic).Kind() == types.UntypedComplex // Complex and UntypedComplex both have an ==, and convert to each other
	case types.Float32, types.Complex64, types.Int, types.Int64, types.Uint, types.Uint64, types.Uintptr:
		return true
	}

	return false
}

// complexComparandType is the type one side of a comparison has in C#: t, except that an untyped complex constant that is
// not a plain name (`2i`, `j*j`) is written as a complex128 value.
func (v *Visitor) complexComparandType(operand ast.Expr, t types.Type) types.Type {
	if basic, ok := t.(*types.Basic); ok && basic.Kind() == types.UntypedComplex && !v.isUntypedNamedConstRef(ast.Unparen(operand)) {
		return types.Typ[types.Complex128]
	}

	return t
}

// isUntypedNamedIntegerConstRef is the integer-kind subset of isUntypedNamedConstRef.
func (v *Visitor) isUntypedNamedIntegerConstRef(expr ast.Expr) bool {
	if !v.isUntypedNamedConstRef(expr) {
		return false
	}

	var sel *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		sel = e
	case *ast.SelectorExpr:
		sel = e.Sel
	default:
		return false
	}

	if constObj, ok := v.info.ObjectOf(sel).(*types.Const); ok {
		if basic, ok := constObj.Type().(*types.Basic); ok {
			return basic.Info()&types.IsInteger != 0
		}
	}

	return false
}

// isBigIntegerBackedConstRef reports whether the expression references an untyped numeric constant
// that no C# number holds: an integer past 64 bits, which is a `GoBigConst` (= System.Numerics.BigInteger)
// with no implicit operator for the built-in numeric types, so it is cast even in comparisons, or a
// constant past float64, which is not declared at all (constPastFloat64.go).
func (v *Visitor) isBigIntegerBackedConstRef(expr ast.Expr) bool {
	if !v.isUntypedNamedConstRef(expr) {
		return false
	}

	var sel *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		sel = e
	case *ast.SelectorExpr:
		sel = e.Sel
	}

	constObj, ok := v.info.ObjectOf(sel).(*types.Const)

	if !ok {
		return false
	}

	switch constObj.Val().Kind() {
	case constant.Int:
		s := constObj.Val().ExactString()
		_, errUint := strconv.ParseUint(s, 0, 64)
		_, errInt := strconv.ParseInt(s, 0, 64)
		return errUint != nil && errInt != nil
	case constant.Float:
		_, err := strconv.ParseFloat(constObj.Val().String(), 64)
		return err != nil
	}

	return false
}

// isLargeIntLiteralOperand reports whether expr is an integer literal whose value falls OUTSIDE the
// C# int32 range. convBasicLit emits such a literal with a `(nint)`/unsigned cast (it no longer fits
// a bare `int`), which makes it a non-`int` operand — so under a native-int bitwise operator
// (`uintptrMask & 0x00ffffffffff`) it is `nuint & nint` → CS0019, like a computed-const operand. An
// in-range literal (`x & 7`) is emitted bare and C#'s constant conversion fits it, so it is excluded.
func (v *Visitor) isLargeIntLiteralOperand(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)

	if !ok || lit.Kind != token.INT {
		return false
	}

	if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
		if i, exact := constant.Int64Val(tv.Value); exact {
			return i > math.MaxInt32 || i < math.MinInt32
		}

		// Value exceeds int64 (a large unsigned literal) — also outside int32.
		return true
	}

	return false
}

// isWideShiftType reports whether a C# integer type does NOT promote to `int` when used as the
// left operand of a shift — i.e. the shift is performed in that type's own width. For these,
// shifting a bare `1` (an `int` literal) overflows before any result cast, so the operand must be
// cast instead. Narrower types (uint16/byte/…) promote to `int`, so a result cast suffices.
//
// `uintptr` belongs here even though it is a golib STRUCT rather than a C# primitive: it carries a
// native-width `nuint` and declares `operator <<(uintptr, int)` over it, so a cast operand shifts at
// 64 bits exactly as `nuint` does. Omitting it sent Go's `uintptr` — alone among the wide unsigned
// types, since `uint` renders as the primitive `nuint` — down the narrow arm and cast the RESULT,
// which is the very thing this function's own comment says does not help: `1 << (UintptrSize / 2)`
// emitted `(uintptr)(1 << (int)(32))`, and C# masks an `int` shift count to five bits, so the value
// was 1. That is runtime/internal/math's `TestMulUintptr` table (`MulUintptr(1, 1) = 1, false`), and
// the same shape sits latent in runtime/mpagealloc_64bit.go's `1 << heapAddrBits` — 1<<16 where Go
// computes 2^48, silently. The neighbouring `1<<(UintptrSize/2) - 1` was always right, which is what
// made this hard to see: there the shift is an INNER node still typed `untyped int`, so
// overflowingConstLiteral's signed arm folds it whole.
func isWideShiftType(csType string) bool {
	switch csType {
	case "uint32", "uint64", "int64", "nuint", "uintptr":
		return true
	}

	return false
}

// shiftGuardWidth reports the bit width of a shift whose LEFT operand is a BASIC integer type — the
// scope in which the converter applies its Go-semantics shift guard (GoShift.Rsh/Lsh). It returns
// (basic, width, true) for an unnamed basic-integer left operand (8/16/32/64; native int/uint/uintptr
// → 64 on this target), or (nil, 0, false) otherwise. The shift's result type equals its left operand's
// type in Go, so it is read from the whole shift node. A NAMED [GoType] wrapper left operand yields a
// *types.Named (not *types.Basic) here and is deliberately OUT of scope: those keep their existing
// generated-operator emission (the current, untouched path).
func (v *Visitor) shiftGuardWidth(binaryExpr *ast.BinaryExpr) (*types.Basic, int, bool) {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Type == nil {
		return nil, 0, false
	}

	return shiftGuardWidthOfType(tv.Type)
}

// compoundShiftGuarded reports whether a compound shift-assign (`x <<= n` / `x >>= n`) takes golib's
// Go-semantics guard rather than the native C# operator, which MASKS the count. The rule is the binary shift's
// own -- an UNNAMED basic integer target (shiftGuardWidthOfType), or an integer type parameter at the narrowest
// width its constraint allows (typeParamShiftWidth), whose count shiftCountGuarded cannot prove to lie in
// [0, width) -- so the two forms of one shift can never disagree. compoundShiftForm says how it renders.
func (v *Visitor) compoundShiftGuarded(assignStmt *ast.AssignStmt) bool {
	if len(assignStmt.Lhs) != 1 || len(assignStmt.Rhs) != 1 {
		return false
	}

	lhsType := v.info.TypeOf(assignStmt.Lhs[0])

	if lhsType == nil {
		return false
	}

	width, ok := shiftTargetWidth(types.Unalias(lhsType))

	return ok && v.shiftCountGuarded(assignStmt.Rhs[0], width)
}

// shiftTargetWidth is the width compoundShiftGuarded measures a count against: a basic integer's own, or a
// type parameter's narrowest.
func shiftTargetWidth(t types.Type) (int, bool) {
	if tp, ok := t.(*types.TypeParam); ok {
		return typeParamShiftWidth(tp)
	}

	_, width, ok := shiftGuardWidthOfType(t)

	return width, ok
}

// typeParamShiftWidth reports the narrowest width of an integer type parameter's type set, the width at
// which a count first reaches Go's rule for some type argument: 8 for `~uint8 | ~uint32`. It walks the
// constraint as typeParamIsInteger does, and reports false for a set that is not all integers.
func typeParamShiftWidth(tp *types.TypeParam) (int, bool) {
	if !typeParamIsInteger(tp) {
		return 0, false
	}

	iface, _ := tp.Constraint().Underlying().(*types.Interface)
	narrowest := 0

	consider := func(t types.Type) {
		if _, width, ok := shiftGuardWidthOfType(t.Underlying()); ok && (narrowest == 0 || width < narrowest) {
			narrowest = width
		}
	}

	for i := range iface.NumEmbeddeds() {
		if union, ok := iface.EmbeddedType(i).(*types.Union); ok {
			for j := range union.Len() {
				consider(union.Term(j).Type())
			}
		} else {
			consider(iface.EmbeddedType(i))
		}
	}

	return narrowest, narrowest > 0
}

// compoundShiftForm renders a guarded compound shift-assign (compoundShiftGuarded) so the target is still
// evaluated once, in signedCompoundAssign's terms:
//   - a basic target takes golib's `ref this` twin, `x.RshAssign(n)`, as a field, a local and golib's
//     ref-returning element indexers all bind;
//   - a MAP ELEMENT has no ref: one whose map and key can be read twice is written `m[k] = m[k].Rsh(n)`, and
//     any other takes the map and its key, `m.RshAssign(key(), n)`;
//   - a TYPE PARAMETER target that can be read twice is written `x = x.Rsh(n)`; any other is passed by `ref`,
//     `GoShift.RshAssign(ref s[f()], n)`, since a `ref this` receiver of a type parameter needs a struct
//     constraint that a Go constraint never carries.
func (v *Visitor) compoundShiftForm(assignStmt *ast.AssignStmt) signedCompoundForm {
	lhs := assignStmt.Lhs[0]
	method := "Lsh"

	if assignStmt.Tok == token.SHR_ASSIGN {
		method = "Rsh"
	}

	_, typeParam := types.Unalias(v.info.TypeOf(lhs)).(*types.TypeParam)
	readTwice := isSideEffectFreeLvalue(lhs)

	index, isMap := v.mapElementTarget(lhs)

	switch {
	case (isMap || typeParam) && readTwice:
		return signedCompoundForm{operator: fmt.Sprintf(" = %s.%s(", v.convExpr(lhs, nil), method), close: true}
	case isMap:
		return signedCompoundForm{
			target:   v.convExpr(index.X, nil),
			operator: fmt.Sprintf(".%sAssign(%s, ", method, v.convExpr(index.Index, nil)),
			close:    true,
		}
	case typeParam:
		return signedCompoundForm{target: fmt.Sprintf("GoShift.%sAssign(ref %s", method, v.compoundRefTarget(lhs)), operator: ", ", close: true}
	}

	return signedCompoundForm{operator: "." + method + "Assign(", close: true}
}

// namedShiftWidth is shiftGuardWidth for a NAMED integer left operand, which shifts through its wrapper's
// generated operator rather than golib's guard: the width of its underlying basic, or (nil, 0, false). An
// UNTYPED constant left operand (`m & (1 << uint(31 - i))` on io/fs's FileMode) is out of scope: the shift arm
// re-types it through the UNDERLYING basic, `(FileMode)((uint32)1 << …)`, so its `<<` is the native operator,
// whose count must stay `int` (CS0019 on a `nuint` count) -- the same predicate as that re-typing branch.
func (v *Visitor) namedShiftWidth(binaryExpr *ast.BinaryExpr) (*types.Basic, int, bool) {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Type == nil || v.shiftsOneUntypedConst(binaryExpr) {
		return nil, 0, false
	}

	return namedShiftWidthOfType(tv.Type)
}

// namedUntypedConstShiftWidth reports a shift by a NON-constant count whose left operand is an UNTYPED constant -- a
// literal, a named untyped constant, or a computed constant over them -- and whose result type is a NAMED integer type:
// the underlying basic and its width, or (nil, 0, false). The shift arm takes golib's guard of that basic for it and
// converts the result to the named type (Limitations L21). An alias of a basic type is that basic type, not named.
func (v *Visitor) namedUntypedConstShiftWidth(binaryExpr *ast.BinaryExpr) (*types.Basic, int, bool) {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Type == nil || tv.Value != nil || aliasOfBasic(tv.Type) {
		return nil, 0, false
	}

	if !v.namedUntypedConstShiftOperand(binaryExpr) {
		return nil, 0, false
	}

	return namedShiftWidthOfType(tv.Type)
}

// namedUntypedConstShiftOperand reports whether a shift's left operand is an untyped constant in a NAMED result type's
// context: a bare literal or constant reference (isUntypedNumericConstArg, tightenedNarrowConstRef), or a computed
// constant (`bias + 1`, `-1024`) whose value is known. The predeclared contexts keep their own rules.
func (v *Visitor) namedUntypedConstShiftOperand(binaryExpr *ast.BinaryExpr) bool {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Value != nil {
		return false
	}

	if _, named := types.Unalias(tv.Type).(*types.Named); !named {
		return false
	}

	if v.shiftsOneUntypedConst(binaryExpr) {
		return true
	}

	switch ast.Unparen(binaryExpr.X).(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr:
	default:
		return false
	}

	xtv, ok := v.info.Types[binaryExpr.X]

	return ok && xtv.Value != nil
}

// namedComputedConstShiftOperand reports whether a shift's left operand is a computed untyped constant (`6 / 2`) in a
// named type's context, and rendered, its C# text, does not cast it to that type: a bitwise operator over constants and
// a constant shift have done so.
func (v *Visitor) namedComputedConstShiftOperand(binaryExpr *ast.BinaryExpr, rendered string) bool {
	if v.shiftsOneUntypedConst(binaryExpr) || !v.namedUntypedConstShiftOperand(binaryExpr) {
		return false
	}

	named := convertToCSTypeName(v.getAliasQualifiedTypeName(v.info.TypeOf(binaryExpr), false))

	return !strings.HasPrefix(strings.TrimLeft(rendered, "("), named+")")
}

// shiftsOneUntypedConst reports whether a shift's left operand is one untyped constant, a literal or a name, with or
// without a sign and parentheses: `5 << n`, `-5 << n` and `(-5) << n` mean the same.
func (v *Visitor) shiftsOneUntypedConst(binaryExpr *ast.BinaryExpr) bool {
	left := ast.Unparen(binaryExpr.X)

	return v.isUntypedNumericConstArg(left) || v.tightenedNarrowConstRef(left)
}

// namedShiftWidthOfType is namedShiftWidth for a caller holding the shifted operand's TYPE.
func namedShiftWidthOfType(t types.Type) (*types.Basic, int, bool) {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return nil, 0, false
	}

	return shiftGuardWidthOfType(named.Underlying())
}

// compoundShiftWide reports whether a compound shift-assign (`w <<= n` / `w >>= n`) on a NAMED integer
// target passes its count WIDENED (shiftCountUint64Operand) to the wrapper's wide operator rather than
// `(int)`-cast: the compound twin of the binary shift's named rule, for a count shiftCountGuarded cannot
// bound. A map-index target needs no exclusion here, since a wrapper operator binds through the indexer.
func (v *Visitor) compoundShiftWide(assignStmt *ast.AssignStmt) bool {
	if (assignStmt.Tok != token.SHL_ASSIGN && assignStmt.Tok != token.SHR_ASSIGN) || len(assignStmt.Lhs) != 1 || len(assignStmt.Rhs) != 1 {
		return false
	}

	lhsType := v.info.TypeOf(assignStmt.Lhs[0])

	if lhsType == nil {
		return false
	}

	_, width, ok := namedShiftWidthOfType(lhsType)

	return ok && v.shiftCountGuarded(assignStmt.Rhs[0], width)
}

// shiftGuardWidthOfType is shiftGuardWidth for a caller holding the shifted operand's TYPE rather than a
// binary shift node -- a compound shift-assign, whose result type is its left-hand side's.
func shiftGuardWidthOfType(t types.Type) (*types.Basic, int, bool) {
	basic, ok := t.(*types.Basic)

	if !ok || basic.Info()&types.IsInteger == 0 || basic.Info()&types.IsUntyped != 0 {
		return nil, 0, false
	}

	switch basic.Kind() {
	case types.Int8, types.Uint8:
		return basic, 8, true
	case types.Int16, types.Uint16:
		return basic, 16, true
	case types.Int32, types.Uint32:
		return basic, 32, true
	case types.Int64, types.Uint64:
		return basic, 64, true
	case types.Int, types.Uint, types.Uintptr:
		return basic, 64, true
	}

	return nil, 0, false
}

// foldedMixedConstShiftOperand renders a NON-constant shift's left operand as its constant VALUE, typed
// to the shift, when that operand is a computed constant whose untyped arithmetic mixes in a TYPED
// constant or a builtin min/max call: `(((1 << min(bits, ptrBits)) - 1) << j)` with `const bits
// uintptr`, runtime's 1.26 malloc_generated.go (17 sites) and malloc_stubs.go (1).
//
// Go types the whole constant operand from context (uintptr), but its C# rendering cannot follow: a
// typed local const emits as a local VARIABLE of its type (`uintptr bits = 5;`, C# has no const of a
// struct type), and min/max emit as calls, so `(1 << (int)min(bits, …)) - 1` is ordinary `int`
// arithmetic over non-constants. Because the operand also names an untyped constant (ptrBits),
// shiftLeftRendersAsUntypedWrapper read it as golib UntypedInt arithmetic, so neither the untyped
// retype nor the shift guard applied, and `dst & ~<int>` was CS0019. go/types holds the operand's exact
// value, so it is emitted as that value with the Go text beside it, the converter's `/* expr */ value`
// idiom for a constant C# cannot spell: `((uintptr)(/* ((1 << (min(bits, ptrBits))) - 1) */ 31))`.
//
// Scoped to the mix that breaks: an operand of untyped literals and untyped named constants alone keeps
// its existing UntypedInt rendering (UntypedIntWideShift), which untypedConstCompoundShiftOperand casts to
// the shift's type, and a literal or bare constant is not computed.
func (v *Visitor) foldedMixedConstShiftOperand(binaryExpr *ast.BinaryExpr) (string, bool) {
	tv, ok := v.info.Types[binaryExpr.X]

	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int || !v.isComputedConstOperand(binaryExpr.X) {
		return "", false
	}

	shiftType, ok := v.info.Types[binaryExpr]

	if !ok || shiftType.Value != nil {
		return "", false
	}

	basic, _, inScope := shiftGuardWidthOfType(shiftType.Type)

	if !inScope {
		return "", false
	}

	mixed := false

	ast.Inspect(binaryExpr.X, func(n ast.Node) bool {
		if mixed {
			return false
		}

		switch node := n.(type) {
		case *ast.Ident:
			if c, ok := v.info.Uses[node].(*types.Const); ok {
				if b, ok := c.Type().Underlying().(*types.Basic); ok && b.Info()&types.IsUntyped == 0 {
					mixed = true
				}
			}
		case *ast.CallExpr:
			if fun, ok := ast.Unparen(node.Fun).(*ast.Ident); ok && (fun.Name == "min" || fun.Name == "max") && v.identIsUniverseBuiltin(fun) {
				mixed = true
			}
		}

		return !mixed
	})

	if !mixed {
		return "", false
	}

	goText := strings.Join(strings.Fields(v.getPrintedNode(binaryExpr.X)), " ")
	goText = strings.ReplaceAll(goText, "*/", "* /")

	return fmt.Sprintf("((%s)(/* %s */ %s))", v.getCSharpTypeName(basic), goText, tv.Value.ExactString()), true
}

// shiftLeftRendersAsUntypedWrapper reports whether the shift's left operand renders as a golib Untyped*
// wrapper — a COMPUTED constant that references a named untyped constant (`bias - 1`, emitted as
// UntypedInt arithmetic). UntypedInt has no Rsh/Lsh overload, so such an operand reaches the basic-width
// guard only once untypedConstCompoundShiftOperand casts it to the shift's type. A bare named-const
// reference or literal is NOT a computed operand, so it stays guardable: emitGuardedShift casts it to the
// shift's resolved basic type first. Neither is a CONVERSION (`uint64(bias) << n`): it renders as a cast to
// its type, `(uint64)bias`, so the count guard applies to it as to any typed operand.
func (v *Visitor) shiftLeftRendersAsUntypedWrapper(expr ast.Expr) bool {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
		if isConversion, _ := v.isTypeConversion(call); isConversion {
			return false
		}
	}

	return v.isComputedConstOperand(expr) && v.containsUntypedNamedConstRef(expr)
}

// shiftCountGuarded reports whether the shift COUNT may reach or exceed `width` at runtime and so needs
// the Go-semantics guard. It returns false (→ native emission, unchanged) when the count is PROVABLY in
// [0, width): a constant in range (R1), a mask `y & M` whose constant `M` satisfies 0 <= M <= width-1
// (R2), or a modulo `y % M` whose constant `M` satisfies 1 <= M <= width (R3, bounding the count to
// [0, width-1]). A constant count >= width IS guarded (native masking would produce the wrong value); a
// NEGATIVE constant count is Go-illegal (a runtime panic) and left native — out of scope.
func (v *Visitor) shiftCountGuarded(right ast.Expr, width int) bool {
	// R1 — a constant count.
	if c, ok := v.constIntShiftValue(right); ok {
		if c < 0 {
			return false
		}

		return c >= int64(width)
	}

	// R2 / R3 — a masked or modulo'd count is bounded below the width. Unwrap parentheses so the
	// structural match sees `y & M` / `y % M` even when the source parenthesized the count.
	inner := right

	for {
		paren, ok := inner.(*ast.ParenExpr)

		if !ok {
			break
		}

		inner = paren.X
	}

	if bin, ok := inner.(*ast.BinaryExpr); ok {
		switch bin.Op {
		case token.AND:
			// EITHER operand a constant mask in [0, width-1] bounds the count.
			if m, ok := v.constIntShiftValue(bin.X); ok && m >= 0 && m <= int64(width)-1 {
				return false
			}

			if m, ok := v.constIntShiftValue(bin.Y); ok && m >= 0 && m <= int64(width)-1 {
				return false
			}
		case token.REM:
			// A modulo by a constant in [1, width] bounds an UNSIGNED count to [0, width-1]. A signed
			// one keeps its dividend's sign (Go's -3 % 8 is -3), so it can still be negative and
			// needs the guard, which raises Go's negative-shift panic.
			if m, ok := v.constIntShiftValue(bin.Y); ok && m >= 1 && m <= int64(width) && !v.shiftCountIsSigned(bin.X) {
				return false
			}
		}
	}

	return true
}

// boundedShiftLeavesInt32 reports whether a shift of an untyped constant by a count that is not constant, in a
// context that gives it Go `int`, can differ from the same shift in C#'s 32-bit int. Such a count reaches the native
// operator only when a mask or a modulo bounds it below the width (shiftCountGuarded answers false; an unbounded
// count takes golib's Lsh/Rsh on the cast operand), and the bare literal then left the shift in `int`:
// `x := 1 << (n & 63)` emitted `nint x = 1 << (int)(n & 63);`, which reads -2147483648 at 31, 1 at 32 and 256 at 40
// where Go reads 2147483648, 4294967296 and 1099511627776. A left shift differs when the constant shifted by the
// count's upper bound leaves int32; a right shift when the bound reaches 32 (C# masks an int's count to five bits)
// or the constant itself lies outside int32. `1 << (n & 7)` and `1000 >> (n & 31)` cannot differ and keep the
// literal as written.
func (v *Visitor) boundedShiftLeavesInt32(binaryExpr *ast.BinaryExpr) bool {
	if tv, ok := v.info.Types[binaryExpr]; !ok || tv.Value != nil {
		return false
	}

	leftTV, ok := v.info.Types[binaryExpr.X]

	if !ok || leftTV.Value == nil {
		return false
	}

	left := constant.ToInt(leftTV.Value)

	if left.Kind() != constant.Int {
		return false
	}

	inInt32 := func(val constant.Value) bool {
		i, exact := constant.Int64Val(val)

		return exact && i >= math.MinInt32 && i <= math.MaxInt32
	}

	bound, bounded := v.shiftCountUpperBound(binaryExpr.Y)

	// A count with no known bound is taken as able to reach the width.
	if !bounded || bound > 63 {
		bound = 63
	}

	if binaryExpr.Op == token.SHR {
		return bound >= 32 || !inInt32(left)
	}

	return !inInt32(constant.Shift(left, token.SHL, uint(bound)))
}

// int32ShiftMisread reports whether a shift of an untyped constant that cannot leave C#'s 32-bit int by itself
// (boundedShiftLeavesInt32 answers false for `1 << (n & 15)`) stands where C# reads it as an int all the same. There are
// two such places. Arithmetic on it runs in 32 bits until an operand is wider, so `(1 << (n & 15)) * 1000000` wrapped
// without a word: 32768000000 in Go, -1591738368 here. And a slot that takes the value's own type, an interface's or a
// type parameter's, took an int32: `any(1 << (n & 7)).(int)` failed. Where C# converts the value to an nint at once
// (`x := 1 << (n & 7)`, `x + 1<<(n&7)`, an int parameter, an index), the literal stays as Go writes it.
func (v *Visitor) int32ShiftMisread(shift *ast.BinaryExpr) bool {
	if tv, ok := v.info.Types[shift]; !ok || tv.Value != nil {
		// The place of a constant types it (untypedConstBoxCast, untypedIntGenericArgCastType).
		return false
	}

	parents := v.currentFuncParents()

	for child, parent := ast.Node(shift), parents[shift]; parent != nil; child, parent = parent, parents[parent] {
		switch node := parent.(type) {
		case *ast.ParenExpr:
			continue
		case *ast.UnaryExpr:
		case *ast.BinaryExpr:
			switch node.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				other := node.X

				if child == ast.Node(node.X) {
					other = node.Y
				}

				// A comparison widens the narrower side, unless the other one is an interface, which boxes this one.
				basic, ok := types.Unalias(v.info.TypeOf(other)).Underlying().(*types.Basic)

				return !ok || basic.Info()&types.IsInteger == 0
			case token.SHL, token.SHR:
				if child == ast.Node(node.Y) {
					return false
				}
			}
		default:
			return !v.slotIsNint(parent, child)
		}

		switch _, _, reading := v.readsAsInt32(parent.(ast.Expr)); reading {
		case int32Left:
			return true
		case int32Not:
			return false
		}
	}

	return true
}

// int32Reading is how C# computes an int expression of Go's (readsAsInt32).
type int32Reading int

const (
	int32Not  int32Reading = iota // as an nint, or it is no int
	int32Fits                     // as an int, and every value it can take is one
	int32Left                     // as an int, and it can leave 32 bits
)

// readsAsInt32 reports whether C# computes a Go int expression in its 32-bit int, and the range of its values then: it
// does where every operand is a constant within int32 or a shift of one by a bounded count. A part that can leave 32 bits
// is no int operand of the whole: int32ShiftMisread casts the shifts in it.
func (v *Visitor) readsAsInt32(expr ast.Expr) (lo, hi int64, reading int32Reading) {
	const maxMagnitude = 1 << 32

	ranged := func(values ...int64) (int64, int64, int32Reading) {
		lo, hi := slices.Min(values), slices.Max(values)

		if lo < math.MinInt32 || hi > math.MaxInt32 {
			return lo, hi, int32Left
		}

		return lo, hi, int32Fits
	}

	expr = ast.Unparen(expr)
	tv, ok := v.info.Types[expr]

	if !ok {
		return 0, 0, int32Not
	}

	if tv.Value != nil {
		if value, exact := constant.Int64Val(constant.ToInt(tv.Value)); exact && value >= math.MinInt32 && value <= math.MaxInt32 {
			return value, value, int32Fits
		}

		return 0, 0, int32Not
	}

	switch node := expr.(type) {
	case *ast.UnaryExpr:
		lo, hi, reading = v.readsAsInt32(node.X)

		if reading != int32Fits {
			return 0, 0, int32Not
		}

		switch node.Op {
		case token.ADD:
			return lo, hi, int32Fits
		case token.SUB:
			return ranged(-hi, -lo)
		case token.XOR:
			return ranged(^hi, ^lo)
		}
	case *ast.BinaryExpr:
		lo, hi, reading = v.readsAsInt32(node.X)

		if reading != int32Fits {
			return 0, 0, int32Not
		}

		if node.Op == token.SHL || node.Op == token.SHR {
			if !types.Identical(tv.Type, types.Typ[types.Int]) || v.untypedConstCompoundShiftOperand(node) {
				return 0, 0, int32Not
			}

			bound, bounded := v.shiftCountUpperBound(node.Y)

			switch {
			case !bounded || bound < 0 || bound > 31 || v.shiftCountGuarded(node.Y, 64):
				// A constant is cast for such a count, by its bound (boundedShiftLeavesInt32) or for golib's guard. Any
				// other left operand is an int still: C# masks the count to five bits, and the guard, `x.Lsh(n)`, takes
				// the overload of its receiver's type, which shifts in 32.
				if v.info.Types[node.X].Value != nil {
					return 0, 0, int32Not
				}

				return lo, hi, int32Left
			case node.Op == token.SHR:
				return ranged(lo, hi, lo>>bound, hi>>bound)
			case v.info.Types[node.X].Value != nil && v.boundedShiftLeavesInt32(node):
				return 0, 0, int32Not
			}

			return ranged(lo, hi, lo<<bound, hi<<bound)
		}

		lo2, hi2, reading2 := v.readsAsInt32(node.Y)

		if reading2 != int32Fits {
			return 0, 0, int32Not
		}

		switch node.Op {
		case token.ADD:
			return ranged(lo+lo2, hi+hi2)
		case token.SUB:
			return ranged(lo-hi2, hi-lo2)
		case token.MUL:
			return ranged(lo*lo2, lo*hi2, hi*lo2, hi*hi2)
		case token.QUO, token.REM:
			magnitude := max(-lo, hi)

			return ranged(-magnitude, magnitude)
		case token.AND, token.OR, token.XOR, token.AND_NOT:
			// The bits of two ints are an int's, signed as the wider one is.
			power := int64(1)

			for power < maxMagnitude && power <= max(-lo-1, hi, -lo2-1, hi2) {
				power <<= 1
			}

			if lo >= 0 && lo2 >= 0 {
				return ranged(0, power-1)
			}

			return ranged(-power, power-1)
		}
	}

	return 0, 0, int32Not
}

// slotIsNint reports whether parent gives child, a Go int, a place that C# declares as an nint and so converts a C# int
// to: a variable, an element, a field, a parameter, a result, an index, or an explicit conversion.
func (v *Visitor) slotIsNint(parent, child ast.Node) bool {
	isInt := func(t types.Type) bool {
		return t != nil && types.Identical(t, types.Typ[types.Int])
	}

	// The type a composite literal's element has, by its position or its key.
	elementType := func(composite *ast.CompositeLit, position int, key ast.Expr) types.Type {
		switch under := types.Unalias(v.getType(composite, false)).Underlying().(type) {
		case *types.Slice:
			return under.Elem()
		case *types.Array:
			return under.Elem()
		case *types.Map:
			return under.Elem()
		case *types.Struct:
			for i := 0; i < under.NumFields(); i++ {
				if ident, ok := key.(*ast.Ident); key == nil && i == position || ok && ident.Name == under.Field(i).Name() {
					return under.Field(i).Type()
				}
			}
		}

		return nil
	}

	switch node := parent.(type) {
	case *ast.IndexExpr:
		if child != ast.Node(node.Index) {
			return false
		}

		overMap, ok := types.Unalias(v.getType(node.X, false)).Underlying().(*types.Map)

		return !ok || isInt(overMap.Key())
	case *ast.SliceExpr:
		return child != ast.Node(node.X)
	case *ast.ValueSpec:
		return len(node.Names) == 1 && isInt(v.info.TypeOf(node.Names[0]))
	case *ast.AssignStmt:
		return len(node.Lhs) == 1 && isInt(v.info.TypeOf(node.Lhs[0]))
	case *ast.SendStmt:
		channel, ok := types.Unalias(v.getType(node.Chan, false)).Underlying().(*types.Chan)

		return ok && isInt(channel.Elem())
	case *ast.CompositeLit:
		for i, element := range node.Elts {
			if ast.Node(element) == child {
				return isInt(elementType(node, i, nil))
			}
		}
	case *ast.KeyValueExpr:
		composite, ok := v.currentFuncParents()[node].(*ast.CompositeLit)

		if !ok {
			return false
		}

		if child == ast.Node(node.Key) {
			overMap, ok := types.Unalias(v.getType(composite, false)).Underlying().(*types.Map)

			return ok && isInt(overMap.Key())
		}

		return isInt(elementType(composite, -1, node.Key))
	case *ast.ReturnStmt:
		parents := v.currentFuncParents()

		for up := parents[parent]; up != nil; up = parents[up] {
			// C# may infer a lambda's result from what it returns.
			if _, inLiteral := up.(*ast.FuncLit); inLiteral {
				return false
			}
		}

		signature, ok := v.info.TypeOf(v.currentFuncDecl.Name).(*types.Signature)

		if !ok || signature.Results().Len() != len(node.Results) {
			return false
		}

		for i, result := range node.Results {
			if ast.Node(result) == child {
				return isInt(signature.Results().At(i).Type())
			}
		}
	case *ast.CallExpr:
		if fun := v.info.Types[node.Fun]; fun.IsType() {
			_, toBasic := types.Unalias(fun.Type).Underlying().(*types.Basic)

			return toBasic
		}

		return v.argumentIsNint(node, child, isInt)
	}

	return false
}

// shiftCountUpperBound returns the largest value a shift count can take when a constant mask or modulus bounds it:
// M for `y & M` (either operand the constant), M-1 for `y % M`, and the value itself for a constant count. These
// are the forms shiftCountGuarded reads as bounded.
func (v *Visitor) shiftCountUpperBound(count ast.Expr) (int64, bool) {
	if c, ok := v.constIntShiftValue(count); ok {
		return c, c >= 0
	}

	bin, ok := ast.Unparen(count).(*ast.BinaryExpr)

	if !ok {
		return 0, false
	}

	switch bin.Op {
	case token.AND:
		best, found := int64(0), false

		for _, operand := range []ast.Expr{bin.X, bin.Y} {
			if m, ok := v.constIntShiftValue(operand); ok && m >= 0 && (!found || m < best) {
				best, found = m, true
			}
		}

		return best, found
	case token.REM:
		if m, ok := v.constIntShiftValue(bin.Y); ok && m >= 1 {
			return m - 1, true
		}
	}

	return 0, false
}

// constIntShiftValue returns the exact int64 value of an integer-constant expression, or (0, false).
// A constant too large for int64 returns false — the caller treats an out-of-range shift count as a
// large (guarded) value, which is the correct outcome.
func (v *Visitor) constIntShiftValue(expr ast.Expr) (int64, bool) {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil {
		return 0, false
	}

	val := constant.ToInt(tv.Value)

	if val.Kind() != constant.Int {
		return 0, false
	}

	return constant.Int64Val(val)
}

// emitGuardedShift renders a shift as golib's Go-semantics guard (`left.Rsh(count)` for `>>`,
// `left.Lsh(count)` for `<<`) for a count that is not provably within `basic`'s width. `leftOperand` is
// the already-converted left operand; `rawCount` is the already-converted count WITHOUT the `(int)`
// truncation the native path adds — the guard needs the count's full magnitude widened to uint64.
func (v *Visitor) emitGuardedShift(binaryExpr *ast.BinaryExpr, leftOperand, rawCount, binaryOp string, basic *types.Basic) string {
	method := "Lsh"

	if binaryOp == ">>" {
		method = "Rsh"
	}

	// LEFT operand → the method receiver. A TYPED operand already carries its width, so its natural C#
	// type selects the width-matching overload; parenthesize it only when its render is not a bare
	// primary. An UNTYPED-const (or tightened narrow-const) left operand renders as a bare C# literal
	// whose default type would bind the WRONG-width overload (`1` → int32's `Lsh`), so cast it to the
	// shift's resolved basic type first — the same width the native path's retype logic would apply.
	var receiver string

	// A type parameter's shift passes no basic: its untyped constant left operand is already ConvertToType<T>(…).
	// A computed constant over named untyped constants (`(bias + 1) << s`) renders as an UntypedInt wrapper, which has no
	// Lsh/Rsh of its own, and shifts at the shift's type in Go: cast it the same way.
	if basic != nil && (v.shiftsOneUntypedConst(binaryExpr) || v.untypedConstCompoundShiftOperand(binaryExpr) || v.namedUntypedConstShiftOperand(binaryExpr)) {
		underlyingCS := v.getCSharpTypeName(basic)

		// A CONSTANT shift is computed exactly in Go, and only its result has to fit the type. Where the
		// operand does not, the cast below cuts it down before the shift: `var hi int16 = 0x12345678 >> 16`
		// was `((int16)0x12345678).Rsh(…)`, a constant cast C# refuses (CS0221), and a literal past int32,
		// `var s int8 = 0x4000000000000000 >> 60`, was cut at run time and read 0 where Go reads 4. So the
		// operand keeps the width that holds it, the guard shifts there, and the result takes the type.
		if wide, ok := v.constShiftOperandOutsideType(binaryExpr, leftOperand, basic); ok {
			return fmt.Sprintf("(%s)(%s.%s(%s))", underlyingCS, wide, method, v.shiftCountUint64Operand(binaryExpr.Y, rawCount))
		}

		if own := v.ownConstShiftCast(underlyingCS, binaryExpr.X, leftOperand); own != "" {
			receiver = "(" + own + ")"
		} else if v.needsParentheses(binaryExpr.X) {
			receiver = fmt.Sprintf("((%s)(%s))", underlyingCS, leftOperand)
		} else {
			receiver = fmt.Sprintf("((%s)%s)", underlyingCS, leftOperand)
		}
	} else if v.needsParentheses(binaryExpr.X) || v.shiftReceiverRendersAsCast(binaryExpr.X) || v.narrowArithmeticRendersAsCast(binaryExpr.X, leftOperand) {
		// A compound expression, a Go type CONVERSION whose render is a low-precedence C# cast
		// (`uint64(1)` → `(uint64)1`), or a parenthesized narrow operand that rendered as its own
		// narrowing cast (`(int8)(a + b)`), on which a trailing `.Lsh(…)` would mis-bind to the inner
		// operand — parenthesize so the method binds to the whole converted value.
		receiver = "(" + leftOperand + ")"
	} else {
		receiver = leftOperand
	}

	return fmt.Sprintf("%s.%s(%s)", receiver, method, v.shiftCountUint64Operand(binaryExpr.Y, rawCount))
}

// constShiftOperandOutsideType reports a constant shift whose untyped left operand does not fit the
// shift's own type, and returns that operand as a guard receiver wide enough to hold it
// (constShiftReceiverAtOwnWidth).
func (v *Visitor) constShiftOperandOutsideType(binaryExpr *ast.BinaryExpr, leftOperand string, basic *types.Basic) (string, bool) {
	if tv, ok := v.info.Types[binaryExpr]; !ok || tv.Value == nil {
		return "", false
	}

	xtv, ok := v.info.Types[binaryExpr.X]

	if !ok || xtv.Value == nil || basic.Info()&types.IsInteger == 0 {
		return "", false
	}

	val := constant.ToInt(xtv.Value)

	if val.Kind() != constant.Int || constRepresentableAs(val, basic) {
		return "", false
	}

	return constShiftReceiverAtOwnWidth(leftOperand, val)
}

// constShiftLosesBitsInType reports a constant shift that has another value when its operand is cast to the shift's type first: the
// type does not hold the operand, `var v uint32 = big >> 9` with `const big = 1<<40 + 5`, which was 0, or it is a uint32 and the
// count is 32 or more, which C# takes modulo 32: with `type mode uint32` and `const small = 300`, `var m mode = small >> 40` was 1.
func (v *Visitor) constShiftLosesBitsInType(binaryExpr *ast.BinaryExpr, leftOperand string, basic *types.Basic) bool {
	if _, outside := v.constShiftOperandOutsideType(binaryExpr, leftOperand, basic); outside {
		return true
	}

	if tv, ok := v.info.Types[binaryExpr]; !ok || tv.Value == nil || binaryExpr.Op != token.SHR || basic.Kind() != types.Uint32 {
		return false
	}

	count, ok := v.constIntShiftValue(binaryExpr.Y)

	return ok && count >= 32
}

// integerLiteralOperand matches a rendered integer literal that C# reads at a width holding its value: a
// plain one (`300`, `0x12345678`), or one past int32 as the literal path writes it
// (`unchecked((nint)0x4000000000000000L)`, and `unchecked((nint)(-9223372036854775808L))` for the int64
// minimum), under an optional sign.
var integerLiteralOperand = regexp.MustCompile(`^[-+]?(?:unchecked\(\(nint\))?(?:0[xXbB][0-9a-fA-F_]+|[0-9][0-9_]*|\(-[0-9]+L\))L?\)?$`)

// constShiftReceiverAtOwnWidth renders a constant shift's left operand as a receiver for golib's shift
// guard at a width that holds its whole value. An integer literal already renders at one. Anything else,
// a named untyped constant above all, whose golib wrapper narrows without a check, is cast to the 64-bit
// type that holds the value.
func constShiftReceiverAtOwnWidth(leftOperand string, val constant.Value) (string, bool) {
	if integerLiteralOperand.MatchString(leftOperand) {
		return "(" + leftOperand + ")", true
	}

	if _, exact := constant.Int64Val(val); exact {
		return "((int64)(" + leftOperand + "))", true
	}

	if _, exact := constant.Uint64Val(val); exact {
		return "((uint64)(" + leftOperand + "))", true
	}

	return "", false
}

// constRshMaskedReceiver reports a constant `>>` of an integer or rune literal by a count that reaches
// width, the width C# would shift it at, and returns the literal as a receiver for golib's guard. Go
// computes a constant shift exactly, so `300 >> 40` is 0, while C# masks the count to the operand's
// width and reads `300 >> 8`. A width of 0 means the literal's own: 32 bits, or 64 where its value needs
// them. A named untyped constant is not this case, since its golib wrapper shifts by any count.
func (v *Visitor) constRshMaskedReceiver(binaryExpr *ast.BinaryExpr, leftOperand string, width int64) (string, bool) {
	if binaryExpr.Op != token.SHR {
		return "", false
	}

	if tv, ok := v.info.Types[binaryExpr]; !ok || tv.Value == nil {
		return "", false
	}

	literal := ast.Unparen(binaryExpr.X)

	if unary, isUnary := literal.(*ast.UnaryExpr); isUnary && (unary.Op == token.SUB || unary.Op == token.ADD) {
		literal = ast.Unparen(unary.X)
	}

	if basicLit, isBasicLit := literal.(*ast.BasicLit); !isBasicLit || (basicLit.Kind != token.INT && basicLit.Kind != token.CHAR) {
		return "", false
	}

	xtv, ok := v.info.Types[binaryExpr.X]

	if !ok || xtv.Value == nil {
		return "", false
	}

	val := constant.ToInt(xtv.Value)

	if val.Kind() != constant.Int {
		return "", false
	}

	count, ok := v.constIntShiftValue(binaryExpr.Y)

	if !ok {
		return "", false
	}

	if width == 0 {
		width = 64

		if i, exact := constant.Int64Val(val); exact && i >= math.MinInt32 && i <= math.MaxUint32 {
			width = 32
		}
	}

	if count < width {
		return "", false
	}

	return constShiftReceiverAtOwnWidth(leftOperand, val)
}

// shiftReceiverRendersAsCast reports whether a shift's left operand renders as a leading C# cast — a Go
// type CONVERSION (`T(x)` → `(T)x`) — so it needs parenthesizing before a trailing `.Rsh`/`.Lsh` (a cast
// binds looser than member access, so `(T)x.Rsh(…)` would apply to `x`, not `(T)x`).
func (v *Visitor) shiftReceiverRendersAsCast(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	return ok && v.callExprIsTypeConversion(call)
}

// literalShiftCount reports whether a compound shift-assign's count is a constant rendered as a plain integer
// literal within C#'s int range: decimal, or hex or binary as Go wrote it, the forms C# reads as the same value. C#
// already takes such a literal as the `int` its compound shift wants, so the `(int)(N)` cast is dropped and the count
// reads as Go writes it (visual-parity train #27; seat A of the next train): `x <<= 3`, `w >>= 0x8`. Both are the
// same IL. A NAMED-numeric target takes the bare literal too: its wrapper's generated `operator <<(T, int)` binds an
// int literal exactly, ahead of the wide uint64/int64 overloads (batch 43), as the binary form `w << 4` already
// does. A TYPE-PARAMETER target takes it below the narrowest width its type set holds (typeParamShiftWidth), a count
// in [0, width) for every type argument. No target reaches here with a constant count at or past its width: the
// guard (generic, for a type parameter), or a named wrapper's wide operator, takes that count first.
func (v *Visitor) literalShiftCount(lhs, rhs ast.Expr, rendered string) bool {
	tv, ok := v.info.Types[rhs]

	if !ok || tv.Value == nil {
		return false
	}

	value, exact := constant.Int64Val(constant.ToInt(tv.Value))

	if !exact || value < 0 || value > math.MaxInt32 || !rendersAsIntLiteral(rendered, value) {
		return false
	}

	switch target := types.Unalias(v.info.TypeOf(lhs)).(type) {
	case *types.TypeParam:
		width, ok := typeParamShiftWidth(target)
		return ok && value < int64(width)
	case nil:
		return false
	}

	return true
}

// rendersAsIntLiteral reports whether a rendered shift count is a plain integer literal whose value C# reads the same
// as Go: canonical decimal, or a `0x`/`0b` literal. A leading-zero octal is not one (C# has no octal literal and
// reads `010` as ten), nor is a literal with digit separators.
func rendersAsIntLiteral(rendered string, value int64) bool {
	if rendered == strconv.FormatInt(value, 10) {
		return true
	}

	if len(rendered) < 3 || rendered[0] != '0' || strings.ContainsRune(rendered, '_') {
		return false
	}

	switch rendered[1] {
	case 'x', 'X', 'b', 'B':
		parsed, err := strconv.ParseInt(rendered, 0, 64)
		return err == nil && parsed == value
	}

	return false
}

// shiftCountUint64Operand renders the shift count widened for the guard, so its FULL magnitude is seen
// before the width comparison (a computed count such as `64 - n` that unsigned-wraps stays huge). An
// unsigned count widens to uint64. A SIGNED count widens to int64 instead (`(int64)(n)`), which binds
// golib's signed-count GoShift overloads: a count below zero raises Go's runtime error "negative shift
// amount", as runtime.panicshift does, where a uint64 widening would read it as huge and yield 0. A
// count already typed uint64 or native uint widens implicitly and is passed through unwrapped; a NAMED
// numeric count's `num:` wrapper converts to every basic numeric, so it takes the one cast `(int64)(c)`,
// while one without those operators (namedNumericConvertsDirectly) is routed through its underlying,
// `(int64)(sbyte)(c)`; a numeric TYPE PARAMETER goes through the ConvertToUInt64 bridge — all mirroring
// intCastOperand. A type-parameter count stays unsigned-widened: its sign is not known when converting.
func (v *Visitor) shiftCountUint64Operand(expr ast.Expr, converted string) string {
	if !v.shiftCountNeedsWiden(expr) {
		return converted
	}

	width := "uint64"

	if v.shiftCountIsSigned(expr) {
		width = "int64"
	}

	if named, ok := v.getType(expr, false).(*types.Named); ok && !namedNumericConvertsDirectly(named) {
		if basic, ok := named.Underlying().(*types.Basic); ok && basic.Info()&types.IsNumeric != 0 {
			return fmt.Sprintf("(%s)(%s)(%s)", width, v.getCSharpTypeName(basic), converted)
		}
	}

	if tp, ok := types.Unalias(v.getType(expr, false)).(*types.TypeParam); ok && typeParamIsInteger(tp) {
		return fmt.Sprintf("builtin.ConvertToUInt64<%s>(%s)", v.getCSharpTypeName(tp), converted)
	}

	return castOf(width, converted)
}

// shiftCountIsSigned reports whether a shift count is a non-constant signed integer, the one kind of
// count Go must check for a negative value at run time. A constant count is never negative here: Go
// rejects a negative constant count when compiling.
func (v *Visitor) shiftCountIsSigned(expr ast.Expr) bool {
	if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
		return false
	}

	t := v.getExprType(expr)

	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsInteger != 0 && basic.Info()&types.IsUnsigned == 0
}

// shiftCountNeedsWiden reports whether a shift count needs widening for the guard — true unless the count
// is already typed uint64 or native uint, which convert to the uint64 parameter implicitly (so their
// emitted form is passed through unwrapped).
func (v *Visitor) shiftCountNeedsWiden(expr ast.Expr) bool {
	t := v.getExprType(expr)

	if t == nil {
		return true
	}

	if basic, ok := t.Underlying().(*types.Basic); ok {
		switch basic.Kind() {
		case types.Uint64, types.Uint:
			return false
		}
	}

	return true
}

// concreteNumericCSType returns the C# name of a concrete (non-untyped) numeric type's UNDERLYING
// basic type, or "". The underlying (e.g. `uint8` for a named `Tag uint8`) is used so an
// untyped-const cast is `(uint8)c`, not `(Tag)c`: an UntypedInt wrapper converts to the basic type
// in one step, then the basic type converts to the named type implicitly — `(Tag)c` would need two
// user-defined conversions and is rejected (CS0030). Basic types are their own underlying.
// aliasOfBasic reports whether t is an alias whose target is a basic type (`type ui = uintptr`).
func aliasOfBasic(t types.Type) bool {
	if _, isAlias := t.(*types.Alias); !isAlias {
		return false
	}

	_, isBasic := types.Unalias(t).(*types.Basic)

	return isBasic
}

// foldedLongLiteral matches a constant folded to a `long` literal, with or without parentheses.
var foldedLongLiteral = regexp.MustCompile(`^\(*[0-9]+L\)*$`)

// complementsAsSigned reports whether the constant right operand of `&^`, rendered, is a signed constant to C#: a
// literal, or arithmetic of literals alone whose rendering has neither the cast to the result's type nor an unsigned
// literal. Its complement is a negative `int` or `long`, which converts to no unsigned 64-bit type.
func (v *Visitor) complementsAsSigned(expr ast.Expr, rendered, resultType string) bool {
	if _, isLit := expr.(*ast.BasicLit); isLit {
		return true
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || strings.Contains(rendered, "UL") {
		return false
	}

	// Named constants folded to their value past int32, `one &^ (big - 1)`
	if foldedLongLiteral.MatchString(rendered) {
		return true
	}

	literals := true

	ast.Inspect(expr, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr, *ast.BasicLit:
		default:
			literals = false
		}

		return literals
	})

	return literals && !strings.HasPrefix(strings.TrimLeft(rendered, "("), resultType+")")
}

// namedOverWideUnsigned reports whether t is a NAMED type (not an alias) over uint64, uint or uintptr.
func (v *Visitor) namedOverWideUnsigned(t types.Type) bool {
	if _, isNamed := types.Unalias(t).(*types.Named); !isNamed {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && (basic.Kind() == types.Uint64 || basic.Kind() == types.Uint || basic.Kind() == types.Uintptr)
}

func (v *Visitor) concreteNumericCSType(t types.Type) string {
	if t == nil {
		return ""
	}

	if basic, ok := t.Underlying().(*types.Basic); ok {
		if basic.Info()&types.IsNumeric != 0 && basic.Info()&types.IsUntyped == 0 {
			// A NAMED type over uintptr takes the cast to the NAMED type, not the underlying:
			// golib `uintptr` is a STRUCT with its own operators plus implicit conversions to
			// nuint, so `Errno - (uintptr)c` leaves multiple built-in candidates (CS0034 —
			// syscall Errno.Error). The named wrapper's UintptrBridgeOperators provide the
			// one-step UntypedInt conversion (`(Errno)APPLICATION_ERROR`), and the named type's
			// single predefined-type conversion (nuint) then binds unambiguously. Non-uintptr
			// named types keep the underlying cast (`(Tag)c` would be CS0030 — see above).
			if _, isNamed := t.(*types.Named); isNamed && basic.Kind() == types.Uintptr {
				return convertToCSTypeName(v.getAliasQualifiedTypeName(t, false))
			}

			return convertToCSTypeName(v.getAliasQualifiedTypeName(t.Underlying(), false))
		}
	}

	return ""
}

// constOperandCSType is the type a named constant is cast to beside a value of type t: concreteNumericCSType, except that a
// named complex type is cast to itself, since its wrapper converts from UntypedComplex and has the operators of its own.
func (v *Visitor) constOperandCSType(t types.Type) string {
	if tn := v.concreteNumericCSType(t); tn != "complex64" && tn != "complex128" {
		return tn
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(types.Unalias(t), false))
}

// overflowingConstLiteral renders a constant integer expression as its value where C# does not compute the operators as Go does
// (constPastItsWidth), or refuses them (refusedConstOperators), or "".
func (v *Visitor) overflowingConstLiteral(expr ast.Expr) string {
	if lit := v.constPastItsWidth(expr); lit != "" {
		return lit
	}

	return v.refusedConstOperators(expr)
}

// refusedConstOperators renders the value of a constant whose operators C# refuses (constOperatorsAreRefused), in its type, or "".
func (v *Visitor) refusedConstOperators(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || !v.constOperatorsAreRefused(expr, tv.Type, basic) {
		return ""
	}

	val := constant.ToInt(tv.Value)

	if basic.Info()&types.IsUnsigned != 0 {
		return v.foldedUnsignedConst(tv.Type, basic, v.getCSharpTypeName(basic), val)
	}

	csType := convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false))

	if named, isNamed := types.Unalias(tv.Type).(*types.Named); isNamed {
		csType = v.scopeCheckedCSTypeName(named)
	}

	return "(" + csType + ")(" + val.ExactString() + "L)"
}

// constPastItsWidth reports the folded literal form of a SIGNED compile-time integer constant
// expression whose value falls OUTSIDE the C# int32 range, or "" otherwise. C# evaluates an operator
// expression like `1 << 63` or `12345 * 1000000000` in int32 and overflows at compile time in checked
// mode (CS0220), whereas Go evaluates the constant in its (64-bit) type; emitting the folded value
// (`9223372036854775807L`) computes it correctly. A fold whose type is Go `int` additionally carries
// its own `(nint)(…)` cast — see the typed-int arm below. Scope notes:
//   - Restricted to SIGNED targets: an unsigned constant shift already emits with a width-cast operand
//     (`(uint64)1 << 40`) from the named-numeric path, so folding it would needlessly lose the readable
//     `1<<40` form. The signed builtin-int64 path is the one that lacks the width cast and overflows.
//   - In-range constants return "" so ordinary constant arithmetic keeps its readable operator form;
//     this only fires on the overflow cases — EXCEPT when an operand has no 64-bit materialization at
//     all (see unrepresentable below), where the operator form cannot be emitted at any magnitude.
func (v *Visitor) constPastItsWidth(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsInteger == 0 {
		return ""
	}

	val := constant.ToInt(tv.Value)

	if val.Kind() != constant.Int {
		return ""
	}

	// An operand with NO 64-bit materialization forces the fold whatever the whole value's
	// magnitude: unlike the overflow cases, the operator form there does not merely compute in the
	// wrong width — it THROWS at run time (see constExprHasBeyondUint64UntypedConstRef).
	unrepresentable := v.constExprHasBeyondUint64UntypedConstRef(expr)

	if basic.Info()&types.IsUnsigned != 0 {
		// UNSIGNED targets normally keep the readable operator form: a TYPED unsigned constant
		// shift emits with a width-cast operand (`(uint64)1 << 40`) from the retype path below,
		// an int64-range untyped constant subtree is folded by the SIGNED arm when recursion
		// reaches it (`(281474976710655L)` in runtime mranges), and a named-const reference
		// renders via its Untyped* wrapper. The one unfixable shape is an untyped constant
		// OPERATOR subtree whose value exceeds int64 entirely (`1 << 63` nested inside
		// `(1 << 63) - 1` — go/types lands the uint64 conversion on the outermost node, so the
		// inner shift stays untyped, no width cast reaches it, and C# computes it in int32:
		// math/rand Int63n, CS0220). Fold exactly those trees, under uint64 or a native-width
		// target (uint/uintptr → nuint).
		// `uintptr` is a golib STRUCT distinct from `nuint` (golib/uintptr.cs), so Go uintptr and
		// Go uint render under different names for the same native width; both are in scope.
		csType := v.getCSharpTypeName(basic)

		if v.unsignedConstShiftNeedsFold(expr, tv.Type, basic, val) {
			return v.foldedUnsignedConst(tv.Type, basic, csType, val)
		}

		// A NARROWER unsigned target with an operand past 64 bits (`var u uint8 = mask & 200`) folds with its own cast, as a
		// narrower signed one does below: the operand's cast to the width throws at run time.
		if unrepresentable && isUnsignedNarrowerThan64(basic.Kind()) {
			u, exact := constant.Uint64Val(val)

			if !exact {
				return ""
			}

			target := csType

			if named, isNamed := types.Unalias(tv.Type).(*types.Named); isNamed {
				target = v.scopeCheckedCSTypeName(named)
			}

			return "(" + target + ")(" + strconv.FormatUint(u, 10) + "UL)"
		}

		// A NARROWER unsigned target (uint8/16/32) is folded too, and for a reason the wider
		// arms never meet: the operator form's own OPERAND overflows. `1<<32 - 2` against a
		// `uint32` slot emitted `4294967296L - 2` — the literal path widens the beyond-int32
		// operand to `long` (correctly, in isolation), and C# has no implicit `long`→`uint`
		// conversion, so the assignment fails with CS0266 even though the FOLDED value fits the
		// target exactly. The second darwin census surfaced it in os/user's
		// `*_C_pw_uidp(&sp) = 1<<32 - 2` (`_C_uid_t = uint32`), which is Go's own negative-test
		// constant. Folding first and casting the RESULT is what makes it representable, in the
		// same parenthesized form the other arms use.
		// The target must be a PLAIN basic type, not a named/aliased one over the same underlying:
		// `basic` here is the UNDERLYING, so `fs.FileMode` (a named uint32) reaches this arm looking
		// exactly like `uint32`, and folding it erased the type on every mode expression in the
		// corpus (`(fs.FileMode)(fs.ModeDir | 365)` → `unchecked((uint32)(2147484013UL))`). A named
		// target already has its own arm below, which carries the type in the fold — that is where
		// it belongs, and the operand-overflow condition is not a reason to steal it.
		// An ALIAS to a basic type counts as plain: `type _C_uid_t = uint32` has no distinct C#
		// type to erase (it emits as the primitive itself), which is exactly the target shape the
		// darwin census failed on. A NAMED type does have one, and keeps its own arm.
		// Every LEAF an int32-range integer literal and the operators `+ - *` only, while the
		// whole value lies outside int32: C# evaluates such a tree in `int` and rejects it at
		// compile time (CS0220), where Go evaluates it exactly in the target type —
		// `var f uint32 = 0x7fffffff + 1`, `var w uint64 = 0x7fffffff * 4`. No operand is
		// widened (each leaf fits int), so neither the operand-overflow nor the beyond-int64
		// condition sees it. The fold is the only form that computes the value, and a tree of
		// bare literals has no names to lose.
		//
		// The same holds one literal class up, where a leaf past int32 renders as a `uint` literal and
		// the value lies past uint32: `var h uint64 = 0xffffffff * 0xffffffff` and
		// `var sum uint64 = 4000000000 + 4000000000` emitted `uint` arithmetic that overflows (CS0220).
		// See uintLiteralArithmeticOverflowsUint32.
		smallLiteralOverflow := v.smallLiteralArithmeticOverflowsInt32(expr, val) || v.uintLiteralArithmeticOverflowsUint32(expr, val) ||
			v.literalStepLosesBitsInInt32(expr)

		targetIsPlainBasic := false

		switch target := tv.Type.(type) {
		case *types.Basic:
			targetIsPlainBasic = true
		case *types.Alias:
			_, targetIsPlainBasic = target.Rhs().Underlying().(*types.Basic)
		}

		// A tree referencing NAMED constants is left alone: those render through their Untyped*
		// wrappers, which is how every wider arm already preserves them, and folding erases the
		// names the Go source is written in — math/bits' `x>>1 & (m0 & m)` became
		// `unchecked((uint32)(1431655765UL))`, arithmetic no reader can follow back to `m0`. The
		// shape that genuinely needs the fold is a LITERAL expression whose operand overflows
		// int32 (image/color's `uint32(1<<32 - 1)`), and it has no names to lose.
		if targetIsPlainBasic && !v.containsUntypedNamedConstRef(expr) &&
			(csType == "uint8" || csType == "uint16" || csType == "uint32") {
			u, exact := constant.Uint64Val(val)

			if !exact {
				return ""
			}

			// ONLY when an OPERAND overflows int32. That is what forces the literal path to widen
			// it to `long`, which is what C# then refuses to convert to a narrower unsigned target
			// (CS0266) — `1<<32 - 2` against `_C_uid_t = uint32`. Every other narrow-unsigned
			// constant keeps the readable operator form it has today, and MUST: folding them all
			// flattened 754 sites across 157 files in a three-target regen, including named-type
			// expressions whose identity is the point (os's `ModeDevice | ModeCharDevice` became a
			// bare `unchecked((uint32)(69206016UL))`, losing the FileMode). Measured, reverted, and
			// narrowed to the shape that actually fails — the coordinator's "stop rather than widen
			// silently" clause, applied to my own fix.
			if !v.constExprOperandExceeds(expr, math.MaxUint32) && !smallLiteralOverflow && !v.constExprHasMaskedShift(expr) {
				return ""
			}

			return "unchecked((" + csType + ")(" + strconv.FormatUint(u, 10) + "UL))"
		}

		// A NAMED narrow-unsigned target takes the same small-literal fold, carrying its type in the
		// `(T)(…)` shape the signed named arm uses: `var nm mode = 0x7fffffff + 1` with
		// `type mode uint32`. Only the small-literal shape reaches here; the operand-overflow fold
		// above stays plain-basic-only, for the reasons given there.
		//
		// So does a STEP no C# operator can take: an untyped operator subexpression past int64
		// (`var m mode = (1 << 64) >> 40`), which emitted `(1 << 64) >> (uint64)40`, an `int` shifted
		// by a `ulong` (CS0019). No named constant can hold such a step, so no name is lost.
		//
		// And so does a tree of integer literals alone with an operand past uint32, the shape the
		// plain-basic arm above folds: `var k Kind = (1 << 40) >> 38` with `type Kind uint8` emitted
		// `(1099511627776L) >> (uint64)38`, a `long` shifted by a `ulong` (CS0019). A tree of bare
		// literals has no names to lose, which is the reason the plain arm keeps named targets out.
		literalOperandOverflow := constExprIsIntLiteralArithmetic(expr) && v.constExprOperandExceeds(expr, math.MaxUint32)

		if (smallLiteralOverflow || literalOperandOverflow || v.constExprHasUnrenderableLiteralStep(expr)) && (csType == "uint8" || csType == "uint16" || csType == "uint32") {
			if named, isNamed := tv.Type.(*types.Named); isNamed {
				if u, exact := constant.Uint64Val(val); exact {
					return "(" + v.scopeCheckedCSTypeName(named) + ")(" + strconv.FormatUint(u, 10) + "UL)"
				}
			}

			return ""
		}

		if csType != "uint64" && csType != "nuint" && csType != "uintptr" {
			return ""
		}

		if !unrepresentable && !v.constExprHasBeyondInt64UntypedOperatorSubexpr(expr) && !smallLiteralOverflow && !v.constExprHasMaskedShift(expr) {
			return ""
		}

		u, exact := constant.Uint64Val(val)

		if !exact {
			return ""
		}

		lit := strconv.FormatUint(u, 10) + "UL"

		// `nuint` has NO implicit conversion from `ulong`, so a native-width target carries the
		// narrowing cast in the fold itself — the same rule (and the same parenthesized
		// `(nuint)(…)` form wholeExprIsCastOfType recognizes, so enclosing paths do not re-wrap)
		// as the `types.Int`/`(nint)(…)` arm below. This also covers a NAMED type over uintptr
		// with no further synthesis: `nuint` converts implicitly to its [GoType] wrapper, so
		// math/big's `nat{…, 1 + 1<<(_W-1), _M ^ (1 << (_W - 1))}` — where the untyped `1 << 63`
		// subtree exceeds int64 and C# would otherwise compute the element in int32 (CS0029 +
		// CS0019, int_test.go's TestQuoStepD6) — lands as a `Word` element of the exact value.
		// The cast is spelled `nuint` for BOTH native-width targets: it is the primitive C# native
		// unsigned type, and it converts implicitly to golib's `uintptr` struct and to a [GoType]
		// wrapper over uintptr alike, so one spelling covers uint, uintptr and named types over
		// either without the fold having to name the target.
		if csType != "uint64" {
			lit = uncheckedIfBeyond32Bit("nuint", lit, u > math.MaxUint32)
		}

		return v.castToNamedType(expr, tv.Type, lit)
	}

	i, exact := constant.Int64Val(val)

	if !exact {
		return ""
	}

	if i >= math.MinInt32 && i <= math.MaxInt32 {
		// In range — keep the readable operator form, unless an operand has no 64-bit
		// materialization (`mask & 7` with `const mask = 1<<80 - 1`): the wrapper's cast to a width
		// throws. It folds at every signed width, a narrower one with its own cast.
		//
		// The second forced fold is a STEP the operator form cannot take: an untyped operator
		// subexpression past int64 (`(1 << 100) >> 98`, `(1 << 64) % 1000`), which no literal or cast
		// can render, so C# shifted an int32 `1` by a masked count and printed 0 where Go prints 4.
		// The value is Go's, exact, and it folds at every signed width. A step that fits int64 is
		// folded to a 64-bit literal on its own when recursion reaches it, and the operators around it
		// stay (`(1 << 40) >> 38` renders `(1099511627776L) >> 38`).
		//
		// A bitwise operator over such an operand folds as an UNTYPED int too, `x << (big & 63)` with `const big = 1 << 70`: its
		// result is cast to UntypedInt, which has no conversion from a BigInteger (CS0030).
		if !v.constExprHasUnrenderableLiteralStep(expr) && !(unrepresentable && (basic.Info()&types.IsUntyped == 0 || isBitwiseExpr(expr))) {
			return ""
		}

		if basic.Info()&types.IsUntyped == 0 {
			if plain, isPlain := types.Unalias(tv.Type).(*types.Basic); isPlain {
				switch plain.Kind() {
				case types.Int8, types.Int16, types.Int32:
					// A narrower signed target carries its own width: the value is in range, so the
					// constant cast is legal, and an `any` slot boxes Go's type
					return "(" + convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)) + ")(" + strconv.FormatInt(i, 10) + "L)"
				}
			}
		}
	}

	lit := strconv.FormatInt(i, 10) + "L"

	// A constant TYPED Go `int` lands in a C# `nint` context, which has NO implicit conversion
	// from `long` — a bare fold fails loudly at every non-assignment use (strings' SplitN table
	// element `math.MaxInt / 4` emitted `2305843009213693951L` against the `n int` field,
	// CS1503). Carry the narrowing cast in the fold itself, in the parenthesized `(nint)(…)`
	// form nativeIntConstCastType recognizes (wholeExprIsCastOfType), so the assignment path
	// does not re-wrap and those sites stay byte-identical. The value always fits — nint is
	// 64-bit on all supported platforms — and the runtime conversion is unchecked by default.
	// An UNTYPED-int subtree keeps the bare `L` form (kind UntypedInt — its enclosing context
	// supplies the conversion), as does an int64 target (`long` is already exact).
	if basic.Kind() == types.Int {
		native := uncheckedIfBeyond32Bit("nint", lit, i > math.MaxInt32 || i < math.MinInt32)

		// A NAMED type over int keeps its name, as every other named integer type does below: `any(big | 1)` with
		// `const big Size = 1 << 40` held an int.
		if named, isNamed := types.Unalias(tv.Type).(*types.Named); isNamed {
			return "(" + v.scopeCheckedCSTypeName(named) + ")" + native
		}

		return native
	}

	// A constant of a NAMED integer type folds to a bare basic literal, which DROPS the Go type:
	// `8 * time.Hour` became `28800000000000L`, a C# `long`, so `(8 * time.Hour).Seconds()` had no
	// receiver (CS1929) and `d := 8 * time.Hour` inferred `long` — the silent half, since a `long`
	// prints as its digit count where a Duration prints `8h0m0s`. Carry the type in the fold, in the
	// same parenthesized `(T)(…)` shape the native-int arm above uses (wholeExprIsCastOfType reads it,
	// so enclosing paths do not re-wrap). The [GoType] wrapper converts implicitly from its underlying,
	// so the cast is always legal, and the Go source's own parentheses around a method-call receiver
	// keep the postfix `.M()` binding to the cast rather than to the literal.
	if named, isNamed := tv.Type.(*types.Named); isNamed {
		return "(" + v.scopeCheckedCSTypeName(named) + ")(" + lit + ")"
	}

	return lit
}

// isUnsignedNarrowerThan64 reports whether kind is uint8, uint16 or uint32.
func isUnsignedNarrowerThan64(kind types.BasicKind) bool {
	return kind == types.Uint8 || kind == types.Uint16 || kind == types.Uint32
}

// isBitwiseExpr reports whether expr is, below its parentheses, one of `&`, `|`, `^` and `&^` over two operands.
func isBitwiseExpr(expr ast.Expr) bool {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)

	if !ok {
		return false
	}

	switch binary.Op {
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		return true
	}

	return false
}

// smallLiteralArithmeticOverflowsInt32 reports whether a constant expression is built only of
// int32-range integer literals (or float literals holding such an integer) joined by `+`, `-`, `*`
// (with parentheses and unary `+`/`-`) and its value lies outside int32. That is exactly the set C#
// evaluates in `int` and refuses as a compile-time overflow (CS0220). A shift, any other operator, a named constant or a conversion
// anywhere in the tree answers false: each of those already has its own emission route.
func (v *Visitor) smallLiteralArithmeticOverflowsInt32(expr ast.Expr, val constant.Value) bool {
	if i, exact := constant.Int64Val(val); exact && i >= math.MinInt32 && i <= math.MaxInt32 {
		return false
	}

	var onlySmallLiterals func(e ast.Expr) bool

	onlySmallLiterals = func(e ast.Expr) bool {
		switch node := e.(type) {
		case *ast.ParenExpr:
			return onlySmallLiterals(node.X)
		case *ast.UnaryExpr:
			return (node.Op == token.ADD || node.Op == token.SUB) && onlySmallLiterals(node.X)
		case *ast.BinaryExpr:
			return (node.Op == token.ADD || node.Op == token.SUB || node.Op == token.MUL) &&
				onlySmallLiterals(node.X) && onlySmallLiterals(node.Y)
		case *ast.BasicLit:
			// A float literal with an integer value counts: under the integer target it renders as
			// the same `int` literal (`123456789.0 * 1000` emits `123456789 * 1000`).
			if node.Kind != token.INT && node.Kind != token.FLOAT {
				return false
			}

			tv, ok := v.info.Types[node]

			if !ok || tv.Value == nil {
				return false
			}

			lit := constant.ToInt(tv.Value)

			if lit.Kind() != constant.Int {
				return false
			}

			i, exact := constant.Int64Val(lit)

			return exact && i >= math.MinInt32 && i <= math.MaxInt32
		}

		return false
	}

	if _, isBinary := ast.Unparen(expr).(*ast.BinaryExpr); !isBinary {
		return false
	}

	return onlySmallLiterals(expr)
}

// uintLiteralArithmeticOverflowsUint32 reports whether a constant expression is `+`, `-` or `*` over
// operands that render in 32 bits, at least one of them through a `uint` literal, and its value lies
// past uint32. Under an unsigned target a literal past int32 that fits uint32 renders as a `uint`
// literal (`0xffffffffU`, `4000000000U`), C# then computes the operator in `uint`, and refuses the
// overflow at compile time (CS0220): `var h uint64 = 0xffffffff * 0xffffffff`. It is
// smallLiteralArithmeticOverflowsInt32's condition one literal class up.
//
// An operand renders in 32 bits when it is an integer literal within uint32, or a tree of such
// literals under `+ - *` whose value lies within int32. A nested step outside int32 is not one: the
// signed arm of overflowingConstLiteral folds it to a 64-bit literal when recursion reaches it, and
// the enclosing operator then computes in 64 bits (`4000000000 + 4000000000 - 4000000000` renders
// `8000000000L - 4000000000U`, which C# accepts). A shift, any other operator, a named constant or a
// conversion answers false: each has its own emission route.
func (v *Visitor) uintLiteralArithmeticOverflowsUint32(expr ast.Expr, val constant.Value) bool {
	if u, exact := constant.Uint64Val(val); !exact || u <= math.MaxUint32 {
		return false
	}

	root, isBinary := ast.Unparen(expr).(*ast.BinaryExpr)

	if !isBinary || root.Op != token.ADD && root.Op != token.SUB && root.Op != token.MUL {
		return false
	}

	hasUintLiteral := false

	var rendersIn32Bits func(e ast.Expr, nested bool) bool

	rendersIn32Bits = func(e ast.Expr, nested bool) bool {
		switch node := e.(type) {
		case *ast.ParenExpr:
			return rendersIn32Bits(node.X, nested)
		case *ast.BinaryExpr:
			if node.Op != token.ADD && node.Op != token.SUB && node.Op != token.MUL {
				return false
			}

			if nested {
				tv, ok := v.info.Types[node]

				if !ok || tv.Value == nil {
					return false
				}

				if i, exact := constant.Int64Val(constant.ToInt(tv.Value)); !exact || i < math.MinInt32 || i > math.MaxInt32 {
					return false
				}
			}

			return rendersIn32Bits(node.X, true) && rendersIn32Bits(node.Y, true)
		case *ast.BasicLit:
			if node.Kind != token.INT {
				return false
			}

			tv, ok := v.info.Types[node]

			if !ok || tv.Value == nil {
				return false
			}

			u, exact := constant.Uint64Val(constant.ToInt(tv.Value))

			if !exact || u > math.MaxUint32 {
				return false
			}

			if u > math.MaxInt32 {
				hasUintLiteral = true
			}

			return true
		}

		return false
	}

	return rendersIn32Bits(root, false) && hasUintLiteral
}

// literalStepLosesBitsInInt32 reports whether a constant expression of integer literals has a step past int32 that C#
// computes in `int` although the value belongs to an unsigned type. In `4096*15<<16` the product is an `int`, so C# shifts it as
// one and drops the high bits with no error: the constant is negative, and a uint32 compared with it is never equal to it. In
// `7%0xff<<30`, `(8<<10)<<26` and `0x7fffffff*(8<<9)` it is the same. A literal shifted by itself is no such step, since it carries
// the type (`(uint32)3 << 30`), nor is a step beside an operand that is a `long` already (`1<<40 - 1`), and an expression of `+`,
// `-` and `*` alone is one for the two predicates above.
func (v *Visitor) literalStepLosesBitsInInt32(expr ast.Expr) bool {
	if !constExprIsIntLiteralArithmetic(expr) || isBitwiseExpr(expr) {
		return false
	}

	shifts, loses := false, false

	v.literalsAreWide(expr, func(step *ast.BinaryExpr, wide bool) {
		switch step.Op {
		case token.ADD, token.SUB, token.MUL:
		default:
			shifts = true
		}

		loses = loses || !wide && v.constValueExceeds(step, math.MaxInt32)
	})

	return shifts && loses
}

// constValueExceeds reports whether a constant is greater than limit, or less than an int32 holds.
func (v *Visitor) constValueExceeds(expr ast.Expr, limit int64) bool {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil {
		return false
	}

	i, exact := constant.Int64Val(constant.ToInt(tv.Value))

	return !exact || i < math.MinInt32 || i > limit
}

// literalsAreWide reports whether C# computes arithmetic of integer literals in 64 bits, or in the type that a literal shifted
// left carries, and calls visit with each step and whether its operands are so. A shift has the width of what it shifts.
func (v *Visitor) literalsAreWide(expr ast.Expr, visit func(step *ast.BinaryExpr, wide bool)) bool {
	expr = ast.Unparen(expr)

	if sign, isUnary := expr.(*ast.UnaryExpr); isUnary {
		return v.literalsAreWide(sign.X, visit)
	}

	step, isBinary := expr.(*ast.BinaryExpr)

	if !isBinary {
		return v.constValueExceeds(expr, math.MaxUint32)
	}

	wide := v.literalsAreWide(step.X, visit)

	if step.Op != token.SHL && step.Op != token.SHR && v.literalsAreWide(step.Y, visit) {
		wide = true
	}

	if _, ofLiteral := ast.Unparen(step.X).(*ast.BasicLit); step.Op == token.SHL && ofLiteral && v.constValueExceeds(step, math.MaxInt32) {
		wide = true
	}

	visit(step, wide)

	return wide
}

// constOperatorsAreRefused reports whether C# refuses the operators of a constant of type t, whose underlying type is basic,
// although Go computes them and the value fits:
//
//   - a literal past int32 in a constant of a signed type of 32 bits or less, `100/0x80000000 + 7`: it is a `long` or an `nint`,
//     and so is the result (CS0266);
//   - a step below zero beside such a literal in a constant of an unsigned type, `(5 - 0x80000003) + 0x80000004`: the literal is
//     a `uint`, which cannot be below zero (CS0220);
//   - a shift by as many bits as the type has, or more, of what is computed itself, where the type has a name of its own,
//     `(n + 1) >> 36`, or a literal step is bitwise, `(4096 &^ 1024) >> 9` in a uint8: neither the wrapper's operator nor golib's Rsh
//     takes the operand (CS0019, CS0315);
//   - a shift by 32 or more beside another step of literals in an unsigned type, `(31 >> 36) << 5`: golib's Rsh answers an `int`, which
//     does not mix with a type without a sign (CS0034, CS1503), and `(-5) >> 36`, where it answers a `long`;
//   - a bitwise step on the value of another one that the type does not hold, `(big - 1) & 7`: the cast of that value to the type is a
//     constant that is out of its range (CS0221);
//   - a step below zero in a constant of an unsigned type, `1 - 1<<bits + 8`, beside a shift that takes the type
//     (unsignedConstShiftContext): it would wrap.
//
// Only the third and the last can lose a name, and they have no form that keeps one.
func (v *Visitor) constOperatorsAreRefused(expr ast.Expr, t types.Type, basic *types.Basic) bool {
	_, bits, ok := shiftGuardWidthOfType(basic)

	if !ok {
		return false
	}

	unsigned := basic.Info()&types.IsUnsigned != 0

	// golib's Rsh takes a literal at its own width, and the result is cast to the type
	if shift, isBinary := ast.Unparen(expr).(*ast.BinaryExpr); isBinary && shift.Op == token.SHR && isSignedLiteral(shift.X) {
		_, inParentheses := shift.X.(*ast.ParenExpr)
		return inParentheses && v.constValueExceeds(shift.Y, 31)
	}

	_, isNamed := types.Unalias(t).(*types.Named)
	ofLiterals := constExprIsIntLiteralArithmetic(expr)

	wideLiteral := func(step ast.Expr, value constant.Value) bool {
		_, isLiteral := step.(*ast.BasicLit)
		return isLiteral && constant.Compare(value, token.GTR, constant.MakeInt64(math.MaxInt32))
	}

	belowZero := func(_ ast.Expr, value constant.Value) bool {
		return constant.Sign(value) < 0
	}

	if ofLiterals && v.hasConstStep(expr, wideLiteral) && (!unsigned && bits <= 32 || unsigned && v.hasConstStep(expr, belowZero)) {
		return true
	}

	takesContext := func(step ast.Expr, _ constant.Value) bool {
		shift, isShift := step.(*ast.BinaryExpr)
		return isShift && (shift.Op == token.SHL || shift.Op == token.SHR) && v.unsignedConstShiftContext(shift) != nil
	}

	if unsigned && v.hasConstStep(expr, belowZero) && v.hasConstStep(expr, takesContext) {
		return true
	}

	return v.hasConstStep(expr, func(step ast.Expr, _ constant.Value) bool {
		binary, isBinary := step.(*ast.BinaryExpr)

		if !isBinary {
			return false
		}

		if binary.Op == token.SHL || binary.Op == token.SHR {
			switch ast.Unparen(binary.X).(type) {
			case *ast.BasicLit, *ast.Ident, *ast.SelectorExpr, *ast.CallExpr:
				if binary == ast.Unparen(expr) {
					return false
				}
			default:
				if bits <= 32 && v.constValueExceeds(binary.Y, int64(bits-1)) && (isNamed || ofLiterals && v.hasConstStep(binary.X, func(inner ast.Expr, _ constant.Value) bool { return isBitwiseExpr(inner) })) {
					return true
				}
			}

			return ofLiterals && unsigned && v.constValueExceeds(binary.Y, 31) && !v.constValueExceeds(binary.X, math.MaxInt32) &&
				!v.constValueExceeds(binary, math.MaxInt32)
		}

		return (bits <= 32 || ofLiterals && basic.Kind() == types.Uint) && isBitwiseExpr(binary) &&
			(v.isNumberOutside(binary.X, basic) || v.isNumberOutside(binary.Y, basic))
	})
}

// hasConstStep reports whether refuses answers true for an operator, a literal or a name of the constant expression expr, with
// its value. What stands in a call or a conversion has a type of its own and is not asked for.
func (v *Visitor) hasConstStep(expr ast.Expr, refuses func(step ast.Expr, value constant.Value) bool) bool {
	expr = ast.Unparen(expr)

	if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
		if value := constant.ToInt(tv.Value); value.Kind() == constant.Int && refuses(expr, value) {
			return true
		}
	}

	switch e := expr.(type) {
	case *ast.UnaryExpr:
		return v.hasConstStep(e.X, refuses)
	case *ast.BinaryExpr:
		return v.hasConstStep(e.X, refuses) || v.hasConstStep(e.Y, refuses)
	}

	return false
}

// isNumberOutside reports whether the untyped constant expr is no bare name and has a value that basic does not hold.
func (v *Visitor) isNumberOutside(expr ast.Expr, basic *types.Basic) bool {
	expr = ast.Unparen(expr)

	switch expr.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return false
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil {
		return false
	}

	inner, isBasic := tv.Type.(*types.Basic)

	if !isBasic || inner.Info()&types.IsUntyped == 0 {
		return false
	}

	return constant.ToInt(tv.Value).Kind() == constant.Int && !constRepresentableAs(tv.Value, basic)
}

// uncheckedIfBeyond32Bit renders a folded constant's narrowing cast to a native-width C# target
// (`nint`/`nuint`), adding an `unchecked` wrapper when the folded value falls OUTSIDE that
// target's 32-bit range. Only then is the conversion CS8778 ("constant value may overflow at
// runtime"): nint/nuint are 32-bit on a 32-bit platform, which go2cs does not target, so the
// value is exact and `unchecked` merely states it. The parenthesized `(T)(…)` body is preserved
// either way — wholeExprIsCastOfType peels an `unchecked(` wrapper, so the enclosing redundancy
// guards still recognize the cast and do not re-wrap it — and an in-range fold stays
// byte-identical to the pre-fix emission.
// nativeIntCastBeyond32Bit reports whether a constant cast to the C# native integer csType falls
// outside what that type holds on a 32-bit host. C# checks a constant conversion to nint/nuint as
// if the host could be 32-bit and reports CS8778; go2cs targets are 64-bit, so the value is exact
// and the cast goes in unchecked(...) (uncheckedIfBeyond32Bit). Only `nint` and `nuint`: golib's
// `uintptr` is a struct, its conversion is user-defined, and it draws no such warning.
func nativeIntCastBeyond32Bit(csType string, value constant.Value) bool {
	if value == nil {
		return false
	}

	switch csType {
	case "nint":
		i, exact := constant.Int64Val(constant.ToInt(value))
		return !exact || i < math.MinInt32 || i > math.MaxInt32
	case "nuint":
		folded := constant.ToInt(value)

		if constant.Sign(folded) < 0 {
			return true
		}

		u, exact := constant.Uint64Val(folded)
		return !exact || u > math.MaxUint32
	}

	return false
}

func uncheckedIfBeyond32Bit(csType, lit string, beyond32Bit bool) string {
	cast := "(" + csType + ")(" + lit + ")"

	if !beyond32Bit {
		return cast
	}

	return "unchecked(" + cast + ")"
}

// floatLiteralShiftOperand returns the integer rendering of a shift's left operand written as a float
// literal, `1.0 << 3` or `-2.0 << n`. Go requires such an operand to be representable as an integer and
// shifts that integer (`1.0 << 3` is the int 8); the literal path renders the Go text, `1.0D`, and C#
// has no shift on a double (CS0019). The operand keeps its place in the shift; only its spelling
// loses the fraction Go ignores. A named constant or a computed operand keeps its own route.
func (v *Visitor) floatLiteralShiftOperand(operand ast.Expr) (string, bool) {
	literal := ast.Unparen(operand)

	if unary, isUnary := literal.(*ast.UnaryExpr); isUnary && (unary.Op == token.SUB || unary.Op == token.ADD) {
		literal = ast.Unparen(unary.X)
	}

	if basicLit, isBasicLit := literal.(*ast.BasicLit); !isBasicLit || basicLit.Kind != token.FLOAT {
		return "", false
	}

	tv, ok := v.info.Types[operand]

	if !ok || tv.Value == nil {
		return "", false
	}

	val := constant.ToInt(tv.Value)

	if val.Kind() != constant.Int {
		return "", false
	}

	i, exact := constant.Int64Val(val)

	if !exact || i < math.MinInt32 || i > math.MaxInt32 {
		return "", false
	}

	return strconv.FormatInt(i, 10), true
}

// constExprHasUnrenderableLiteralStep reports whether a constant expression written in literals alone
// passes through an untyped operator step past int64: `(1 << 100) >> 98`, `-(1 << 63)`. No C# literal
// or operator computes such a step, so the expression folds to Go's value even where that value is
// small. An expression that NAMES an untyped constant is not this case: the constant renders as
// golib's UntypedInt, whose operators carry it, and foldedMixedIntegerConstLiteral folds it where
// that arithmetic differs from Go's. Folding those here replaced `-(half + half)` and
// `(m | 1) % 1000`, which were right, with bare numbers.
func (v *Visitor) constExprHasUnrenderableLiteralStep(expr ast.Expr) bool {
	return v.constExprHasBeyondInt64UntypedOperatorSubexpr(expr) &&
		(!v.containsUntypedNamedConstRef(expr) || v.rendersInt32ConstShift(expr)) || v.constExprHasMaskedShift(expr)
}

// constExprHasMaskedShift reports whether a constant expression holds a right shift, around a named constant or of literals
// alone, whose count is 32 or more: it runs in C#'s `int`, which takes the count modulo 32, so `1<<b30 >> b32` was 1073741824,
// not 0, and `65536<<7 >> 38` was 131072. Literals that C# computes as a `long` take a count to 63, and a literal shifted by itself has golib's Rsh.
func (v *Visitor) constExprHasMaskedShift(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		shift, ok := n.(*ast.BinaryExpr)

		if found || !ok || shift.Op != token.SHR {
			return !found
		}

		masked := uint64(32)

		if !v.rendersInt32ConstShift(shift) {
			if !constExprIsIntLiteralArithmetic(shift) || isSignedLiteral(shift.X) {
				return true
			}

			if v.literalsAreWide(shift.X, func(*ast.BinaryExpr, bool) {}) {
				masked = 64
			}
		}

		count, value := v.info.Types[shift.Y].Value, v.info.Types[shift].Value

		if count == nil || value == nil {
			return true
		}

		bits, exact := constant.Uint64Val(constant.ToInt(count))
		found = !exact || bits >= masked

		return !found
	})

	return found
}

// isSignedLiteral reports whether an expression is a literal, with a sign or none.
func isSignedLiteral(expr ast.Expr) bool {
	expr = ast.Unparen(expr)

	if sign, isUnary := expr.(*ast.UnaryExpr); isUnary {
		return isSignedLiteral(sign.X)
	}

	_, isLiteral := expr.(*ast.BasicLit)

	return isLiteral
}

// constExprHasBeyondInt64UntypedOperatorSubexpr reports whether any PROPER subexpression of the
// constant expression is an UNTYPED constant OPERATOR computation (a BinaryExpr — an inner
// `1 << 63`) whose value exceeds int64 — the one shape no other mechanism can rescue: the signed
// fold needs int64 range, the width-cast retype needs a TYPED shift, and named-const references
// (idents/selectors, any range) render via their Untyped* wrappers. C# would evaluate such a
// subtree in int32 before any enclosing cast could widen it.
func (v *Visitor) constExprHasBeyondInt64UntypedOperatorSubexpr(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		e, ok := n.(*ast.BinaryExpr)

		if !ok || ast.Expr(e) == expr {
			return true
		}

		tv, ok := v.info.Types[e]

		if !ok || tv.Value == nil || tv.Type == nil {
			return true
		}

		basic, ok := tv.Type.(*types.Basic)

		if !ok || basic.Info()&types.IsUntyped == 0 {
			return true
		}

		val := constant.ToInt(tv.Value)

		if val.Kind() != constant.Int {
			return true
		}

		// Fits int64 → the signed fold handles it when recursion reaches the subtree.
		if _, exact := constant.Int64Val(val); exact {
			return true
		}

		found = true
		return false
	})

	return found
}

// constExprHasBeyondUint64UntypedConstRef reports whether any PROPER subexpression of the constant
// expression REFERENCES a named untyped constant whose value fits neither int64 nor uint64 — the
// shape emitted as golib's `GoBigConst` wrapper over a System.Numerics.BigInteger (see
// isBigIntegerBackedConstRef). Such a reference has NO 64-bit materialization: every emission that
// gives it a width casts the wrapper (`(uint64)mask`, from the shift guard's receiver retype), and
// BigInteger's explicit numeric conversion THROWS System.OverflowException at run time.
//
// Go permits the 128-bit intermediate because only a constant expression's FINAL value must be
// representable in its type — the whole-width byte-classification bitmap idiom (`const mask = … ;
// (1<<c)&(mask&(1<<64-1)) | (1<<(c-64))&(mask>>64)`, go/doc/comment isHost/isPath/isName and
// net/textproto validHeaderFieldByte) is built on exactly that. Folding the enclosing expression at
// its go/types-recorded value is what reproduces it: `mask&(1<<64-1)` already folds through
// constExprHasBeyondInt64UntypedOperatorSubexpr (its `1<<64-1` operand subtree exceeds int64), while
// the sibling `mask>>64` has no such subtree — its only unrepresentable operand is the REFERENCE,
// which is what this predicate adds.
//
// The root is excluded (a bare reference is not an operator expression; there is nothing to fold, and
// Go could not have placed it in a 64-bit context in the first place).
func (v *Visitor) constExprHasBeyondUint64UntypedConstRef(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		e, ok := n.(ast.Expr)

		if !ok || e == expr {
			return true
		}

		if v.isBigIntegerBackedConstRef(e) {
			found = true
			return false
		}

		return true
	})

	return found
}

// bigIntegerConstMaterialization returns the emission a BigInteger-backed untyped named constant
// REFERENCE needs to stand in a CONCRETE numeric context — the rendered reference wrapped in that
// context's explicit cast — or "" when expr is not such a reference, or the context has no concrete
// numeric type, or the rendering already carries the cast.
//
// A constant too large for int64/uint64 emits as golib `GoBigConst` (= System.Numerics.BigInteger),
// which has NO implicit conversion to any built-in numeric type — a bare reference is a hard CS1503
// wherever a concrete numeric value is required. Only the COMPARISON arm of convBinaryExpr cast it
// (`x > (float64)Two129`), so every other position emitted bare: strconv's `[]ftoaTest{{below1e23,
// 'e', 17, …}}` produced twelve `BigInteger → double` errors in ftoa_test.cs alone. The cast belongs
// with the reference itself, not with each consuming construct, so all of them are served at once —
// composite-literal elements (positional, keyed, map values, array/slice), call arguments, `var`
// initializers with an explicit type, assignments, returns, send values, and index/range operands.
//
// Go's own rule is what makes the context type reliable: go/types records the CONVERTED type on the
// reference (the recorded type of `below1e23` inside `[]float64{…}` is float64, not untyped), and a
// constant is only legal in a context whose type can represent it — so a BigInteger-backed value's
// concrete context is necessarily a float/complex one, never a 64-bit integer that would overflow.
// The rendered reference is KEPT (readable, like the comparison arm) rather than folded to a
// literal; foldedNamedFloatConstLiteral makes the same call for a bare reference.
func (v *Visitor) bigIntegerConstMaterialization(expr ast.Expr, rendered string) string {
	if rendered == "" || !v.isBigIntegerBackedConstRef(expr) {
		return ""
	}

	tv, ok := v.info.Types[expr]

	if !ok {
		return ""
	}

	csType := v.concreteNumericCSType(tv.Type)

	if csType == "" || wholeExprIsCastOfType(rendered, csType) {
		return ""
	}

	if lit := v.bigConstRoundedLiteral(expr, tv); lit != "" {
		return lit
	}

	return fmt.Sprintf("(%s)%s", csType, rendered)
}

// bigConstRoundedLiteral is Go's float value of a reference to a constant past 64 bits, where .NET's conversion of the
// BigInteger gives another: it drops the bits past a double's 53, and Go rounds to the nearest. It is "" where the two
// agree, as they do for a power of two or a value of 53 significant bits.
func (v *Visitor) bigConstRoundedLiteral(expr ast.Expr, tv types.TypeAndValue) string {
	declared := constant.ToInt(v.namedConstValue(expr))
	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || tv.Value == nil || declared.Kind() != constant.Int || basic.Info()&(types.IsFloat|types.IsComplex) == 0 {
		return ""
	}

	digits, ok := new(big.Int).SetString(declared.ExactString(), 10)

	if !ok {
		return ""
	}

	truncated, _ := new(big.Float).SetPrec(53).SetMode(big.ToZero).SetInt(digits).Float64()
	isFloat32 := basic.Kind() == types.Float32 || basic.Kind() == types.Complex64
	suffix := "D"

	if isFloat32 {
		truncated = float64(float32(truncated))
		suffix = "F"
	}

	if truncated == roundedConstFloat(declared, isFloat32) {
		return ""
	}

	return v.withFoldedConstSource(expr, exactFloatText(declared, "", isFloat32)+suffix)
}

// namedConstValue is the declared value of the constant a reference names.
func (v *Visitor) namedConstValue(ref ast.Expr) constant.Value {
	ident, ok := ref.(*ast.Ident)

	if !ok {
		ident = ref.(*ast.SelectorExpr).Sel
	}

	return v.info.ObjectOf(ident).(*types.Const).Val()
}

// floatContextConstLiteral reports the folded literal form of a FLOAT- or complex128-typed
// compile-time constant expression built purely from integer literals whose value falls OUTSIDE the
// C# int32 range, or "" otherwise. Go evaluates such a constant in exact arithmetic and converts the RESULT to the float
// type, but the emitted C# operand form is all `int` literals, so C# evaluates the operators in
// int32 — and a float target makes the damage SILENT rather than a compile error: `var hf float64 =
// 1 << 63` emits `1 << (int)(63)`, and C# MASKS a shift count to 5 bits (63 & 31 = 31) → int.MinValue;
// `hf / (1 << 60)` divides by 2^28 (60 & 31 = 28) instead of 2^60. Emitting the Go-evaluated value as
// a float literal (`9223372036854775808D`) computes it correctly. This is the float counterpart of
// overflowingConstLiteral, kept separate because that fold's result is contracted to be 64-bit-wide
// signed emission — a `long` literal, `(nint)`-wrapped when typed Go `int` — whose non-empty result
// nativeIntConstCastType reads as proof the emitted arithmetic is 64-bit wide.
// Scope notes:
//   - ALL-INT-LITERAL operands only — that is what makes C# evaluate in int32. A float-literal
//     operand (`1e18 * 10.0`) already renders as a C# `double` computation, and a named-const operand
//     renders via its golib Untyped* wrapper; both are correct as-is and keep the readable operator form.
//   - OUTSIDE int32 only — an in-range constant (`1 << 10`) computes identically in C# int32, so it
//     keeps the readable operator form.
//   - Both the node go/types TYPED float and an inner node left `untyped float` fold; the latter is
//     what `1<<40 * 1.5` needs (see the untyped context handling below). The int-context counterpart
//     — an inner shift left `untyped int` by an int64-typed parent (`1<<40 + 7`) — is not this
//     function's business: it keeps IsInteger and overflowingConstLiteral folds it to `…L`.
//
// complexConstLiteral returns the EXACT folded C# text for a COMPLEX-kind constant operator
// expression — `1230000 - 0i` as `1230000D + 0D.i()` — or "" for anything that is not one.
//
// The float sibling above folds only where a named untyped const forces it, on the stated ground
// that a pure-literal float constant "computes exactly in C# double, so its readable operator form
// is kept". That ground does not hold for COMPLEX, and the counter-example is not exotic: .NET's
// mixed real/complex operators are not Go's constant arithmetic and are not even IEEE. Its
// `double - Complex` computes the imaginary part as `-right.Imaginary` rather than
// `left.Imaginary - right.Imaginary`, so `1230000D - 0D.i()` yields imaginary **-0** where Go —
// which folds the untyped expression in exact rational arithmetic, and an exact zero has no sign —
// yields +0. fmt's own TestSprintf reads the sign back out: `%#12.5g` of `1230000 - 0i` printed
// `-0.0000i` against Go's `+0.0000i`.
//
// So the rule is stated the way Go states it — a complex constant expression HAS an exact value and
// is emitted as that value — rather than as a repair of one operator. Deliberately no `/* <gofmt> */`
// annotation, unlike the float fold: `exactComplexConstString` re-renders in the same `re + imi`
// shape convBasicLit already emits, so the common case (`3 + 4i` → `3F + 4F.i()`) is byte-identical
// to the operator rendering it replaces and only the cases where the two genuinely DISAGREE move.
// A constant that will not fit its declared width keeps its operator form (the ok flag), which is
// the same fallback exactComplexConstString serves at a const declaration.
func (v *Visitor) complexConstLiteral(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	// Kind() == Complex is exactly "this expression has an imaginary component": go/constant
	// normalizes a real-valued result to an Int/Float kind, so a real-only expression in a complex
	// context is left to the float/integer folds above and to its own operator form.
	if !ok || tv.Value == nil || tv.Type == nil || tv.Value.Kind() != constant.Complex {
		return ""
	}

	// The width follows the UNDERLYING basic type, so a named complex type folds at its own width
	// and the surrounding conversion still wraps the result (convCallExpr's named-numeric arm keys
	// on the AST, not on the rendered text).
	basic, isBasic := tv.Type.Underlying().(*types.Basic)

	if !isBasic {
		return ""
	}

	kind := basic.Kind()

	// An UNTYPED complex constant takes its width from the PROPAGATED context first and only then
	// from Go's default type. go/types resolves a constant expression's context on the OUTERMOST
	// node, so `real(2.5 - 3.5i)` assigned to a float32 leaves the argument `untyped complex` while
	// its real width is 32 — the same asymmetry markUntypedConstContexts exists to repair for the
	// float fold, and reading the default type instead would widen `real(…)`'s result to float64
	// against a float32 slot (which C# rejects outright — there is no implicit double→float).
	if basic.Info()&types.IsUntyped != 0 {
		if kind != types.UntypedComplex {
			return ""
		}

		kind = types.Complex128

		if context := v.untypedConstContext(expr); context != nil {
			switch context.Kind() {
			case types.Float32, types.Complex64:
				kind = types.Complex64
			}
		}
	}

	if kind != types.Complex64 && kind != types.Complex128 {
		return ""
	}

	text, representable := exactComplexConstString(tv.Value, kind == types.Complex64)

	if !representable {
		return ""
	}

	// A fold that swallows a NAMED constant's reference keeps it visible as a comment, exactly as
	// foldedNamedFloatConstLiteral does for the same reason: `1i * gPi` folding silently to a magic
	// number costs the reader the one identifier that explained it. A pure-literal fold needs no
	// annotation — it re-renders in the shape convBasicLit already emits, so most sites stay
	// byte-identical to the operator form they replace.
	if v.containsUntypedNamedConstRef(expr) {
		text = fmt.Sprintf("/* %s */ %s", strings.TrimSpace(v.getPrintedNode(expr)), text)
	}

	return v.castToNamedType(expr, tv.Type, text)
}

// castToNamedType gives a folded constant expression its defined type, or uintptr, back where the fold takes the conversion or
// the constant that names it, `MyC(n) * 2i`. In an `any` and after `:=` nothing else says the type.
func (v *Visitor) castToNamedType(expr ast.Expr, t types.Type, text string) string {
	_, defined := types.Unalias(t).(*types.Named)
	basic, _ := t.Underlying().(*types.Basic)

	if !defined && basic.Kind() != types.Uintptr || v.constConversionArgs[expr] || !v.namesType(expr) {
		return text
	}

	return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(t, false)), text)
}

func (v *Visitor) floatContextConstLiteral(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	// The suffix follows the UNDERLYING basic type: a named float type takes the bare literal and
	// converts implicitly through its [GoType] underlying, exactly as convBasicLit emits `2.5D`.
	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok {
		return ""
	}

	// An UNTYPED node takes its float-ness from the propagated context. go/types resolves a
	// constant expression's context on the OUTERMOST node only, so a shift nested in a float
	// computation is left `untyped float` — Go promotes the operands of `1<<40 * 1.5` to a common
	// kind, so the shift is no longer `untyped int` and overflowingConstLiteral's integer arm does
	// not see it either. Without the context it would emit as a bare int32 shift (256), so the
	// float multiply silently yields 0.375 instead of 1.610612736e+09. See markUntypedConstContexts.
	if basic.Info()&types.IsUntyped != 0 {
		if basic = v.untypedConstContext(expr); basic == nil {
			return ""
		}
	}

	var suffix string

	// complex128 is float64-backed (System.Numerics.Complex), so an int-literal shift in a
	// complex128 context (`[]complex128{1 << 35}`) carries the same silent int32-masking hazard and
	// folds through its real part below. complex64 is deliberately excluded: its float32 parts would
	// overflow to a C# compile error for the beyond-float32 magnitudes this fold targets, and such
	// constants do not arise in practice.
	switch basic.Kind() {
	case types.Float32:
		suffix = "F"
	case types.Float64, types.Complex128:
		suffix = "D"
	default:
		return ""
	}

	if !constExprIsIntLiteralArithmetic(expr) && !v.rendersInt32ConstShift(expr) {
		return ""
	}

	// An all-int-literal tree is exact integer arithmetic in Go (an untyped-int `/` is integer
	// division), so the value always converts back to exact digits — which read far closer to the
	// Go source than a float rendering would. A complex128 value carries the integer in its real
	// part (its imaginary part is 0 — an imaginary literal is not int-literal arithmetic), so take
	// that component before converting.
	value := tv.Value
	if basic.Info()&types.IsComplex != 0 {
		value = constant.Real(value)
	}
	val := constant.ToInt(value)

	if val.Kind() != constant.Int {
		return ""
	}

	// An in-range value keeps its operators, unless a step of it passes int64: `float64(1<<70>>68)` has
	// no operator form C# can compute (see overflowingConstLiteral's signed arm)
	if i, exact := constant.Int64Val(val); exact && i >= math.MinInt32 && i <= math.MaxInt32 && !v.constExprHasUnrenderableLiteralStep(expr) {
		return ""
	}

	return val.ExactString() + suffix
}

// exprRendersAsStringSpan reports whether a string operand renders as a bare `ReadOnlySpan<byte>`: a string
// literal, a `+` of string literals (C#'s UTF-8 literal concatenation), or a slice of either. A `+` with a sliced
// operand is an @string already: that operand is cast, since C# folds only whole literals.
func exprRendersAsStringSpan(expr ast.Expr) bool {
	return constExprIsStringLiteralConcat(expr) || exprIsSlicedStringLiteral(expr)
}

// exprIsSlicedStringLiteral reports whether expr is a SLICE of a string literal (`"abc"[:n]`,
// possibly parenthesized at either level) — the shape that renders as `"abc"u8[..n]`, a bare
// `ReadOnlySpan<byte>` rather than the UTF-8 literal C#'s span concatenation requires. A slice of
// such a slice (`"abc"[1:][:n]`), or of a concatenation of literals, is a span too.
func exprIsSlicedStringLiteral(expr ast.Expr) bool {
	sliceExpr, isSlice := ast.Unparen(expr).(*ast.SliceExpr)

	return isSlice && exprRendersAsStringSpan(sliceExpr.X)
}

// constExprIsIntLiteralArithmetic reports whether expr is built exclusively from INTEGER literals
// combined by paren/unary/binary operators — the exact shape the converter renders as an all-`int`
// C# operator expression, which C# therefore evaluates in int32. Any other leaf carries its own
// width and is deliberately excluded: a float/imaginary literal makes C# compute in `double`, a
// named-const reference emits as a golib Untyped* wrapper, and a conversion emits concretely typed.
func constExprIsIntLiteralArithmetic(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return constExprIsIntLiteralArithmetic(e.X)
	case *ast.UnaryExpr:
		return constExprIsIntLiteralArithmetic(e.X)
	case *ast.BinaryExpr:
		return constExprIsIntLiteralArithmetic(e.X) && constExprIsIntLiteralArithmetic(e.Y)
	case *ast.BasicLit:
		return e.Kind == token.INT
	}

	return false
}

func (v *Visitor) convBinaryExpr(binaryExpr *ast.BinaryExpr, context PatternMatchExprContext, litContext BasicLitContext) string {
	// A TYPED float constant expression containing a named untyped constant must materialize
	// the whole expression at the resolved width. C# overload resolution otherwise prefers the
	// Untyped* wrapper's arithmetic when both operands are still constants: `.5 * REP`, with
	// REP emitted as UntypedInt, converts .5 TO UntypedInt and truncates it to zero before the
	// surrounding float64 slot can observe the result. Folding the exact Go constant once at
	// the target width also avoids the double-rounding hazard documented by the shared helper.
	// The same holds for an expression naming only untyped FLOAT constants, in every position:
	// UntypedFloat's operators step in float64, so `fmt.Println(a1 + b2)` with a1 = 0.1 and
	// b2 = 0.2 printed 0.30000000000000004 and `math.Ln2 / math.Ln10` missed Go's value by an
	// ULP, where Go rounds the exact constant once.
	if lit := v.foldedTypedNamedConstLiteral(binaryExpr); lit != "" {
		return lit
	}

	// A comparison of float constants is a Go constant compared exactly; it folds to that bool where the
	// emitted C# operands would compare differently (`0.1 + 0.2 == 0.3`).
	if lit := v.foldedFloatConstComparison(binaryExpr); lit != "" {
		return lit
	}

	// A literal-only float constant whose step-by-step C# value would differ from Go's single
	// rounding folds to Go's value (`1 - .999`); one that already agrees keeps its operator form.
	if lit := v.foldedInexactLiteralFloatConst(binaryExpr); lit != "" {
		return lit
	}

	// A COMPLEX constant operator expression folds to its exact value, because C# cannot reproduce
	// Go's constant arithmetic for one — see complexConstLiteral.
	if lit := v.complexConstLiteral(binaryExpr); lit != "" {
		return lit
	}

	// A constant operator expression whose value overflows int32 must emit as the folded 64-bit
	// literal — C# would compute the operators in int32 and overflow at compile time (CS0220).
	if lit := v.overflowingConstLiteral(binaryExpr); lit != "" {
		return lit
	}

	// The same in a FLOAT context, where the fold above does not apply (the constant's type is not
	// an integer) but C# still evaluates the int-literal operands in int32 — silently, not loudly.
	if lit := v.floatContextConstLiteral(binaryExpr); lit != "" {
		return lit
	}

	// An INTEGER-typed constant expression mixing a named untyped-int constant with a float operand
	// folds to Go's exact value — see foldedMixedIntegerConstLiteral. After the overflow fold, so a
	// site that fold already renders exactly keeps its emission.
	if lit := v.foldedMixedIntegerConstLiteral(binaryExpr); lit != "" {
		return lit
	}

	if binaryExpr.Op == token.SHL || binaryExpr.Op == token.SHR {
		v.typeFractionalShiftCount(binaryExpr.Y)
	}

	core := v.convBinaryExprCore(binaryExpr, context, litContext)

	// A TYPED-integer constant expression whose VALUE fits its target type but whose emitted
	// arithmetic an operand fold has widened to `long` carries its own narrowing cast — see
	// widenedConstExprCastType. The BITWISE path already returns its result wrapped in exactly
	// this cast, so skip when the whole rendering is one (the shared wholeExprIsCastOfType test).
	if castType := v.widenedConstExprCastType(binaryExpr); castType != "" && !wholeExprIsCastOfType(core, castType) {
		return v.castWidenedConst(binaryExpr, castType, core)
	}

	// A NON-constant narrow-integer result whose consumer is not wrap-invariant narrows itself back
	// to Go's width, and a constant one that lands in an interface or type-parameter slot takes its
	// Go type (see markNarrowArithmeticContexts)
	return v.narrowArithmeticSelfCast(binaryExpr, core)
}

// widenedConstExprCastType returns the C# type a TYPED-integer constant operator expression must be
// cast to because its emitted arithmetic renders as 64-bit `long` — or "" when none is needed. Go
// evaluates a constant expression in arbitrary precision and requires only the FINAL value to be
// representable in the target type, so `[]int32{1<<31 - 2}` is legal Go even though the inner shift
// (2147483648) overflows int32. That inner shift is UNTYPED and out of int32 range, so
// overflowingConstLiteral folds it to a bare `2147483648L`, while the whole expression's value
// (2147483646) IS in range and therefore keeps its operator form — leaving a `long`-typed rendering
// against a narrower target, which C# rejects (CS0266 at a composite element or assignment, CS1503
// at an argument). Casting the whole rendering narrows it back exactly once, mirroring Go's
// evaluate-wide-then-represent rule; the value provably fits, since go/types already typed it.
//
// Applies to every integer target EXCEPT int64, whose C# `long` already is the widened width. Two
// scope restrictions carry over from the sibling assignment-path mechanism (nativeIntConstCastType,
// which keeps handling the out-of-int32-range values overflowingConstLiteral folds whole — the cast
// string matches, so wholeExprIsCastOfType stops it re-wrapping these):
//   - CRUX: at least one OPERAND must itself fold to a `long` literal. A bare `1 << 40` (both
//     operands small) emits as a 32-bit `1 << (int)(40)` whose count C# MASKS to 8, truncating the
//     value; casting that would turn a loud error into a silent wrong value. Requiring a folded
//     operand also guarantees the non-folded operands compute exactly — a shift is only left
//     unfolded when its value fits int32, which bounds its count below 32.
//   - The whole value must be int64-exact. Beyond that, an operand can exceed int64 and mis-emit as
//     a truncating shift (a `uintptr` past int64 range), which must keep its visible error.
//
// A named type takes its underlying type's cast, which it converts from: its own cast rejects a `long` operand (CS0030), and
// without one `h + (1<<31 - 1)` was computed as `long`, and `n -= ^(1 << 40)` of a named int was refused (CS0266).
// An UNTYPED node is left to its enclosing context.
//
// BINARY and UNARY roots both qualify. go/types types only the ROOT of a constant operator
// expression and leaves its operands untyped (updateExprType stops descending once it finds a
// constant), so a NEGATED widened constant — `[]int32{-(1<<31 - 1)}`, strconv's `atoi_test`
// parseInt32 table — records `untyped int` on the inner `1<<31 - 1` and `int32` only on the
// negation: there is no typed binary anywhere to hang the cast on, and it can only be placed at
// the unary root (CS1503 without it).
func (v *Visitor) widenedConstExprCastType(expr ast.Expr) string {
	// The unary operators that can appear in a constant integer expression (`-`, `+`, `^`) all
	// render as C# arithmetic over the operand, so they widen exactly as a binary root does. The
	// non-constant ones (`&x`, `<-ch`, `!b`) are rejected by the value/kind guards below.
	var operandX, operandY ast.Expr

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		operandX, operandY = e.X, e.Y
	case *ast.UnaryExpr:
		operandX = e.X
	default:
		return ""
	}

	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return ""
	}

	if castType := v.int32ConstShiftCastType(expr, tv.Type); castType != "" {
		return castType
	}

	basic, ok := tv.Type.(*types.Basic)

	if !ok {
		if named, isNamed := types.Unalias(tv.Type).(*types.Named); isNamed {
			basic, ok = named.Underlying().(*types.Basic)
		}
	}

	if !ok || basic.Info()&types.IsInteger == 0 || basic.Info()&types.IsUntyped != 0 || basic.Kind() == types.Int64 {
		return ""
	}

	if _, exact := constant.Int64Val(constant.ToInt(tv.Value)); !exact {
		return ""
	}

	widened := v.operandRendersWidenedFold(operandX)

	if !widened && operandY != nil {
		widened = v.operandRendersWidenedFold(operandY)
	}

	if !widened {
		return ""
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(basic, false))
}

// castWidenedConst casts constant arithmetic to castType, its widenedConstExprCastType. Where the constant says a defined type
// itself, `U32(1) + (1<<31 - 1)`, the cast names that type too, which `:=` and an `any` take from it. So it does beside a value
// of a type defined over uintptr: golib's uintptr is a struct with operators of its own, and C# finds two (CS9342), so the
// constant is `x - ((UP)((uintptr)(4294967296L - 1)))`. The inner cast stays: a defined type has no conversion from a `long`.
func (v *Visitor) castWidenedConst(expr ast.Expr, castType, core string) string {
	tv := v.info.Types[expr]
	cast := uncheckedIfBeyond32Bit(castType, core, nativeIntCastBeyond32Bit(castType, tv.Value))

	if _, isNamed := types.Unalias(tv.Type).(*types.Named); !isNamed || v.constConversionArgs[expr] {
		return cast
	}

	if v.onlyUntypedConstants(expr) && !(castType == "uintptr" && v.constOperands[expr]) {
		return cast
	}

	return castOf(convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), cast)
}

// int32ConstShiftCastType returns the C# type that constant arithmetic of type t is cast to because it renders as a
// C# `int` that does not convert to t by itself, or "". A shift of literals by a named untyped constant is a constant
// in Go and an `int` computed at run time in C#, so `var mask uint32 = 1<<bits - 1` was CS0266 (andybalholm/brotli,
// and with it gofiber/fiber v2). The shift alone carries the cast (`((uint32)1 << (int)(bits))`); below an operator
// go/types leaves it untyped, and the type stands on the root only. No value is lost: overflowingConstLiteral folds an
// untyped constant that leaves int32 at any depth, and a root that leaves it for an unsigned type of 64 bits; at 32 bits
// and less the cast drops what differs. An `int` converts to the types of 32 bits and more that are signed by itself. A named type takes its underlying type's cast, which it converts from.
func (v *Visitor) int32ConstShiftCastType(expr ast.Expr, t types.Type) string {
	if binary, ok := expr.(*ast.BinaryExpr); ok {
		switch binary.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		case token.SHL, token.SHR:
			if !v.rendersInt32ConstShift(binary.X) {
				return ""
			}
		default:
			return ""
		}
	}

	basic, ok := t.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsInteger == 0 || basic.Info()&types.IsUntyped != 0 {
		return ""
	}

	switch basic.Kind() {
	case types.Int, types.Int32, types.Int64:
		return ""
	}

	if !v.rendersInt32ConstShift(expr) {
		return ""
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(basic, false))
}

// fitsInt64 reports whether an integer constant is in the range of C#'s `long`.
func fitsInt64(val constant.Value) bool {
	_, exact := constant.Int64Val(constant.ToInt(val))

	return exact
}

// fitsInt32 reports whether an integer constant is in the range of C#'s `int`.
func fitsInt32(val constant.Value) bool {
	i, exact := constant.Int64Val(val)

	return exact && i >= math.MinInt32 && i <= math.MaxInt32
}

// unsignedConstShiftNeedsFold reports whether a constant of an unsigned type that holds a shift by a named constant has
// no operator form C# computes to Go's value. The operators run in C#'s `int`, and a cast of a wrapped `int` to 64 bits
// extends its sign: `var v uint64 = 1<<b30 * 3` was 18446744072635809792. A target of 32 bits or less keeps the operators
// there, since its cast drops the bits that differ, but not around a step past int64, which nothing renders.
func (v *Visitor) unsignedConstShiftNeedsFold(expr ast.Expr, t types.Type, basic *types.Basic, val constant.Value) bool {
	if !v.rendersInt32ConstShift(expr) {
		return false
	}

	narrow := basic.Kind() == types.Uint8 || basic.Kind() == types.Uint16 || basic.Kind() == types.Uint32

	// At 64 bits the arm for such a step below folds it already
	if v.constExprHasBeyondInt64UntypedOperatorSubexpr(expr) {
		return narrow
	}

	if v.constExprHasMaskedShift(expr) {
		return true
	}

	_, isNamed := types.Unalias(t).(*types.Named)

	binary, ok := expr.(*ast.BinaryExpr)

	if v.int32ConstShiftCastType(expr, t) != "" {
		// A named type over uintptr has no operator with the `uintptr` of the cast (CS9342), and the count of a shift
		// takes no width that fits both the `int` and a narrow named type (CS0019)
		if isNamed && (basic.Kind() == types.Uintptr || narrow && ok && (binary.Op == token.SHL || binary.Op == token.SHR)) {
			return true
		}

		_, fitsInt64 := constant.Int64Val(val)

		return !narrow && !fitsInt32(val) && !(fitsInt64 && v.constShiftOperandWidened(expr))
	}

	if !ok {
		return false
	}

	switch binary.Op {
	case token.OR, token.XOR, token.AND, token.AND_NOT:
	default:
		return false
	}

	// A bitwise operation is cast to its type whole: a named type has no conversion from `int` (CS0030), a narrow one
	// none from a constant `long` past its range (CS0221), and a cast on one operand alone leaves two types (CS0019).
	return isNamed || narrow && v.constExprOperandExceeds(expr, math.MaxInt32) ||
		v.isInt32ConstShiftArithmetic(binary.X) != v.isInt32ConstShiftArithmetic(binary.Y) &&
			v.rendersInt32ConstShift(binary.X) && v.rendersInt32ConstShift(binary.Y)
}

// constShiftOperandWidened reports whether an operand of constant arithmetic renders as a folded `long`, in which the
// operator then runs.
func (v *Visitor) constShiftOperandWidened(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		return v.operandRendersWidenedFold(e.X) || v.operandRendersWidenedFold(e.Y)
	case *ast.UnaryExpr:
		return v.operandRendersWidenedFold(e.X)
	}

	return false
}

// isInt32ConstShiftArithmetic reports whether expr is `+`, `-`, `*`, `/` or `%` around a shift by a named constant.
func (v *Visitor) isInt32ConstShiftArithmetic(expr ast.Expr) bool {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)

	if !ok {
		return false
	}

	switch binary.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		return v.rendersInt32ConstShift(binary)
	}

	return false
}

// foldedUnsignedConst renders the value of a constant of unsigned type t, whose underlying type is basic (csType in C#).
func (v *Visitor) foldedUnsignedConst(t types.Type, basic *types.Basic, csType string, val constant.Value) string {
	u, exact := constant.Uint64Val(val)

	if !exact {
		return ""
	}

	lit := strconv.FormatUint(u, 10) + "UL"

	switch basic.Kind() {
	case types.Uint64:
	case types.Uint, types.Uintptr:
		lit = uncheckedIfBeyond32Bit(csType, lit, u > math.MaxUint32)
	default:
		if _, isNamed := types.Unalias(t).(*types.Named); !isNamed {
			return "(" + csType + ")(" + lit + ")"
		}
	}

	if named, isNamed := types.Unalias(t).(*types.Named); isNamed {
		return "(" + convertToCSTypeName(v.getScopeCheckedTypeName(named)) + ")(" + lit + ")"
	}

	return lit
}

// ownConstShiftCast returns the rendering of a constant operand that carries its own cast to csType already
// (int32ConstShiftCastType), without parentheses around the whole, or "": the operand's place casts it no second time.
func (v *Visitor) ownConstShiftCast(csType string, operand ast.Expr, rendered string) string {
	tv, ok := v.info.Types[operand]

	if !ok || tv.Value == nil || tv.Type == nil || v.int32ConstShiftCastType(ast.Unparen(operand), tv.Type) != csType {
		return ""
	}

	if wrappedWhole(rendered) {
		rendered = rendered[1 : len(rendered)-1]
	}

	if !wholeExprIsCastOfType(rendered, csType) {
		return ""
	}

	return rendered
}

// ownNativeConstShiftCast is ownConstShiftCast for an operand of a native-width type, whose cast takes the spelling
// typeName that the operation has for the type: an alias's name, where the code uses one.
func (v *Visitor) ownNativeConstShiftCast(widthTypeName, typeName string, operand ast.Expr, rendered string) string {
	own := v.ownConstShiftCast(widthTypeName, operand, rendered)

	if rest, ok := strings.CutPrefix(own, "("+widthTypeName+")"); ok {
		return "(" + typeName + ")" + rest
	}

	return own
}

// unsignedConstShiftContext returns the type of the unsigned constant of 32 or 64 bits that a shift of literals is a part of,
// where the shift has no type of its own and its count is no C# constant (isNoConstantInCSharp), or nil. C# gives such a shift
// the type `int`, which it takes for an unsigned type only as a constant (CS0266, CS0034).
func (v *Visitor) unsignedConstShiftContext(shift *ast.BinaryExpr) types.Type {
	basic, isBasic := v.info.TypeOf(shift).(*types.Basic)

	if !isBasic || basic.Info()&types.IsUntyped == 0 || !constExprIsIntLiteralArithmetic(shift.X) || !v.isNoConstantInCSharp(shift.Y) {
		return nil
	}

	context := v.untypedConstContext(shift)

	if context == nil || context.Info()&types.IsUnsigned == 0 || isNarrowIntegerKind(context.Kind()) {
		return nil
	}

	if context.Kind() == types.Uintptr {
		// golib's uintptr is a struct, which takes a `nuint`.
		return types.Typ[types.Uint]
	}

	return context
}

// computedLiteralShift reports whether a constant shift that has a type of its own shifts a computed literal, `2*3 << bits`, by a
// count that is no C# constant. It takes its type as the shift of one literal does.
func (v *Visitor) computedLiteralShift(shift *ast.BinaryExpr) bool {
	tv := v.info.Types[shift]
	basic, isBasic := tv.Type.Underlying().(*types.Basic)

	return isBasic && tv.Value != nil && basic.Info()&types.IsInteger != 0 && basic.Info()&types.IsUntyped == 0 &&
		constExprIsIntLiteralArithmetic(shift.X) && v.isNoConstantInCSharp(shift.Y)
}

// castOfConstOperand is castOf for a constant operand, which keeps the cast that it has of its own.
func (v *Visitor) castOfConstOperand(csType string, operand ast.Expr, rendered string) string {
	if own := v.ownConstShiftCast(csType, operand, rendered); own != "" {
		return own
	}

	return castOf(csType, rendered)
}

// rendersInt32ConstShift reports whether constant arithmetic holds a shift of literals by a count that names a constant or
// converts one: `1 << far`, `1 << uint8(40)`.
func (v *Visitor) rendersInt32ConstShift(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.rendersInt32ConstShift(e.X)
	case *ast.UnaryExpr:
		return v.rendersInt32ConstShift(e.X)
	case *ast.BinaryExpr:
		if e.Op == token.SHL || e.Op == token.SHR {
			return constExprIsIntLiteralArithmetic(e.X) && !constExprIsIntLiteralArithmetic(e.Y) || v.rendersInt32ConstShift(e.X)
		}

		return v.rendersInt32ConstShift(e.X) || v.rendersInt32ConstShift(e.Y)
	}

	return false
}

// operandRendersWidenedFold reports whether an operand's emission is a folded 64-bit `long`
// literal. Only an OPERATOR subtree is rewritten by overflowingConstLiteral (via convBinaryExpr) —
// a named untyped-const REFERENCE of the same value renders as its golib `Untyped*` wrapper, whose
// implicit conversions already narrow at the use site (wrapping those would churn green
// emissions) — so the check strips paren/unary wrapping and requires a BinaryExpr.
//
// The fold need not be a DIRECT operand: the operator form is emitted over the operand renderings,
// so a subtree that does not fold itself still renders `long` when one of ITS operands does —
// `[]int32{(1<<31 - 1) - 1}` folds only the grandchild shift. The walk therefore descends the whole
// constant subtree. Descent never over-reports: go/types leaves the operands of a constant operator
// expression UNTYPED, so no interior node ever carries its own narrowing cast (which would put its
// rendering back at the narrow width) — the guard test pins the single-cast emission.
func (v *Visitor) operandRendersWidenedFold(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.operandRendersWidenedFold(e.X)
	case *ast.UnaryExpr:
		return v.operandRendersWidenedFold(e.X)
	case *ast.BinaryExpr:
		return v.overflowingConstLiteral(e) != "" ||
			v.operandRendersWidenedFold(e.X) || v.operandRendersWidenedFold(e.Y)
	}

	return false
}

// concatYieldsNamedString reports whether a non-constant concatenation has a NAMED string type —
// `"-" + v` with v a json.Number (gojq funcOpNegate). Go keeps the name, and the generated type's
// span operators (`operator +(ReadOnlySpan<byte>, Number)`) keep it too, so its literal operand keeps
// the `u8` form even in an object slot: the sum is the named type, never a bare span. Rendering the
// literal as a plain C# string bound @string's operator instead, and the result boxed as a string.
// A constant concatenation of literals alone is excluded: two literals fold to a span, which an object
// slot cannot take. One that names a constant of the named type (`nm + "x"` with `const nm Name = "nm"`)
// or converts to it has an operand that renders as the named type, so it is the non-constant case over
// again: with a plain C# string literal beside it, `gen(nm + "y")` instantiated on string.
func (v *Visitor) concatYieldsNamedString(binaryExpr *ast.BinaryExpr) bool {
	tv, ok := v.info.Types[binaryExpr]

	if !ok || tv.Value != nil && !v.constConcatHasNamedStringOperand(binaryExpr) {
		return false
	}

	named, isNamed := types.Unalias(tv.Type).(*types.Named)

	if !isNamed {
		return false
	}

	basic, isBasic := named.Underlying().(*types.Basic)

	return isBasic && basic.Info()&types.IsString != 0
}

// constConcatHasNamedStringOperand reports whether a constant string concatenation has an operand that
// renders as a named string type: a reference to a constant declared with that type, or a conversion to
// it, directly or under a nested concatenation. A string literal renders as a span or a C# string.
func (v *Visitor) constConcatHasNamedStringOperand(binaryExpr *ast.BinaryExpr) bool {
	var rendersNamed func(expr ast.Expr) bool

	rendersNamed = func(expr ast.Expr) bool {
		switch e := ast.Unparen(expr).(type) {
		case *ast.BinaryExpr:
			return e.Op == token.ADD && (rendersNamed(e.X) || rendersNamed(e.Y))
		case *ast.Ident:
			declared, isConst := v.info.Uses[e].(*types.Const)
			return isConst && isNamedStringType(declared.Type())
		case *ast.SelectorExpr:
			declared, isConst := v.info.Uses[e.Sel].(*types.Const)
			return isConst && isNamedStringType(declared.Type())
		case *ast.CallExpr:
			target, isConversion := v.info.Types[e.Fun]
			return isConversion && target.IsType() && isNamedStringType(target.Type)
		}

		return false
	}

	return rendersNamed(binaryExpr.X) || rendersNamed(binaryExpr.Y)
}

// isU8StringOperand reports whether a binary operand counts as a string for the `u8` literal decision. It is
// isStringType, plus the NAMED-string operands isStringType leaves out: an index or sub-slice of a named string
// (`vals["a"]`, `s[0]`, `k[1:]` with `type Kind string`) and a concatenation of one (`s[0] + "z"`). Each renders as the
// named type's [GoType] wrapper, which compares with a `"x"u8` span (its ReadOnlySpan<byte> operators) but not with
// a plain C# string: C# will not chain string -> @string -> Kind, so `vals["a"] == "x"` was CS0019. A PLAIN string
// index keeps isStringType's answer, and so its emission (`plain[0] == "x"` binds @string's own operator). Kept out
// of isStringType itself, which convCallExpr also reads.
func (v *Visitor) isU8StringOperand(expr ast.Expr) bool {
	if v.isStringType(expr) {
		return true
	}

	switch e := ast.Unparen(expr).(type) {
	case *ast.IndexExpr, *ast.SliceExpr:
		return isNamedStringType(v.info.TypeOf(expr))
	case *ast.BinaryExpr:
		return e.Op == token.ADD && isNamedStringType(v.info.TypeOf(expr))
	}

	return false
}

func (v *Visitor) convBinaryExprCore(binaryExpr *ast.BinaryExpr, context PatternMatchExprContext, litContext BasicLitContext) string {
	// An array literal compared with an inline array is the go.arrays member's constructor (inlineArrayEmission.go).
	v.markInlineArrayLiteralCompared(binaryExpr)

	// A named struct value compared with an unnamed one casts the unnamed operand
	// (namedUnnamedStructConversion.go).
	if compared, ok := v.namedUnnamedStructComparison(binaryExpr); ok {
		return compared
	}

	lhsType := v.getExprType(binaryExpr.X)
	rhsType := v.getExprType(binaryExpr.Y)

	identContext := DefaultIdentContext()
	basicLitContext := DefaultBasicLitContext()
	// Honor an INCOMING u8 suppression (an object/interface vararg argument context, e.g. print's
	// `object[]`) for a string CONCAT only: a literal-concat argument — print's newline+tab join
	// in runtime stack.go's newstack diagnostics — otherwise rendered BOTH halves as `"…"u8`
	// spans; a ReadOnlySpan<byte> cannot box to object (CS1503), and span + span has no
	// operator. With suppression the operands render as plain C# strings, whose `+` and boxing
	// are fine. Gated to token.ADD: comparisons and other binary kinds under a suppressed
	// context (case-when clauses, equality inside varargs — `major == "0"u8`) keep their own
	// operand rendering, which already binds golib's span-aware operators (a first-cut
	// suppression of ALL kinds churned 212 stdlib files and risked @string↔string operator
	// re-binding). The default context has spanTargetUnsupported=false, so every other path is
	// unchanged. The signal is DEDICATED (see BasicLitContext.spanTargetUnsupported) rather than
	// derived from `!u8StringOK`: a span-hostile slot may still render a STANDALONE literal in the
	// combined `(@string)"…"u8` form it accepts, and the old coupling turned that rendering choice
	// into a concat compile break.
	// A concatenation of a named string type keeps its literal operand in `u8` form wherever it sits,
	// including beside a sub-slice operand, which renders as the named type too (see concatYieldsNamedString).
	namedConcat := binaryExpr.Op == token.ADD && v.concatYieldsNamedString(binaryExpr)
	concatSuppressed := litContext.spanTargetUnsupported && binaryExpr.Op == token.ADD && !namedConcat
	basicLitContext.u8StringOK = !concatSuppressed && (namedConcat || v.isU8StringOperand(binaryExpr.X) && v.isU8StringOperand(binaryExpr.Y))

	// Propagate to the OPERAND context so a nested concat is suppressed exactly where the old
	// coupling suppressed it. That coupling read `!litContext.u8StringOK`, so the signal a child
	// saw was ALWAYS its parent's freshly-computed operand u8 decision — never the grandparent's.
	// Two shapes depend on both halves of that:
	//   - u8 goes off merely because this node is not a string-string operator, and the child IS a
	//     concat: `FullPath(d + "\\" + p[2:])` (outer `+` has a sub-slice operand) rendered its
	//     inner `d + "\\"` literal plain — so the signal must be SET here.
	//   - a non-ADD node RE-ESTABLISHES u8 under a suppressed parent: `lastErr == nil || fqdn ==
	//     name + "."` (the `||`'s operands are bool, the `==`'s are strings) kept `"."u8` — so the
	//     signal must NOT be inherited past a node that turned u8 back on.
	// Assigning the negated operand decision reproduces both, which is what makes the split a pure
	// refactor; the flips below are the only intended emission change.
	basicLitContext.spanTargetUnsupported = !basicLitContext.u8StringOK

	// A comparison against a stack string (sstring) KEEPS the `"…"u8` span form for the literal operand:
	// sstring has zero-allocation comparison operators against ReadOnlySpan<byte>, so `s == "x"u8`
	// binds them and compares the backing spans in place — no per-comparison allocation. (Rendering the
	// literal as a plain C# string would force a `UTF8.GetBytes` conversion to sstring on every compare.)
	// The default u8StringOK above already leaves it as u8, so no adjustment is needed here.

	// In a `==`/`!=` comparison, a deref'd pointer PARAMETER (or the deref'd pointer RECEIVER) must
	// compare its box `Ꮡp`, not its value alias `p` (a struct value). Each operand's pointer context
	// is otherwise taken from the OTHER operand's pointer-ness, so `p != nil` (nil is not a pointer
	// type) would convert p in value form — the wrong comparison, and for a promoted-embed struct
	// `p == nil` then binds the generated `T.operator==(T, NilType)`, a null-embed-box NRE (os.File's
	// `func (f *File) checkValid() { if f == nil … }`). Forcing the box form here is safe only for a
	// deref-aliased pointer param/receiver: a pointer LOCAL is already the box, and forcing isPointer
	// there would emit a non-existent `Ꮡlocal` (see convIdent).
	isEqualityComparison := binaryExpr.Op == token.EQL || binaryExpr.Op == token.NEQ
	leftIsDerefdPtrParam := false
	rightIsDerefdPtrParam := false

	if isEqualityComparison {
		if ident, ok := binaryExpr.X.(*ast.Ident); ok {
			leftIsDerefdPtrParam = v.isDerefdPointerParamIdent(ident) || v.isDerefdPointerReceiverIdent(ident)
		}

		if ident, ok := binaryExpr.Y.(*ast.Ident); ok {
			rightIsDerefdPtrParam = v.isDerefdPointerParamIdent(ident) || v.isDerefdPointerReceiverIdent(ident)
		}
	}

	// A pointer comparand puts the OTHER operand in pointer (box) context — but not when that
	// operand is itself an INTERFACE: `v == dequeueNil(nil)` (sync/poolqueue; v is `any`, the
	// comparand a defined pointer type) must compare v's held VALUE, and the box form emitted a
	// nonexistent `Ꮡv` (CS0103).
	lhsIsInterfaceType, _ := isInterface(lhsType)
	rhsIsInterfaceType, _ := isInterface(rhsType)

	// An ERASED pointer-core type parameter ([P *T]) reads as an interface (its underlying is
	// the constraint) but IS a pointer (ж<T>): without this the interface exclusion below
	// suppressed the box form for `p == nil`, comparing the deref'd value alias against
	// `default` (CS0019/CS8761 on an unconstrained T).
	if v.typeIsErasedPointerCore(lhsType) {
		lhsIsInterfaceType = false
	}

	if v.typeIsErasedPointerCore(rhsType) {
		rhsIsInterfaceType = false
	}

	// A CONSTRAINED type parameter compared against nil has NO operator to bind (CS8761): C# forbids
	// a user-defined operator on a type parameter, so the `x == default` form that every CONCRETE
	// site uses — correct there, because those are structs that DEFINE `operator ==` — does not
	// compile when the operand is the parameter. The family interface's IsNil property carries the
	// exact check, and the constraint already names that interface (`where M : IMap<K,V>` /
	// `where S : ISlice<E>`), so this is a CONSTRAINED call: no cast and no boxing.
	//
	// MAPS came first (`m == nil` — maps.Clone's nil-preserve guard; IMap.IsNil is backing-store
	// null, an allocated empty map is NOT nil). SLICES joined at go1.24, whose slices.Clone gained
	// `if s == nil { return nil }` where 1.23 had `return append(s[:0:0], s...)` and never compared.
	// The gate is WIDENED here rather than copied into a second arm: one rule that answers for both
	// families cannot drift the way two rules can, which is exactly how the sibling literal branches
	// of defect D came to disagree.
	//
	// CHANNELS take golib's one nilness rule as the pointer terms below do, not an IsNil member: IChannel
	// has none, and GoReflect.IsNilGoValue already answers a channel<T> and a generated named-channel
	// wrapper through the type's own `== nil` operator. A `[C ~chan E]` parameter compared with nil
	// (ApproxChanConstraint, P3's 2026-12-01 item 4b) emitted `c == default`, CS8761.
	//
	// POINTERS joined for TypeScript's checker (catalogue C4): a type parameter whose type set is all
	// plain pointer terms and is NOT erased (`[T *ast.Node | *ast.Symbol | *Type]`, or a generic TYPE's
	// `[P *T]`) has no family interface to constrain on, and its nil pointer arrives as C# null OR as
	// the typed-nil box, so the check is golib's one nilness rule (typeParamPointerTerms). APPROXIMATE pointer terms
	// (`[T ~*int]`) take the same check: a defined pointer type is then a type argument, so T is never erased and
	// `p == default` had nothing to bind either (typeParamNilablePointerTerms). A set that MIXES the kinds that have a
	// nil, `[T ~*int | ~[]int]`, has no family interface either.
	if isEqualityComparison {
		nilCompareOperand := func(operand ast.Expr, other ast.Expr) (string, bool) {
			if ident, ok := ast.Unparen(other).(*ast.Ident); !ok || ident.Name != "nil" {
				return "", false
			}

			tp, ok := types.Unalias(v.info.TypeOf(operand)).(*types.TypeParam)

			if !ok {
				return "", false
			}

			return v.typeParamNilCheck(tp, func() string { return v.convExpr(operand, nil) })
		}

		nilCheck, isNilCompare := nilCompareOperand(binaryExpr.X, binaryExpr.Y)

		if !isNilCompare {
			nilCheck, isNilCompare = nilCompareOperand(binaryExpr.Y, binaryExpr.X)
		}

		if isNilCompare {
			if binaryExpr.Op == token.NEQ {
				return "!" + nilCheck
			}

			return nilCheck
		}
	}

	// An `unsafe.Pointer` compared to another `unsafe.Pointer` renders as its BOX, not as its
	// address. Go compares unsafe.Pointer by IDENTITY, and golib's `Pointer : ж<uintptr>` already
	// answers exactly that: its overridden Equals compares PointerOrderToken, which the base
	// `==`/`!=` operators route through and which is nil-safe by construction (`IsNull ? 0`).
	// convIdent's pointer-context arm instead emits `x.Value`, the raw uintptr — right by accident
	// for two non-nil pointers, and a NullReferenceException on a nil one, because a nil
	// unsafe.Pointer local is `default`, a C# null reference. sync/atomic's TestLoadPointer /
	// TestStorePointer / TestSwapPointer each walk `testPointers()`, whose first element is nil,
	// and died there. Suppressing the pointer context is the whole fix: an unsafe.Pointer ident
	// then renders bare and the operator binds to the box.
	//
	// Scoped to equality with unsafe.Pointer on BOTH sides. Go admits no other pairing without a
	// conversion — a mixed `unsafe.Pointer == *T` or `== uintptr` is a type error — except against
	// untyped nil, which the dedicated nil arms above already handle and which never reaches here.
	unsafePointerIdentityCompare := (binaryExpr.Op == token.EQL || binaryExpr.Op == token.NEQ) &&
		isUnsafePointer(lhsType) && isUnsafePointer(rhsType)

	// An erased pointer-core operand counts as a pointer comparand too (a P-typed LOCAL holds
	// the box directly, so the other operand takes the box form exactly as against a `*T`).
	rhsIsPointer := isPointer(rhsType) || v.typeIsErasedPointerCore(rhsType)
	identContext.isPointer = (rhsIsPointer || leftIsDerefdPtrParam) && !lhsIsInterfaceType && !unsafePointerIdentityCompare

	// An untyped nil compared with an interface, a func, a slice, a map or a chan renders golib's
	// `nil`, as Go writes it (`nil == err`); see nilComparandRendersNil. The nil ident is the only
	// thing the context reaches.
	if isEqualityComparison && v.exprIsUniverseNil(binaryExpr.X) && v.nilComparandRendersNil(rhsType) {
		identContext.isPointer = true
	}

	// Two element address-ofs compared (`&x[i] == &y[j]`) take golib's Ꮡelem, which compares the element's
	// storage and index without a box (elementAddressCompare.go). Both operands or neither.
	elementLeft, elementRight, isElementAddressCompare := v.elementAddressCompare(binaryExpr, context)

	var leftOperand string

	if isElementAddressCompare {
		leftOperand = elementLeft
	} else if binaryExpr.Op == token.LAND || binaryExpr.Op == token.LOR {
		leftOperand = v.convShortCircuitLeft(binaryExpr.X, []ExprContext{identContext, basicLitContext})
	} else {
		leftOperand = v.convBinaryOperand(binaryExpr.X, []ExprContext{identContext, basicLitContext})
	}

	binaryOp := binaryExpr.Op.String()

	lhsIsPointer := isPointer(lhsType) || v.typeIsErasedPointerCore(lhsType)
	identContext.isPointer = (lhsIsPointer || rightIsDerefdPtrParam) && !rhsIsInterfaceType && !unsafePointerIdentityCompare

	if isEqualityComparison && v.exprIsUniverseNil(binaryExpr.Y) && v.nilComparandRendersNil(lhsType) {
		identContext.isPointer = true
	}

	var rightOperand string

	if isElementAddressCompare {
		rightOperand = elementRight
	} else if binaryExpr.Op == token.LAND || binaryExpr.Op == token.LOR {
		rightOperand = v.guardedBoolDeref(binaryExpr.Y, v.convShortCircuitOperand(binaryExpr.Y, []ExprContext{identContext, basicLitContext}))
	} else {
		rightOperand = v.convBinaryOperand(binaryExpr.Y, []ExprContext{identContext, basicLitContext})
	}

	// A method value compared with nil (`c.Get != nil`): a lambda or a method group has no type of its own for `==`, and
	// a bare lambda takes the comparison into its body.
	if isEqualityComparison && v.exprIsUniverseNil(binaryExpr.Y) {
		leftOperand = v.methodValueComparand(binaryExpr.X, leftOperand)
	} else if isEqualityComparison && v.exprIsUniverseNil(binaryExpr.X) {
		rightOperand = v.methodValueComparand(binaryExpr.Y, rightOperand)
	}

	// A binary op between a numeric-constrained TYPE PARAMETER and an untyped CONSTANT —
	// `n <= 0` in rand.N[Int intType] — leaves the constant as C# `int`, which the lifted
	// IComparisonOperators<Int, Int, bool> does not accept (CS0019). Go types the constant AS
	// the type parameter; materialize it via golib ConvertToType<Int>(…).
	wrapTypeParamConst := func(operandType types.Type, other ast.Expr, otherOperand string) string {
		tp, ok := types.Unalias(operandType).(*types.TypeParam)

		// convExpr has already materialized a constant Go types as the type parameter.
		if !ok || !typeParamIsRealNumeric(tp) || v.typeParamConstType(other) != nil {
			return otherOperand
		}

		if tv, ok := v.info.Types[other]; ok && tv.Value != nil {
			if otherType := v.info.TypeOf(other); otherType != nil {
				if basic, isBasic := otherType.(*types.Basic); types.Identical(otherType, tp) || (isBasic && basic.Info()&types.IsUntyped != 0) {
					return fmt.Sprintf("builtin.ConvertToType<%s>(%s)", v.getCSharpTypeName(tp), v.typeParamConstText(other, otherOperand))
				}
			}
		}

		return otherOperand
	}

	// A SHIFT count is typed independently in Go (never as the left operand's type parameter),
	// and the emission coerces it to int — wrapping it would cast ConvertToType<E>(1) to int
	// (CS0030). Only non-shift operators take the const materialization.
	if binaryExpr.Op != token.SHL && binaryExpr.Op != token.SHR {
		rightOperand = wrapTypeParamConst(lhsType, binaryExpr.Y, rightOperand)
	}

	leftOperand = wrapTypeParamConst(rhsType, binaryExpr.X, leftOperand)

	// A SLICED string literal renders as a bare `ReadOnlySpan<byte>` (`"012345678"u8[..n]`), and C#'s
	// `+` over UTF-8 spans is a LITERAL-only feature — a slice of a literal is not one, so
	// `"012345678"[:n] + "000000000"[:9-n]` (time's format_test.go) had no operator at all (CS9047).
	// Give the concat one `@string` operand and golib's `operator +(@string, ReadOnlySpan<byte>)` (and
	// its mirror) binds, leaving the OTHER half a span. The literal deliberately keeps its `u8` form:
	// Go slices a string by BYTES, so re-rendering it as a C# `string` and slicing that would index by
	// UTF-16 code units — right for ASCII, silently wrong for anything else. Only token.ADD is
	// affected; a comparison against a sliced literal already binds golib's span-aware operators.
	if binaryExpr.Op == token.ADD {
		if exprIsSlicedStringLiteral(binaryExpr.X) {
			leftOperand = fmt.Sprintf("((@string)%s)", leftOperand)
		} else if exprIsSlicedStringLiteral(binaryExpr.Y) {
			rightOperand = fmt.Sprintf("((@string)%s)", rightOperand)
		}
	}

	// A comparison of two string constants written as literals (`"a" < "b"`, `"ab" == "a" + "b"`) renders
	// both operands as `"…"u8` spans. C# has no relational operator on ReadOnlySpan<byte> (CS0019), and its
	// `==` on two spans compares their addresses, not their bytes. One `@string` operand binds golib's
	// byte-wise operator against the other span, as Go compares strings.
	if isComparisonOperator(binaryExpr.Op) && !context.usePattenMatch &&
		exprRendersAsStringSpan(binaryExpr.X) && exprRendersAsStringSpan(binaryExpr.Y) {
		leftOperand = fmt.Sprintf("((@string)%s)", leftOperand)
	}

	// A NAMED untyped STRING constant compared with an operand of a defined string type (`type M string`;
	// `m == p.X`, docker's `n == network.NetworkNone`) emits as an `@string` static, and C# then sees two
	// equally good operators: the defined type's generated `operator ==(M, ReadOnlySpan<byte>)` (the
	// constant through @string's implicit span conversion) and @string's own `operator ==(@string, @string)`
	// (the operand through M's implicit @string conversion) — CS9342. Go types the constant AS the defined
	// type, so the emission says so: `m == ((M)p.X)` binds M's own operator. A string LITERAL is not
	// affected (it emits as a `u8` span, which binds the span operator directly), except a multi-line raw
	// one or one holding a raw byte, which emit as an @string (stringLiteralRendersAsGoString).
	if isComparisonOperator(binaryExpr.Op) && !context.usePattenMatch {
		leftOperand = v.castNamedUntypedStringConst(binaryExpr.X, leftOperand)
		rightOperand = v.castNamedUntypedStringConst(binaryExpr.Y, rightOperand)
	}

	// A CONCATENATION meets the same pair: `unknownPrefix + s` with `s partialName` (protobuf's protodesc,
	// desc_resolve.go) sees the defined type's `operator +(ReadOnlySpan<byte>, partialName)` and @string's own
	// `operator +(@string, @string)` as equally good (CS9342), and Go types the constant as partialName here
	// too, so it takes the same cast and binds the defined type's same-type `+`. Only beside an operand that is
	// not itself an untyped constant: two of them fold to one untyped string, which keeps its @string form.
	if binaryExpr.Op == token.ADD {
		if !v.isUntypedStringConstExpr(binaryExpr.Y) {
			leftOperand = v.castNamedUntypedStringConst(binaryExpr.X, leftOperand)
		}

		if !v.isUntypedStringConstExpr(binaryExpr.X) {
			rightOperand = v.castNamedUntypedStringConst(binaryExpr.Y, rightOperand)
		}
	}

	if !context.usePattenMatch {
		// Check for comparisons between interface and pointer types. Go compares an interface
		// against a pointer by POINTER IDENTITY (the interface holds the *T); the interface value
		// is a generated IжAdapter wrapping the receiver box, and AreEqual unwraps adapters to
		// compare box identity. The old deref form (`iface == ~p`) boxed a COPY of the pointed-to
		// value — wrong identity semantics, and CS0019 once the adapter replaced the partial-struct
		// comparison operators (InterfaceImplementation's `zoo[0] == f`). An EMPTY interface takes the
		// same route: a pointer that reached the `any` through a non-empty interface is held as that
		// adapter, so C#'s reference `==` (CS0252) compared the adapter with the box and answered false
		// where Go answers true (context's `key == &cancelCtxKey`; AnyFromInterfacePointerCompare).
		if binaryOp == "==" || binaryOp == "!=" {
			lhsIsInterface, _ := isInterface(lhsType)
			rhsIsInterface, _ := isInterface(rhsType)

			// A CONCRETE comparable value against a non-empty interface (`err ==
			// ERROR_ENVVAR_NOT_FOUND`, error vs the Errno named numeric; syscall CS0019 x12)
			// also routes through AreEqual: Go compares the interface's dynamic type+value,
			// which AreEqual's boxed same-type value compare reproduces - no operator between
			// the interface and the implementing struct exists (user-defined operators must be
			// public, which an internal-scoped pair cannot declare). Excludes nil (the
			// dedicated nil arms above), pointers (box identity below), and interfaces.
			concreteOperand := func(t types.Type) bool {
				if t == nil || isPointer(t) {
					return false
				}

				if basic, ok := t.Underlying().(*types.Basic); ok && basic.Kind() == types.UntypedNil {
					return false
				}

				iface, _ := isInterface(t)
				return !iface
			}

			if (lhsIsInterface && rhsIsPointer) || (rhsIsInterface && lhsIsPointer) || (lhsIsInterface && rhsIsInterface) ||
				(lhsIsInterface && concreteOperand(rhsType)) || (rhsIsInterface && concreteOperand(lhsType)) {
				// The CONCRETE operand of an interface `==`/`!=` compares by BOX: AreEqual reflects on
				// the boxed values' runtime types (an early `leftType != right.GetType()` bail), so an
				// untyped constant that rendered as a bare C# `int` literal (System.Int32) fails
				// against the interface's boxed Go `int` (go2cs `nint`, a System.IntPtr) —
				// `e.Value != 1` wrongly reports unequal (container/list TestIssue6349) — and a named
				// untyped const rendered as its golib wrapper STRUCT matches no Go type at all. Cast
				// the constant to Go's DEFAULT TYPE for its kind so it boxes as Go's dynamic type,
				// mirroring the castArgToType treatment the interface-argument path already applies at
				// call sites (see untypedConstBoxCast) — the helper yields "" for the interface operand
				// and for any non-untyped-constant operand, so a bare int compared against a concrete
				// int (which never routes through AreEqual) stays untouched.
				leftOperand = v.applyUntypedConstBoxCast(binaryExpr.X, leftOperand)
				rightOperand = v.applyUntypedConstBoxCast(binaryExpr.Y, rightOperand)

				// The POINTER operand of a comparison against an EMPTY interface is converted to that interface
				// first, as Go does (`x == p` is `x == any(p)`), so a nil one crosses as its typed nil: bare, AreEqual
				// compared the interface's typed nil box with a C# null and answered false where Go answers true
				// (NamedPointerNilInterface's `x==p` for a named pointer and `z==up` for a *T). A non-nil pointer is
				// unchanged by the boundary treatment, so box identity still decides.
				// A directional channel crosses with its direction for the same reason (typedNilContainerAccessorFor), and a
				// value of a type parameter as the nil of its type argument.
				if lhsIsInterface && comparesAsTypedNil(rhsType) {
					rightOperand = v.boxPointerIntoEmptyInterface(lhsType, binaryExpr.Y, rightOperand)
				} else if rhsIsInterface && comparesAsTypedNil(lhsType) {
					leftOperand = v.boxPointerIntoEmptyInterface(rhsType, binaryExpr.X, leftOperand)
				}

				// Handle interface comparison with special runtime function
				if binaryOp == "==" {
					return fmt.Sprintf("AreEqual(%s, %s)", leftOperand, rightOperand)
				}

				return fmt.Sprintf("!AreEqual(%s, %s)", leftOperand, rightOperand)
			}

			// A NAMED array against the UNNAMED array it is written over (`h != sha256.Sum256(nil)` with
			// `type Hash [32]byte`, x/mod's sumdb/tlog): Go converts the unnamed side to the named type.
			// In C# both `Hash == Hash` and `array<byte> == array<byte>` apply, because the wrapper
			// converts implicitly both ways, so the comparison is ambiguous (CS0034). Cast the unnamed
			// side to the named type, which is the comparison Go makes. A channel and a pointer do the same.
			if named, ok := v.namedOverUnnamed(lhsType, rhsType); ok {
				rightOperand = fmt.Sprintf("((%s)(%s))", convertToCSTypeName(v.getAliasQualifiedTypeName(named, false)), rightOperand)
			} else if named, ok := v.namedOverUnnamed(rhsType, lhsType); ok {
				leftOperand = fmt.Sprintf("((%s)(%s))", convertToCSTypeName(v.getAliasQualifiedTypeName(named, false)), leftOperand)
			}
		} else if binaryOp == "<<" || binaryOp == ">>" {
			// Go zeroes (or, for a signed right shift, sign-extends) a shift whose count reaches or
			// exceeds the operand's width, but C#'s native shift MASKS the count (`n & 63`/`n & 31`,
			// and sub-int operands promote to `int` → `& 31`). So when the count is NOT provably in
			// [0, width) the shift must route through golib's Go-semantics guard (GoShift.Rsh/Lsh)
			// rather than the native operator. In scope only for a basic-integer left operand (a
			// NAMED [GoType] wrapper keeps its existing generated-operator emission); a constant,
			// masked, or modulo'd count that is provably bounded stays native (unchanged, ~zero churn).
			// A computed-constant left operand that MIXES a typed constant or a min/max into its untyped
			// arithmetic is folded to its value, typed to the shift (foldedMixedConstShiftOperand). It no
			// longer renders as a golib Untyped* wrapper, so it takes the guard like any typed operand.
			folded, isFolded := v.foldedMixedConstShiftOperand(binaryExpr)

			if isFolded {
				leftOperand = folded
			} else if integer, ok := v.floatLiteralShiftOperand(binaryExpr.X); ok {
				leftOperand = integer
			}

			if basic, width, inScope := v.shiftGuardWidth(binaryExpr); inScope && v.shiftCountGuarded(binaryExpr.Y, width) && (isFolded || !v.shiftLeftRendersAsUntypedWrapper(binaryExpr.X) || v.untypedConstCompoundShiftOperand(binaryExpr)) {
				return v.emitGuardedShift(binaryExpr, leftOperand, rightOperand, binaryOp, basic)
			}

			// An UNTYPED constant left operand in a NAMED integer context (`var c U32 = 1 << s`, `m & (1 << uint(i))` on
			// io/fs's FileMode, `(bias + 1) << s`) shifts at the named type's width in Go. The re-typing below writes it
			// through the underlying basic with C#'s native shift, which masks the count (`U32` 1 << 33 read 2, Go 0), and
			// the wrapper's own guarded operator never sees a constant. So a count not provably below the width takes the
			// underlying basic's guard, and the result converts to the named type: `(U32)(((uint32)1).Lsh(s))`.
			if basic, width, ok := v.namedUntypedConstShiftWidth(binaryExpr); ok && !isFolded && v.shiftCountGuarded(binaryExpr.Y, width) {
				namedCS := convertToCSTypeName(v.getAliasQualifiedTypeName(v.info.Types[binaryExpr].Type, false))
				return fmt.Sprintf("(%s)(%s)", namedCS, v.emitGuardedShift(binaryExpr, leftOperand, rightOperand, binaryOp, basic))
			}

			// An integer TYPE PARAMETER left operand shifts through IShiftOperators<T, int, T>, and .NET's operator
			// masks the count to the type argument's width (`x << 9` on a uint8 type argument read as `x << 1`), so a
			// count not provably below the narrowest width its constraint allows takes golib's generic guard,
			// `x.Lsh(n)`. An untyped constant left operand takes the shift's type, so convExpr has rendered it
			// `ConvertToType<T>(1)`, which is the receiver.
			if tp, ok := types.Unalias(v.info.TypeOf(binaryExpr)).(*types.TypeParam); ok {
				if width, ok := typeParamShiftWidth(tp); ok && v.shiftCountGuarded(binaryExpr.Y, width) {
					return v.emitGuardedShift(binaryExpr, leftOperand, rightOperand, binaryOp, nil)
				}
			}

			// A NAMED integer left operand shifts through its wrapper's generated operator, which guards the width
			// itself; an UNBOUNDED count reaches it widened as the guard above widens it (the wrapper's uint64 and
			// int64 overloads), never narrowed to `int`, which would turn `1 << 32` into 0 and a negative count into
			// a huge one. A literal count C# already reads as `int` is written as Go writes it, `x << 8`. The guard
			// above has taken every constant count that reaches the operand's width, so this one is below it.
			rawCount := rightOperand

			if _, width, named := v.namedShiftWidth(binaryExpr); named && v.shiftCountGuarded(binaryExpr.Y, width) {
				rightOperand = v.shiftCountUint64Operand(binaryExpr.Y, rightOperand)
			} else if !shiftCountIsIntLiteral(binaryExpr.Y) {
				rightOperand = v.intCastOperand(binaryExpr.Y, rightOperand)
			}

			// Go's shift operators bind at the multiplicative level (tighter than `+`/`-`),
			// but C#'s `<<`/`>>` bind looser than the additive operators. So Go's
			// `x>>4 + x` (meaning `(x>>4) + x`) would re-associate in C# as `x >> (4 + x)`.
			// The shift is built parenthesized, which every cast below relies on; an enclosing operator
			// drops parentheses it does not need when it composes its operands (unparenthesizedOperand).
			shiftExpr := fmt.Sprintf("(%s %s %s)", leftOperand, binaryOp, rightOperand)

			// A constant `>>` of a literal by a count C# would mask takes golib's guard at the literal's own
			// width (constRshMaskedReceiver), and the casts below type its result as they type the operator's
			if receiver, ok := v.constRshMaskedReceiver(binaryExpr, leftOperand, 0); ok {
				shiftExpr = fmt.Sprintf("(%s.Rsh(%s))", receiver, v.shiftCountUint64Operand(binaryExpr.Y, rawCount))
			}

			// When the shifted (left) operand is an untyped constant — `1 << k` — Go gives the
			// whole shift the type it assumes from context (e.g. uintptr when compared with a
			// uintptr), but the bare C# literal makes the result `int`, which then can't compare
			// or combine with the typed operand (CS0034). Re-type the shift to its resolved type.
			// A TIGHTENED const left operand (declared at the shift's own concrete type) normally
			// makes the retype redundant — EXCEPT for sub-int32 shift types, where the cast is
			// VALUE-CHANGING: C# promotes a narrow shifted operand to `int`, so without the
			// `(uint8)(…)` result cast Go's wraparound at the declared width is lost
			// (`const cb = 200; b + cb<<k` → Go 145, promoted C# 401). Keep the retype there.
			//
			// A COMPUTED constant in a named type's context (`var x wide = 6 / 2 << (n & 63)`) shifts at that type's
			// width too. Its count is bounded here (the guard above took the others), but the C# operands are
			// literals: the shift ran in 32 bits and read 24 where Go reads 103079215104, or an `int` met the named
			// type (CS0029). An operand that carries the type already keeps its form.
			compoundOperand := v.untypedConstCompoundShiftOperand(binaryExpr) ||
				!isFolded && v.namedComputedConstShiftOperand(binaryExpr, leftOperand)

			shiftType := v.info.Types[binaryExpr].Type

			// A constant shift inside a larger constant has no type in Go. In a constant of an unsigned type its literal takes
			// that type where C# computes the shift when the program runs, `3 + ((uint32)1 << (int)(bits))`.
			if context := v.unsignedConstShiftContext(binaryExpr); context != nil {
				shiftType = context
				compoundOperand = compoundOperand || !v.shiftsOneUntypedConst(binaryExpr)
			} else if !v.shiftsOneUntypedConst(binaryExpr) && v.computedLiteralShift(binaryExpr) {
				compoundOperand = true
			}

			if v.shiftsOneUntypedConst(binaryExpr) || compoundOperand {
				if shiftType != nil {
					if basic, ok := shiftType.Underlying().(*types.Basic); ok && basic.Info()&types.IsInteger != 0 && basic.Info()&types.IsUntyped == 0 {
						// Shift width is decided by the UNDERLYING basic type. For a NAMED numeric
						// (`type arenaIdx uint`), the result is additionally wrapped to the named type
						// *through* its underlying — `(arenaIdx)((nuint)1 << k)` — because the
						// `[GoType]` conversion only accepts its exact underlying, never C# `int`
						// (a bare `(arenaIdx)(1 << k)` is CS0030).
						underlyingCS := v.getCSharpTypeName(basic)
						resolvedCS := convertToCSTypeName(v.getAliasQualifiedTypeName(shiftType, false))
						// An alias of a basic type (`type ui = uintptr`) IS that type: only its spelling differs, so it is
						// not routed like a named type (TS readiness C19).
						isNamed := resolvedCS != underlyingCS && !aliasOfBasic(shiftType)

						wideBits := int64(64)

						if underlyingCS == "uint32" {
							wideBits = 32
						}

						if receiver, ok := v.constRshMaskedReceiver(binaryExpr, leftOperand, wideBits); ok && isWideShiftType(underlyingCS) {
							// The cast of the left operand below shifts at the type's width, and a count
							// that reaches it is masked there as well: a named type's `300 >> 40`, which
							// no guard above takes. The guard shifts the literal, and the result is typed.
							shiftExpr = fmt.Sprintf("(%s)(%s.Rsh(%s))", underlyingCS, receiver, v.shiftCountUint64Operand(binaryExpr.Y, rawCount))

							if isNamed {
								shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
							}
						} else if isWideShiftType(underlyingCS) && v.constShiftLosesBitsInType(binaryExpr, leftOperand, basic) {
							// The cast of the left operand below would drop bits that the shift moves into the type, or mask the count.
							// The constant is shifted as it is, `(uint32)(big >> 9)`, and the result takes the type.
							shiftExpr = fmt.Sprintf("(%s)%s", underlyingCS, shiftExpr)

							if isNamed {
								shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
							}
						} else if isWideShiftType(underlyingCS) {
							// A type that does not promote to `int` in a C# shift (uint/ulong/long/
							// nuint). Cast the LEFT operand so the shift is performed in that type —
							// casting the result would not help, as `1 << 63` already overflowed
							// `int` to a negative value before the cast (e.g. `(uint64)(1 << 63)`
							// → CS0221). `((uint64)1) << 63` shifts in uint64.
							// A LEFT operand that leads with a unary +/- (`-1 << bits`, archive/tar,
							// debug/dwarf) must be parenthesized: `(int64)-1` is parsed as the type
							// `int64` MINUS `1` (CS0119), not a cast, because the width type is a
							// using-ALIAS (int64=long, …) not a C# keyword. `(int64)(-1)` is unambiguous.
							castLeftOperand := leftOperand

							// A compound operand Go binds as tightly as the shift (`2*bias << n`) renders without its own
							// parentheses, and the cast would take only its first factor (`(nint)2 * bias`).
							if strings.HasPrefix(leftOperand, "-") || strings.HasPrefix(leftOperand, "+") || compoundOperand && v.needsParentheses(binaryExpr.X) {
								castLeftOperand = "(" + leftOperand + ")"
							}

							shiftExpr = fmt.Sprintf("((%s)%s %s %s)", underlyingCS, castLeftOperand, binaryOp, rightOperand)

							if isNamed {
								shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
							}
						} else if underlyingCS != "int" && underlyingCS != "nint" {
							// A narrow type (uint16/byte/…) promotes to `int` in the shift, so the
							// computation is correct; just re-type the result (through the underlying
							// for a named type).
							shiftExpr = fmt.Sprintf("(%s)%s", underlyingCS, shiftExpr)

							if isNamed {
								shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
							}
						} else if compoundOperand || underlyingCS == "nint" && (v.boundedShiftLeavesInt32(binaryExpr) || !isNamed && v.int32ShiftMisread(binaryExpr)) {
							// Underlying is `int`/`nint` and the operand is an UntypedInt wrapper
							// (untypedConstCompoundShiftOperand): cast the OPERAND so the shift runs at the
							// context's width, `((nint)(bias + 1) << (int)(s))`, as the wide arm does.
							// A bare literal or constant reference at Go `int` takes the same cast when its
							// bounded count can carry the shift out of 32 bits (boundedShiftLeavesInt32):
							// `((nint)1 << (int)(n & 63))`. So it does where a C# int would be read as one
							// (int32ShiftMisread): `((nint)1 << (int)(n & 15)) * 1000000`.
							castLeftOperand := leftOperand

							// A compound operand Go binds as tightly as the shift (`2*bias << n`) renders without its own
							// parentheses, and the cast would take only its first factor (`(nint)2 * bias`).
							if strings.HasPrefix(leftOperand, "-") || strings.HasPrefix(leftOperand, "+") || compoundOperand && v.needsParentheses(binaryExpr.X) {
								castLeftOperand = "(" + leftOperand + ")"
							}

							shiftExpr = fmt.Sprintf("((%s)%s %s %s)", underlyingCS, castLeftOperand, binaryOp, rightOperand)

							if isNamed {
								shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
							}
						} else if isNamed {
							// Underlying is `int`/`nint`; a named type over it still needs the cast
							// routed through the underlying — `(arenaIdx)(nint)(1 << k)`.
							shiftExpr = fmt.Sprintf("(%s)(%s)%s", resolvedCS, underlyingCS, shiftExpr)
						}
					}
				}
			} else if binaryExpr.Op == token.SHL {
				// A TYPED narrow-width shifted operand — `cb << k` where cb is a byte/int8/int16/
				// uint16 var or TYPED const — also loses Go's width semantics: C# promotes the
				// sub-int left operand to `int`, so `byte(200) << 1` computes 400 with no
				// wraparound where Go wraps to 144 at byte width. Re-type the result exactly as
				// the untyped-const narrow branch above does, keyed on the SHIFT EXPRESSION's
				// resolved Go type (int32-and-wider left operands already shift at their Go width
				// in C#, so only the four sub-int kinds take the cast). Right shifts need no cast:
				// a narrow operand zero-/sign-extends into the int-width shift, so the result
				// always fits the narrow width. A whole-expression Go CONSTANT is skipped — Go
				// constant arithmetic cannot overflow its type, and the wrap cast on a C#
				// compile-time constant expression would even be rejected in checked constant
				// evaluation (CS0221).
				if tv, ok := v.info.Types[binaryExpr]; ok && tv.Value == nil && tv.Type != nil {
					if basic, ok := tv.Type.Underlying().(*types.Basic); ok && isNarrowIntegerKind(basic.Kind()) {
						underlyingCS := v.getCSharpTypeName(basic)
						resolvedCS := convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false))

						shiftExpr = fmt.Sprintf("(%s)%s", underlyingCS, shiftExpr)

						// A NAMED narrow type routes through its underlying (see above) — the
						// `[GoType]` conversion accepts its exact underlying, never C# `int`.
						if resolvedCS != underlyingCS && !aliasOfBasic(tv.Type) {
							shiftExpr = fmt.Sprintf("(%s)%s", resolvedCS, shiftExpr)
						}
					}
				}
			}

			return shiftExpr
		}

		bitwiseOp := binaryOp == "&" || binaryOp == "|" || binaryOp == "^" || binaryOp == "&^"

		if binaryOp == "&^" {
			binaryOp = " & ~"
		} else {
			binaryOp = " " + binaryOp + " "
		}

		// bitwise operations need to be in parentheses in C# and usually case to target type
		if bitwiseOp {
			binaryType := v.info.Types[binaryExpr].Type
			var binaryTypeName string

			// The width predicates below decide by TYPE, so they read through an alias: `type ui = uintptr` (zeebo/xxh3)
			// names uintptr itself, and `ui(l) &^ 15` needs the uintptr complement cast (TS readiness C19). The casts
			// keep the spelling Go wrote, binaryTypeName. A NAMED type is a distinct type and keeps its own name here.
			var widthTypeName string

			if binaryType != nil {
				binaryTypeName = convertToCSTypeName(v.getAliasQualifiedTypeName(binaryType, false))
				widthTypeName = convertToCSTypeName(v.getAliasQualifiedTypeName(types.Unalias(binaryType), false))
			}

			// A named untyped-const operand (UntypedInt wrapper) resolves to `int` under a
			// bitwise operator — including the `~` of `&^` — which breaks a wider context
			// (`Float64bits(f) &^ signBit`, ulong, signBit=1<<63 → `ulong & int`, CS0019). Cast
			// such an operand to the result's UNDERLYING basic type so its width is preserved (the
			// underlying, not the named type — see concreteNumericCSType; `(Tag)c` would be CS0030).
			if operandCast := v.concreteNumericCSType(binaryType); operandCast != "" {
				if v.isUntypedNamedConstRef(binaryExpr.X) {
					leftOperand = fmt.Sprintf("(%s)%s", operandCast, leftOperand)
				}

				if v.isUntypedNamedConstRef(binaryExpr.Y) {
					rightOperand = fmt.Sprintf("(%s)%s", operandCast, rightOperand)
				}

				// go/types leaves the operands of a CONSTANT expression untyped, so an untyped-constant
				// SHIFT beside the operand just cast renders as a C# `int`, which C# sign-extends to OR
				// it with the unsigned one (CS0675, runtime's `1<<tracebackShift | tracebackAll`). Give
				// the shift the same cast. Only beside a cast named constant: casting every untyped
				// shift operand moved 14 corpus files (internal/zstd's `16 | 1<<24` tables, bidirule,
				// go/types, gccgoimporter) that draw no warning. A native-int result is skipped: the
				// block below already casts its computed operands, and a second cast doubled it.
				castPrefix := "(" + operandCast + ")"
				nativeResult := widthTypeName == "nuint" || widthTypeName == "nint" || widthTypeName == "uintptr"

				if !nativeResult && v.isUntypedNamedConstRef(binaryExpr.Y) && v.isUntypedConstShift(binaryExpr.X) && !strings.HasPrefix(leftOperand, castPrefix) {
					leftOperand = castPrefix + leftOperand
				}

				if !nativeResult && v.isUntypedNamedConstRef(binaryExpr.X) && v.isUntypedConstShift(binaryExpr.Y) && !strings.HasPrefix(rightOperand, castPrefix) {
					rightOperand = castPrefix + rightOperand
				}
			}

			// The right operand of `&^` is complemented (the operator was rendered `& ~`), and C#
			// applies `~` to a PROMOTED operand, so a BARE LITERAL complements as `int`. Whether
			// that binds depends on the enclosing result type, and exactly one concrete width has
			// no answer: `uint64`. A narrower-than-int result promotes to `int` and truncates
			// correctly under the enclosing result cast; `uint32 & int` promotes BOTH to `long` and
			// truncates the same way (debug/macho's `Magic32 &^ 1` is that shape and compiles);
			// `int64 & int` widens the int. But `ulong` and `int` share no type C# converts to, so
			// `^uint64(0) &^ 1` emits `~((uint64)0) & ~1` -> CS0019 (net/netip uint128_test.go:76,79).
			// Impose the result type so the complement happens in Go's width.
			//
			// A BasicLit is the ONLY operand shape that reaches `~` untyped, which is why the
			// predicate is the literal and not merely constness: a named untyped-const ref is cast
			// by the block above, a Go conversion (`uint64(1)`) already renders typed, and a
			// computed constant subtree carries the width cast from the shift-retype path
			// (`hi &^ (1 << 63)` emits `~(((uint64)1 << 63))` today). Casting those again would be
			// pure churn -- measured zero corpus movers with this predicate, and the whole point of
			// the deferral this closes was to know that number.
			//
			// `uint64`/`nuint`/`uintptr` are the three unsigned 64-bit results this file already
			// groups (see the constant-fold arm); the other two carry the same cast in the
			// native-int block below, and this completes the set.
			//
			// A NAMED type over uint64, uint or uintptr has the same gap (`nw(x) &^ 0xFF` was `nw & ~0xFF`, CS0019:
			// the wrapper has no `&` with `int`, and a negative `int` converts to none of its widths). Arithmetic of
			// literals beside either, `x &^ (1<<3 - 1)`, is a signed constant as well (complementsAsSigned). It takes
			// concreteNumericCSType's cast: the underlying for uint64 and uint, after which the wrapper's implicit
			// conversion binds, and the named type itself for uintptr (its UntypedInt bridge takes the literal).
			if binaryExpr.Op == token.AND_NOT {
				if v.complementsAsSigned(binaryExpr.Y, rightOperand, binaryTypeName) {
					castType := ""

					if widthTypeName == "uint64" {
						castType = binaryTypeName
					} else if v.namedOverWideUnsigned(binaryType) {
						castType = v.concreteNumericCSType(binaryType)
					}

					// C# reads `(uint64)+(x)` as a sum, and refuses to cast a negative constant to an unsigned type.
					if castType != "" && (strings.HasPrefix(rightOperand, "-") || strings.HasPrefix(rightOperand, "+")) {
						rightOperand = "(" + rightOperand + ")"
					}

					value := v.info.Types[binaryExpr.Y].Value
					negative := value != nil && value.Kind() == constant.Int && constant.Sign(value) < 0

					if castType != "" && (negative || nativeIntCastBeyond32Bit(castType, value)) {
						rightOperand = fmt.Sprintf("unchecked((%s)%s)", castType, rightOperand)
					} else if castType != "" {
						rightOperand = fmt.Sprintf("(%s)%s", castType, rightOperand)
					}
				}
			}

			// The same for a NAMED-numeric result — `tp & (1<<taggedPointerBits - 1)` (runtime
			// tagptr_64bit.go, taggedPointer over uint64): the computed mask renders as an
			// UntypedInt-typed C# expression, and `taggedPointer & int` has no operator (CS0019).
			// Cast the computed operand to the result's UNDERLYING basic (`(uint64)(1<<bits - 1)`
			// — the named type itself would be CS0030), after which the named operand's implicit
			// underlying conversion binds. Gated tightly to an ARITHMETIC-shaped constant operand
			// containing a named untyped-const ref: a BITWISE-shaped constant operand (`m0 & m`,
			// `a | b`) is recursively emitted with its own concrete `(type)(…)` wrap and casting
			// again just doubles it; pure-literal masks convert as C# constants and need no cast.
			arithConstOperand := func(operand ast.Expr) bool {
				for {
					paren, ok := operand.(*ast.ParenExpr)

					if !ok {
						break
					}

					operand = paren.X
				}

				binary, ok := operand.(*ast.BinaryExpr)

				if !ok {
					return false
				}

				switch binary.Op {
				case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
				default:
					return false
				}

				return v.isComputedConstOperand(operand) && v.containsUntypedNamedConstRef(operand)
			}

			if operandCast := v.concreteNumericCSType(binaryType); operandCast != "" &&
				widthTypeName != "nuint" && widthTypeName != "nint" && widthTypeName != "uintptr" {
				if arithConstOperand(binaryExpr.X) {
					leftOperand = v.castOfConstOperand(operandCast, binaryExpr.X, leftOperand)
				}

				if arithConstOperand(binaryExpr.Y) {
					rightOperand = v.castOfConstOperand(operandCast, binaryExpr.Y, rightOperand)
				}
			}

			// A computed untyped-constant operand — a mask like `(1 << k) - 1` or `~(pageSize - 1)`
			// — in a bitwise op with a NATIVE-int result (`nuint`/`nint`/`uintptr`) is emitted as a
			// bare C# `int` expression (it involves a non-const native value such as a cast, so it is
			// not a C# compile-time constant), so `nuint & ((1<<k)-1)` is `nuint & int` → CS0019. Cast
			// such an operand to the native result type. A bare literal is left alone (C#'s
			// constant-conversion implicitly fits it), and a named untyped-const ref is handled above.
			if widthTypeName == "nuint" || widthTypeName == "nint" || widthTypeName == "uintptr" {
				if own := v.ownNativeConstShiftCast(widthTypeName, binaryTypeName, binaryExpr.X, leftOperand); own != "" {
					leftOperand = own
				} else if v.isComputedConstOperand(binaryExpr.X) || v.isLargeIntLiteralOperand(binaryExpr.X) {
					leftOperand = castOfSigned(binaryTypeName, leftOperand)
				}

				// The right operand of `&^` is complemented (the operator was rendered `& ~`); `~`
				// promotes to `int`, so a CONSTANT operand `p &^ 15` becomes `nuint & ~15` =
				// `nuint & (int)-16` → CS0019 (a negative `int` does not convert to an unsigned native
				// type, even as a constant). Cast the complemented constant to the native type so the
				// complement is performed in that width (`& ~(uintptr)15`). A non-constant native
				// operand (`p &^ mask`) already complements correctly and is left alone.
				yConst := false

				if tv, ok := v.info.Types[binaryExpr.Y]; ok && tv.Value != nil {
					yConst = true
				}

				andNotConst := binaryExpr.Op == token.AND_NOT && yConst

				if own := v.ownNativeConstShiftCast(widthTypeName, binaryTypeName, binaryExpr.Y, rightOperand); own != "" {
					rightOperand = own
				} else if v.isComputedConstOperand(binaryExpr.Y) || v.isLargeIntLiteralOperand(binaryExpr.Y) || andNotConst {
					// A constant that leads with a sign is parenthesized: `(nint)-16` parses as `nint` MINUS 16
					// (CS0119), since the width type is a using-alias, not a C# keyword (the shift casts do the same).
					if strings.HasPrefix(rightOperand, "-") || strings.HasPrefix(rightOperand, "+") {
						rightOperand = "(" + rightOperand + ")"
					}

					rightOperand = fmt.Sprintf("(%s)%s", binaryTypeName, rightOperand)
				}
			}

			// The result cast exists for the types C# promotes (a sub-int operand computes in `int`) and for operands
			// C# types differently from Go; where C# already types the result as Go's, it is dropped
			// (bitwiseResultCastRedundant), and the operands shed parentheses C# does not need.
			composedLeft := unparenthesizedOperand(leftOperand, binaryExpr.X, binaryExpr.Op, false)
			composedRight := rightOperand

			// The right operand of `&^` renders after `~`, which binds to its first token only.
			if binaryExpr.Op != token.AND_NOT {
				composedRight = unparenthesizedOperand(rightOperand, binaryExpr.Y, binaryExpr.Op, true)
			}

			composed := v.joinWithOperandComments(binaryExpr, composedLeft, binaryOp, composedRight)

			if v.bitwiseResultCastRedundant(binaryExpr, binaryTypeName, leftOperand, rightOperand) {
				return "(" + composed + ")"
			}

			return fmt.Sprintf("(%s)(%s)", binaryTypeName, composed)
		}

		// ARITHMETIC only. When one operand references a *named* untyped numeric constant and the
		// other is a concrete numeric type, the constant's wrapper (`UntypedInt`/`UntypedFloat`) has
		// bidirectional implicit conversions, so e.g. `q1 * two32` (ulong * UntypedInt) resolves to
		// `int` (CS0029). Cast the untyped-const operand to the concrete operand's type. Bare
		// literals are not wrapped and follow normal C# rules, so this targets named consts — bare
		// (`q1 * two32`) or inside a COMPUTED constant operand (`arg0 + 4*goarch.PtrSize`, runtime
		// stkframe.go: the product renders as an UntypedInt-typed expression, so the whole sum types
		// as UntypedInt and breaks a following conversion or inference; pure-literal arithmetic like
		// `x + 2*3` has no wrapper and is left alone).
		//
		// A BARE named-const reference in a COMPARISON needs nothing here: the only such operand
		// shape that could not resolve is a BigInteger-backed reference (`x > Two129` — GoBigConst
		// has no implicit operator with `double`, CS0019), and bigIntegerConstMaterialization now
		// casts such a reference at the reference itself, in EVERY concrete numeric context.
		// Re-casting here would only double it (`(float64)(float64)Two129` — the bare-ident form
		// carries no parens, so the wholeExprIsCastOfType redundancy guard below does not recognize
		// it). A single wrapper-backed comparison operand resolves via its own implicit conversion
		// and was never cast — but a COMPUTED operand combining TWO DIFFERENT wrapper kinds (runtime
		// mgclimit_test.go's `procs * capacityPerProc`, UntypedInt * UntypedFloat) has neither an
		// operator overload of its own nor a concrete operand for the arithmetic case below to key
		// off, so it silently resolves through whichever primitive type BOTH wrappers happen to
		// share first (int32) — comparing that against a genuinely concrete `ulong` on the other
		// side is then CS0034, ambiguous between widening the ulong up and narrowing the int32's
		// wrapper-mediated result down. Comparison gets the identical arithmetic-operand treatment
		// below for exactly this computed-operand shape; a bare named-const reference is unaffected,
		// since untypedConstOperand's own bare-reference arm only recurses into a COMPUTED operand.
		var castLeft, castRight bool

		untypedConstOperand := func(operand ast.Expr) bool {
			if v.isUntypedNamedConstRef(operand) {
				return true
			}

			// A Go CONVERSION operand (`float64(1<<x) / 1e9`) already renders concretely
			// typed — casting again would just double the cast.
			if call, ok := operand.(*ast.CallExpr); ok && v.callExprIsTypeConversion(call) {
				return false
			}

			return v.isComputedConstOperand(operand) && (v.containsUntypedNamedConstRef(operand) || v.holdsUntypedBitOperation(operand))
		}

		// The COMPUTED-only half of untypedConstOperand — excludes a BARE named-const reference,
		// which a comparison resolves fine without help (see the comment above).
		computedUntypedConstOperand := func(operand ast.Expr) bool {
			return !v.isUntypedNamedConstRef(operand) && untypedConstOperand(operand)
		}

		switch binaryExpr.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
			castLeft = untypedConstOperand(binaryExpr.X)
			castRight = !castLeft && untypedConstOperand(binaryExpr.Y)
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			// A BARE named const also takes the cast when it is an untyped float or complex beside an
			// operand a double cannot hold exactly (lossyUntypedFloatComparand): the comparison then
			// runs at the operand's type, as Go's does.
			lhsType, rhsType = v.complexComparandType(binaryExpr.X, lhsType), v.complexComparandType(binaryExpr.Y, rhsType)
			castLeft = computedUntypedConstOperand(binaryExpr.X) || v.lossyUntypedFloatComparand(binaryExpr.X, rhsType)
			castRight = !castLeft && (computedUntypedConstOperand(binaryExpr.Y) || v.lossyUntypedFloatComparand(binaryExpr.Y, lhsType))
		}

		// A complex operand gives its own type to the constant beside it (complexConstOperand.go)
		switch binaryExpr.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.EQL, token.NEQ:
			var cast bool

			if leftOperand, cast = v.complexConstOperand(binaryExpr.X, leftOperand, rhsType, binaryExpr.Op, true); cast {
				castLeft, castRight = false, false
			} else if rightOperand, cast = v.complexConstOperand(binaryExpr.Y, rightOperand, lhsType, binaryExpr.Op, false); cast {
				castLeft, castRight = false, false
			}
		}

		// An operand whose own emission is ALREADY exactly this cast — the widened-const narrowing
		// above renders `(uint64)(4503599627370496L - 1)` for `1<<52 - 1` — needs no second one;
		// the same doubling the Go-conversion exclusion in untypedConstOperand guards against.
		if castLeft {
			if tn := v.constOperandCSType(rhsType); tn != "" && !wholeExprIsCastOfType(leftOperand, tn) {
				// A COMPUTED float const operand with a named-const ref, in a float64/float32
				// context, FOLDS to a single-rounded literal instead of casting the runtime
				// arithmetic (which rounds twice — the `1 / Ln10` double-round; see HOOK 1).
				if folded := v.foldedNamedFloatConstLiteral(binaryExpr.X, tn); folded != "" {
					leftOperand = folded
				} else if own := v.ownConstShiftCast(tn, binaryExpr.X, leftOperand); own != "" {
					leftOperand = own
				} else if v.needsParentheses(binaryExpr.X) {
					leftOperand = castOf(tn, leftOperand)
				} else {
					leftOperand = fmt.Sprintf("(%s)%s", tn, leftOperand)
				}
			}
		} else if castRight {
			if tn := v.constOperandCSType(lhsType); tn != "" && !wholeExprIsCastOfType(rightOperand, tn) {
				if folded := v.foldedNamedFloatConstLiteral(binaryExpr.Y, tn); folded != "" {
					rightOperand = folded
				} else if own := v.ownConstShiftCast(tn, binaryExpr.Y, rightOperand); own != "" {
					rightOperand = own
				} else if v.needsParentheses(binaryExpr.Y) {
					rightOperand = castOf(tn, rightOperand)
				} else {
					rightOperand = fmt.Sprintf("(%s)%s", tn, rightOperand)
				}
			}
		}

		// A narrow-integer (int8/uint8/int16/uint16) NON-CONSTANT arithmetic result COMPARED directly —
		// `v + 1 != MinInt8` (math's TestMaxInt/TestMaxUint) — keeps Go's modular-overflow value: C#
		// promotes the sub-int operands to `int`, so `int8(127) + 1` is 128 where Go wraps to -128 at
		// int8 width, flipping the comparison. Wrap each such operand at its own narrow width, exactly as
		// the narrow-arith DESTINATION casts already do (assignment/return/arg/shift). A CONSTANT operand
		// is left alone — a Go constant cannot overflow its type, and a wrap cast on a C# compile-time
		// constant expression is CS0221 (the shift-retype path guards the same way).
		switch binaryExpr.Op {
		case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
			leftOperand = v.narrowComparisonOperand(binaryExpr.X, leftOperand)
			rightOperand = v.narrowComparisonOperand(binaryExpr.Y, rightOperand)
		}

		// Go's `&&`/`||` on a NAMED boolean type (`type boolVal bool`) yields that named type,
		// which satisfies an interface return (`case boolVal: return x && y` in go/constant's
		// BinaryOp, returned as the `Value` interface). In C# the `[GoType("bool")]` struct that
		// models the named type has no logical operators, so `left && right` collapses to a bare
		// `bool` — returning it where the named type/interface is expected is CS0029. Cast each
		// operand to `bool`, apply the operator, then cast back to the named type so the result
		// keeps satisfying the interface. Mirrors the unary `!` handling in convUnaryExpr; a
		// predeclared-`bool` result keeps the bare form below (no golden churn).
		if (binaryExpr.Op == token.LAND || binaryExpr.Op == token.LOR) && v.isNamedBooleanType(binaryExpr) {
			typeName := convertToCSTypeName(v.getAliasQualifiedTypeName(v.getType(binaryExpr, false), false))
			return fmt.Sprintf("((%s)((bool)%s %s (bool)%s))", typeName,
				boolCastOperand(binaryExpr.X, leftOperand), binaryOp, boolCastOperand(binaryExpr.Y, rightOperand))
		}

		// A signed int/int32/int64 division or remainder that Go must check for a -1 divisor at run
		// time (MinInt / -1 wraps in Go and throws OverflowException in .NET) — see
		// signedDivisionOperations.go
		if binaryExpr.Op == token.QUO || binaryExpr.Op == token.REM {
			if tv, ok := v.info.Types[binaryExpr]; ok && tv.Value == nil {
				// A complex128 quotient divides as Go's runtime does, not as System.Numerics.Complex does —
				// see complexDivision.go
				if binaryExpr.Op == token.QUO {
					if quotient, ok := v.complexQuotientExpr(tv.Type, leftOperand, rightOperand); ok {
						return quotient
					}
				}

				if guarded, ok := v.signedDivisionExpr(binaryExpr.Op == token.QUO, tv.Type, binaryExpr.X, binaryExpr.Y, leftOperand, rightOperand); ok {
					return guarded
				}
			}
		}

		return v.joinWithOperandComments(binaryExpr,
			unparenthesizedOperand(leftOperand, binaryExpr.X, binaryExpr.Op, false), binaryOp,
			unparenthesizedOperand(rightOperand, binaryExpr.Y, binaryExpr.Op, true))
	}

	// A pattern against an INTERFACE operand (a tagless switch's `case y == 2:`, `y is 2`) tests the boxed
	// dynamic type, so an untyped constant takes Go's default type for it, as the AreEqual form above does.
	if isEqualityComparison {
		if lhsIsIface, _ := isInterface(lhsType); lhsIsIface {
			rightOperand = v.applyUntypedConstBoxCast(binaryExpr.Y, rightOperand)
		}
	}

	// Handle start of pattern match expression with "is" keyword. Go's `!=` has no C# pattern
	// operator spelling — `x is != y` is a parse error (CS1525); the negation pattern
	// `x is not y` carries the exact semantics. Relational ops (<, <=, >, >=) map verbatim.
	if context.declareIsExpr {
		switch binaryOp {
		case "==":
			binaryOp = ""
		case "!=":
			binaryOp = " not"
		default:
			binaryOp = " " + binaryOp
		}

		return fmt.Sprintf("%s is%s %s", leftOperand, binaryOp, rightOperand)
	}

	// Handle remaining pattern match expressions (an `or`-chained subsequent case value):
	switch binaryOp {
	case "==":
		binaryOp = ""
	case "!=":
		binaryOp = "not "
	default:
		binaryOp = binaryOp + " "
	}

	return fmt.Sprintf("%s%s", binaryOp, rightOperand)
}

// narrowUnsignedConstOperandExceeds reports a constant expression of a plain uint8, uint16 or uint32
// type, written in literals alone, with an untyped operand whose size is past uint32: the shape the
// narrow unsigned arm of overflowingConstLiteral folds. A unary root asks before it takes that fold,
// because every other unary constant keeps its operator form.
func (v *Visitor) narrowUnsignedConstOperandExceeds(expr ast.Expr) bool {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return false
	}

	basic, ok := types.Unalias(tv.Type).(*types.Basic)

	if !ok {
		return false
	}

	switch basic.Kind() {
	case types.Uint8, types.Uint16, types.Uint32:
		return !v.containsUntypedNamedConstRef(expr) && v.constExprOperandExceeds(expr, math.MaxUint32)
	}

	return false
}

// constExprHasBeyondInt32Operand reports whether any operand inside a constant expression exceeds
// int32 range — the condition that makes the literal path emit a `long` (`4294967296L`) and so the
// only shape a narrow-unsigned target cannot accept without a fold.
//
// It exists to keep that fold NARROW. Folding every narrow-unsigned constant expression flattens
// readable operator forms and, worse, erases named types whose identity is the emission's point
// (os's `ModeDevice | ModeCharDevice`); measured at 754 sites across 157 files before this bound
// was added. With it, the fold reaches exactly the constants that would otherwise not compile.
func (v *Visitor) constExprOperandExceeds(expr ast.Expr, limit uint64) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}

		inner, ok := n.(ast.Expr)

		// The whole expression is the FOLD ITSELF — its own value is what the target must accept,
		// never evidence that an OPERAND overflowed. Only proper subexpressions count, and they
		// are read by VALUE rather than by literal text: the operand that forces the widening is
		// usually computed (`1<<32` inside `1<<32 - 2`), so a text scan misses exactly the shape
		// this bound exists to admit.
		if !ok || inner == expr {
			return true
		}

		// Only an UNTYPED subexpression counts. A typed conversion carries its own width and emits
		// correctly on its own — `^uint32(0)` is 4294967295 but renders as a uint32 expression, so
		// runtime's `^uint32(0)/8 + 1` never needed a fold; counting it flattened the whole
		// class_to_divmagic table into 68 unchecked casts (regen 4). The shapes that genuinely
		// force the `long` widening are untyped: `1<<32 - 1`, `1<<32 - 2`.
		tv, recorded := v.info.Types[inner]

		if !recorded || tv.Value == nil {
			return true
		}

		if basicInner, isBasic := tv.Type.(*types.Basic); !isBasic || basicInner.Info()&types.IsUntyped == 0 {
			return true
		}

		folded := constant.ToInt(tv.Value)

		if folded.Kind() != constant.Int || constant.Sign(folded) == 0 {
			return true
		}

		// A negative operand widens the literal path by its size as a positive one does:
		// `-(-0x4000000000000000 >> 60)` against a uint8 slot emitted nint arithmetic (CS0266)
		if constant.Sign(folded) < 0 {
			folded = constant.UnaryOp(token.SUB, folded, 0)
		}

		// An operand past uint64 exceeds every limit, and has no C# literal at all: `(1 << 64) >> 40`
		// against a uint32 slot emitted an int32 shift whose count C# masks (CS0266 on the int result)
		if u, exact := constant.Uint64Val(folded); !exact || u > limit {
			found = true
			return false
		}

		return true
	})

	return found
}

// namedOverUnnamed reports the defined type when namedType is a defined array, channel or pointer type
// (`type Hash [4]byte`, `type queue chan int`, `type ref *int`) and other is the unnamed type below it.
// Each of the two C# types converts to the other and declares `==`. A channel of either direction is one
// C# type, so the direction does not matter.
func (v *Visitor) namedOverUnnamed(namedType, other types.Type) (*types.Named, bool) {
	named, ok := types.Unalias(namedType).(*types.Named)

	if !ok {
		return nil, false
	}

	switch unnamed := types.Unalias(other).(type) {
	case *types.Array, *types.Pointer:
		return named, types.Identical(named.Underlying(), unnamed)
	case *types.Chan:
		channel, ok := named.Underlying().(*types.Chan)

		return named, ok && types.Identical(channel.Elem(), unnamed.Elem())
	}

	return nil, false
}

// isUntypedConstShift reports whether expr is a shift whose recorded type is an untyped integer
// constant: an operand of a constant expression, which go/types never re-types to its context.
func (v *Visitor) isUntypedConstShift(expr ast.Expr) bool {
	shift, ok := unparenthesize(expr).(*ast.BinaryExpr)

	if !ok || (shift.Op != token.SHL && shift.Op != token.SHR) {
		return false
	}

	tv, ok := v.info.Types[shift]

	if !ok || tv.Value == nil || tv.Type == nil {
		return false
	}

	basic, ok := tv.Type.(*types.Basic)
	return ok && basic.Info()&types.IsUntyped != 0 && basic.Info()&types.IsInteger != 0
}

// joinWithOperandComments joins a binary expression's operands around its operator, with the comments Go has on
// the operands (class G, the owner's decision 3) when `-comments` is on: one between the left operand and the
// operator trails that operand; one between the operator and the right operand leads it on its line; and where Go
// breaks the line after the operator (always after a line comment) the C# breaks there too, the comment trailing
// the operator and the right operand on the next line, one level in. A comment is taken only when written here, so
// an arm that does not join this way leaves it pending, where it was written before.
func (v *Visitor) joinWithOperandComments(binaryExpr *ast.BinaryExpr, left, op, right string) string {
	if !v.options.includeComments {
		return left + op + right
	}

	if v.file == nil {
		v.file = v.fset.File(binaryExpr.Pos())
	}

	pending := func(from, to token.Pos) []token.Pos {
		var found []token.Pos

		for _, pos := range v.sortedCommentPos {
			if pos >= to {
				break
			}

			if _, ok := v.standAloneComments[pos]; ok && pos > from {
				found = append(found, pos)
			}
		}

		return found
	}

	take := func(positions []token.Pos) {
		for _, pos := range positions {
			delete(v.standAloneComments, pos)
			v.sortedCommentPos = removeCommentPos(v.sortedCommentPos, pos)
		}
	}

	builder := &strings.Builder{}
	builder.WriteString(left)

	// Between the left operand and the operator only a block comment on the operand's line can stay inline.
	if trailing := pending(binaryExpr.X.End(), binaryExpr.OpPos); len(trailing) > 0 {
		inline := true

		for _, pos := range trailing {
			comment := v.standAloneComments[pos]

			if !strings.HasPrefix(comment, "/*") || strings.Contains(comment, "\n") || v.goLine(pos) != v.goLine(binaryExpr.X.End()) {
				inline = false
			}
		}

		if inline {
			for _, pos := range trailing {
				builder.WriteString(" ")
				builder.WriteString(v.standAloneComments[pos])
			}

			take(trailing)
		}
	}

	leading := pending(binaryExpr.OpPos, binaryExpr.Y.Pos())

	if len(leading) == 0 {
		builder.WriteString(op)
		builder.WriteString(right)

		return builder.String()
	}

	for _, pos := range leading {
		if strings.Contains(v.standAloneComments[pos], "\n") {
			// a multi-line comment here keeps today's placement
			builder.WriteString(op)
			builder.WriteString(right)

			return builder.String()
		}
	}

	last := leading[len(leading)-1]
	breaks := strings.HasPrefix(v.standAloneComments[last], "//") || v.goLine(binaryExpr.Y.Pos()) > v.goLine(last)

	builder.WriteString(strings.TrimRight(op, " "))

	// A comment on the line where the operator (or the comment before it) ends trails it; one on a later
	// line takes a line of its own, as in Go.
	prevLine := v.goLine(binaryExpr.OpPos)

	for _, pos := range leading {
		if v.goLine(pos) == prevLine {
			builder.WriteString(" ")
		} else {
			builder.WriteString(v.newline)
			builder.WriteString(v.indent(v.indentLevel + 1))
		}

		builder.WriteString(v.standAloneComments[pos])
		prevLine = v.goLine(pos)
	}

	if breaks {
		builder.WriteString(v.newline)
		builder.WriteString(v.indent(v.indentLevel + 1))
	} else {
		builder.WriteString(" ")
	}

	builder.WriteString(right)
	take(leading)

	return builder.String()
}

// nilComparandRendersNil reports whether an untyped nil compared (`==`/`!=`) with an operand of
// type t renders golib's `nil` rather than the typeless `default`: t is an interface (`error` and
// `any` included), a func, a slice, a map or a chan. An interface or a func is a C# reference type,
// so `err != nil` binds golib's `operator !=(object?, NilType)`, which is `obj is not null`: the
// same test the reference comparison against `default` makes, now spelled as Go spells it. A slice,
// a map or a chan binds its own `operator ==(T, NilType)` (a named one's comes from go2cs-gen), the
// overload `x == default` already resolved to, so the spelling is all that changes; GolibTests
// NilHeaderEqualityTests proves that operator gives Go's answer for every way such a value is made.
//
// A type parameter keeps its own path, whatever its constraint: a map or slice core reads IsNil
// above, an erased pointer core is a pointer, and C# binds no user-defined operator on a type
// parameter (CS8761). Pointers already render `nil` through the pointer context.
func (v *Visitor) nilComparandRendersNil(t types.Type) bool {
	if t == nil {
		return false
	}

	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return false
	}

	switch t.Underlying().(type) {
	case *types.Interface, *types.Signature, *types.Slice, *types.Map, *types.Chan:
		return true
	}

	return false
}

// castNamedUntypedStringConst wraps operand, the emission of expr, in a cast to the defined string type Go
// typed it as, when expr is an untyped string constant other than a bare literal (a named constant, or an
// expression over them, isUntypedStringConstExpr) and that type is a defined (named) type whose underlying type
// is string. A bare literal is cast too when it renders as an @string (stringLiteralRendersAsGoString). Anything
// else is returned unchanged. A comparison operand takes it (convBinaryExpr), as does a
// concatenation operand beside a non-constant one, the right operand of `+=` (compoundConcatOperand) and an
// expression switch's case label (visitSwitchStmt), which builds its own `tag == label`.
func (v *Visitor) castNamedUntypedStringConst(expr ast.Expr, operand string) string {
	// A bare string LITERAL emits as a u8 span, which binds the defined type's span operator directly. Two literal
	// forms emit as an @string instead and meet the same tie: a raw string that spans lines and an interpreted one
	// holding a raw byte.
	if literal, isLiteral := ast.Unparen(expr).(*ast.BasicLit); isLiteral && !stringLiteralRendersAsGoString(literal.Value, operand) ||
		!v.isUntypedStringConstExpr(expr) {
		return operand
	}

	named, ok := types.Unalias(v.info.TypeOf(expr)).(*types.Named)

	if !ok {
		return operand
	}

	if basic, ok := named.Underlying().(*types.Basic); !ok || basic.Info()&types.IsString == 0 {
		return operand
	}

	switch ast.Unparen(expr).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.BasicLit:
		return fmt.Sprintf("((%s)%s)", v.getCSharpTypeName(named), operand)
	}

	// A constant EXPRESSION (`strconst.Bridge + "x"`) renders as an @string operator expression, so the
	// cast takes the whole of it: `((M)(strconst.Bridge + "x"u8))`. One that is already one parenthesized
	// group (`s + (prefix + "z")`) keeps its own parentheses rather than gaining a second pair.
	if isFullyParenthesized(operand) {
		return fmt.Sprintf("((%s)%s)", v.getCSharpTypeName(named), operand)
	}

	return fmt.Sprintf("((%s)(%s))", v.getCSharpTypeName(named), operand)
}

// compoundConcatOperand casts the right operand of `lhs += c` as convBinaryExpr casts a concatenation's: `acc += prefix`
// with `acc partialName` renders `acc = acc + prefix` in C#, and meets the same pair of equally good `+` operators
// (CS9342). visitAssignStmt calls it wherever a compound assignment renders its right side: the all-reassigned
// branch and each arm of the mixed branch. Any other statement, and any operand castNamedUntypedStringConst leaves
// alone, is returned unchanged.
func (v *Visitor) compoundConcatOperand(assignStmt *ast.AssignStmt, rhs ast.Expr, rhsExpr string) string {
	// A complex target gives its own type to a constant operand (complexConstOperand.go)
	if op, ok := complexAssignOperators[assignStmt.Tok]; ok {
		if cast, ok := v.complexConstOperand(rhs, rhsExpr, v.info.TypeOf(assignStmt.Lhs[0]), op, false); ok {
			return cast
		}
	}

	if assignStmt.Tok != token.ADD_ASSIGN {
		return rhsExpr
	}

	return v.castNamedUntypedStringConst(rhs, rhsExpr)
}

// isUntypedStringConstExpr reports whether expr is an untyped STRING constant built only from string
// literals, named constants whose declared type is untyped string, and `+` between them. A typed constant
// (`const None string`, or a constant of a defined type) already renders at its own type, so it is not one.
func (v *Visitor) isUntypedStringConstExpr(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return e.Kind == token.STRING
	case *ast.Ident, *ast.SelectorExpr:
		ident, _ := e.(*ast.Ident)

		if selector, isSelector := e.(*ast.SelectorExpr); isSelector {
			ident = selector.Sel
		}

		obj, ok := v.info.Uses[ident].(*types.Const)

		if !ok {
			return false
		}

		basic, ok := obj.Type().(*types.Basic)

		return ok && basic.Kind() == types.UntypedString
	case *ast.BinaryExpr:
		return e.Op == token.ADD && v.isUntypedStringConstExpr(e.X) && v.isUntypedStringConstExpr(e.Y)
	}

	return false
}

// boolCastOperand parenthesizes an operand of a named-bool && or || when it is itself a binary
// expression, so the (bool) cast placed in front of it covers the whole operand. A C# cast binds
// tighter than every binary operator: gonum/mat's `isUpper && i > j` (`type TriKind bool`) rendered
// `(bool)isUpper && (bool)i > j`, a cast of `i` alone (CS0030). An operand that renders whole in
// parentheses already (a nested named-bool && or ||, a parenthesized Go operand) and any other operand
// keep their form.
func boolCastOperand(operand ast.Expr, rendered string) string {
	if _, isBinary := operand.(*ast.BinaryExpr); isBinary && !isFullyParenthesized(rendered) {
		return "(" + rendered + ")"
	}

	return rendered
}

// methodValueComparand gives a method value compared with nil its delegate type: `((Func<nint>)(() => cʗ1.Get()))`.
func (v *Visitor) methodValueComparand(operand ast.Expr, rendered string) string {
	sel, ok := ast.Unparen(operand).(*ast.SelectorExpr)

	if !ok || !v.isMethodValue(sel, false) {
		return rendered
	}

	sig, ok := v.getExprType(sel).(*types.Signature)

	if !ok {
		return rendered
	}

	return fmt.Sprintf("((%s)(%s))", v.iifeDelegateType(sig), rendered)
}

// convBinaryOperand converts an operand of a binary expression. A func literal, which Go only compares with nil, takes
// parentheses: a C# lambda's body runs to the end of the expression, so `() => 1 == nil` is a function returning a
// bool. It states its result type too, as an operand has no delegate type to take it from.
func (v *Visitor) convBinaryOperand(operand ast.Expr, contexts []ExprContext) string {
	funcLit, ok := ast.Unparen(operand).(*ast.FuncLit)

	if !ok {
		return v.convExpr(operand, contexts)
	}

	lambdaContext := DefaultLambdaContext()
	lambdaContext.untypedInterfaceTarget = true

	return "(" + v.convExpr(funcLit, []ExprContext{lambdaContext}) + ")"
}

// holdsUntypedBitOperation reports whether a constant operand holds a bit operation that go/types left untyped, `-(3 &^ 1)` or
// `(3 | 1) * 2` beside an int64, and that is cast to its own type (convBinaryExpr's bitwise arm), golib's UntypedInt, which
// then is the type of all C# computes with it. go/types gives the operand its type whole, not what stands inside it.
func (v *Visitor) holdsUntypedBitOperation(operand ast.Expr) bool {
	switch e := ast.Unparen(operand).(type) {
	case *ast.UnaryExpr:
		return v.holdsUntypedBitOperation(e.X)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.AND, token.OR, token.XOR, token.AND_NOT:
			basic, ok := v.info.TypeOf(e).(*types.Basic)
			return ok && basic.Info()&types.IsUntyped != 0
		case token.SHL, token.SHR:
			return v.holdsUntypedBitOperation(e.X)
		}

		return v.holdsUntypedBitOperation(e.X) || v.holdsUntypedBitOperation(e.Y)
	}

	return false
}

// typeParamNilCheck is the C# test whether operand, a value of the type parameter tp, is Go's nil: `p == nil`, and a
// `case nil:` of a switch over p. It answers false where the comparison has an operator to bind or a rule of its own.
func (v *Visitor) typeParamNilCheck(tp *types.TypeParam, operand func() string) (string, bool) {
	if typeParamMapCore(tp) != nil || typeParamSliceCore(tp) != nil {
		return operand() + ".IsNil", true
	}

	if typeParamNilablePointerTerms(tp) && !v.typeIsErasedPointerCore(tp) || typeParamChanCore(tp) != nil || typeParamMixesNilableKinds(tp) {
		return "GoReflect.IsNilGoValue(" + operand() + ")", true
	}

	return "", false
}
