// complexConstOperand.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// An untyped constant beside a COMPLEX operand. Go gives the constant the operand's type. In C# two emissions of such a
// constant convert both to and from the operand's type, so an operator between them is ambiguous (CS9342):
//
//   - a named complex constant, golib's UntypedComplex, beside a complex128: `x == magic`, `x += magic`;
//   - any complex constant beside a DEFINED complex type, whose generated struct has operators of its own:
//     `c * 2i` with `type C complex128`.
//
// The constant takes a cast to the operand's type: `x == (complex128)magic`, `c * (C)(2D.i())`.
//
// So does a real constant that is added to a complex128, multiplied with it, or has it subtracted. System.Numerics.Complex
// has operators with a `double` that leave the imaginary part of the constant out, and Go computes with its zero:
// `z * 2` of (+Inf+1i) is (+Inf+NaNi), and 3 - (1+0i) is (2+0i), not (2-0i). It is written `z * (complex128)2D`.

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// complexAssignOperators are the operators of the compound assignments a complex target has.
var complexAssignOperators = map[token.Token]token.Token{
	token.ADD_ASSIGN: token.ADD,
	token.SUB_ASSIGN: token.SUB,
	token.MUL_ASSIGN: token.MUL,
	token.QUO_ASSIGN: token.QUO,
}

// complexConstOperand casts the rendered constant operand to the type of the complex value beside it, and reports
// whether it did. An operand that is not an untyped constant, or that already has that type, keeps its rendering.
// The constant is the left or the right operand of op.
func (v *Visitor) complexConstOperand(operand ast.Expr, rendered string, beside types.Type, op token.Token, isLeft bool) (string, bool) {
	if beside == nil {
		return rendered, false
	}

	if _, isTypeParam := types.Unalias(beside).(*types.TypeParam); isTypeParam {
		return rendered, false
	}

	basic, ok := beside.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsComplex == 0 || basic.Info()&types.IsUntyped != 0 {
		return rendered, false
	}

	tv, ok := v.info.Types[operand]

	// `z * complex(2, 1)`: golib's complex answers a complex128, which converts to a defined type and it back (CS9342)
	call, isCall := ast.Unparen(operand).(*ast.CallExpr)
	makesComplex := isCall && v.isComplexKindConst(call) && v.onlyUntypedConstants(call.Args[0]) && v.onlyUntypedConstants(call.Args[1])

	if !ok || tv.Value == nil || !makesComplex && !v.onlyUntypedConstants(operand) {
		return rendered, false
	}

	_, defined := types.Unalias(beside).(*types.Named)

	// The operators of System.Numerics.Complex with a double beside it. `z - 2D` is right: a zero subtracted changes nothing.
	leavesZeroOut := !defined && basic.Kind() == types.Complex128 && constant.Sign(constant.Imag(tv.Value)) == 0 && !strings.Contains(rendered, ".i()") &&
		(op == token.ADD || op == token.MUL || op == token.SUB && isLeft)

	// A real literal, `c * 2D`, is a double, which converts to either type in one direction only.
	if !leavesZeroOut && !v.containsUntypedNamedConstRef(operand) && (!defined || unsignedLiteral.MatchString(rendered)) {
		return rendered, false
	}

	csType := convertToCSTypeName(v.getAliasQualifiedTypeName(beside, false))

	if strings.HasPrefix(rendered, "("+csType+")") || strings.HasPrefix(rendered, "(("+csType+")") {
		return rendered, true
	}

	if v.needsParentheses(operand) {
		return castOf(csType, rendered), true
	}

	return "(" + csType + ")" + rendered, true
}
