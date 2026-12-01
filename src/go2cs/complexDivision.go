// complexDivision.go - Gbtc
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
	"go/types"
)

// Go divides complex128 values through the runtime's complex128div: Smith's algorithm, then the C99 Annex G.5.1
// correction that turns a NaN quotient into infinities and zeros where one applies (`(1+0i)/0` is `(+Inf+NaNi)`). The
// emitted complex128 is System.Numerics.Complex, whose operator takes the other Smith branch when the divisor's parts
// have equal magnitude and has no such correction, so it answers `(NaN+NaNi)`. golib's builtin.quo(complex128,
// complex128) is a port of complex128div, and a complex128 quotient that is not a constant calls it, for the unnamed
// basic and for a type parameter whose type set holds complex128 (through the generic quo<T>):
//
//   - `a / b` is `quo(a, b)`;
//   - `x /= b` on a target that can be read twice is `x = quo(x, b)`, a map element `m.QuoAssign(key, b)`, and any
//     other target the `ref this` twin `x.QuoAssign(b)`, so the target is evaluated once.
//
// A named complex128 type divides through its generated operator, which go2cs-gen routes to the same method, and
// complex64 divides through golib's own struct, whose operator converts to complex128 and back as the Go compiler does.
// A constant quotient is folded when converting (complexConstLiteral).

// isUnnamedComplex128 reports whether t is the predeclared complex128, through any alias.
func isUnnamedComplex128(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)

	return ok && basic.Kind() == types.Complex128
}

// isComplex128TypeParam reports whether t is a type parameter whose type set holds complex128 (`[T ~complex64 |
// ~complex128]`, `[T complex128]`). Its division takes the generic quo<T>, whose complex128 arm divides as Go does; a
// complex64 or named instance falls through quo<T> to its own operator, which already does.
func isComplex128TypeParam(t types.Type) bool {
	tp, ok := types.Unalias(t).(*types.TypeParam)

	return ok && typeSetHoldsBasicKind(tp.Constraint(), func(kind types.BasicKind) bool { return kind == types.Complex128 }, map[types.Type]bool{})
}

// complexQuotientExpr renders a non-constant complex128 `a / b` -- the unnamed basic, or a type parameter whose type set
// holds it -- as golib's quo; ok is false for any other type.
func (v *Visitor) complexQuotientExpr(resultType types.Type, left, right string) (string, bool) {
	if !isUnnamedComplex128(resultType) && !isComplex128TypeParam(resultType) {
		return "", false
	}

	return fmt.Sprintf("%s(%s, %s)", v.golibCall("quo"), left, right), true
}

// complexCompoundAssign renders a compound `x /= b` on an unnamed complex128 target in the signedCompoundForm shape the
// assignment writer already applies; ok is false for any other target.
func (v *Visitor) complexCompoundAssign(assignStmt *ast.AssignStmt) (signedCompoundForm, bool) {
	if len(assignStmt.Lhs) != 1 || len(assignStmt.Rhs) != 1 {
		return signedCompoundForm{}, false
	}

	lhs := assignStmt.Lhs[0]
	lhsType := v.info.TypeOf(lhs)
	typeParam := isComplex128TypeParam(lhsType)

	if !isUnnamedComplex128(lhsType) && !typeParam {
		return signedCompoundForm{}, false
	}

	if isSideEffectFreeLvalue(lhs) {
		return signedCompoundForm{operator: fmt.Sprintf(" = %s(%s, ", v.golibCall("quo"), v.convExpr(lhs, nil)), close: true}, true
	}

	// A type parameter's target that cannot be read twice keeps the plain operator, as the signed-division rule does: a
	// `ref this` receiver of a type parameter needs a struct constraint.
	if typeParam {
		return signedCompoundForm{}, false
	}

	if index, ok := ast.Unparen(lhs).(*ast.IndexExpr); ok {
		if containerType := v.info.TypeOf(index.X); containerType != nil {
			if _, isMap := containerType.Underlying().(*types.Map); isMap {
				return signedCompoundForm{
					target:   v.convExpr(index.X, nil),
					operator: fmt.Sprintf(".QuoAssign(%s, ", v.convExpr(index.Index, nil)),
					close:    true,
				}, true
			}
		}
	}

	return signedCompoundForm{operator: ".QuoAssign(", close: true}, true
}
