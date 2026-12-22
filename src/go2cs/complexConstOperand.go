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

package main

import (
	"go/ast"
	"go/types"
	"strings"
)

// complexConstOperand casts the rendered constant operand to the type of the complex value beside it, and reports
// whether it did. An operand that is not an untyped constant, or that already has that type, keeps its rendering.
func (v *Visitor) complexConstOperand(operand ast.Expr, rendered string, beside types.Type) (string, bool) {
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

	if tv, ok := v.info.Types[operand]; !ok || tv.Value == nil || !v.onlyUntypedConstants(operand) {
		return rendered, false
	}

	_, defined := types.Unalias(beside).(*types.Named)

	// A real literal, `c * 2D`, is a double, which converts to either type in one direction only.
	if !v.containsUntypedNamedConstRef(operand) && (!defined || unsignedLiteral.MatchString(rendered)) {
		return rendered, false
	}

	csType := convertToCSTypeName(v.getAliasQualifiedTypeName(beside, false))

	if strings.HasPrefix(rendered, "("+csType+")") {
		return rendered, true
	}

	if v.needsParentheses(operand) {
		return castOf(csType, rendered), true
	}

	return "(" + csType + ")" + rendered, true
}
