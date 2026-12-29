// complexParts.go - Gbtc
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

// isConstPastFloat64 reports whether a float or complex constant is larger than any float64, `1e400 / 3` or `1e1300`. No C#
// type holds it. Go computes with it all the same, and only a value that is stored has to fit its type, so every use is an
// operand of a constant expression. An integer past 64 bits is no such constant: it is a GoBigConst.
func isConstPastFloat64(val constant.Value) bool {
	return val != nil && (val.Kind() == constant.Float || val.Kind() == constant.Complex) && constNeedsGoBigConst(val)
}

// constPastFloat64Note is what stands in the C# for the declaration of such a constant.
func constPastFloat64Note(name string, val constant.Value, source string) string {
	if source == "" {
		source = val.String()
	}

	return fmt.Sprintf("// const %s = %s; past float64: an expression that uses it is written as its value",
		name, strings.Join(strings.Fields(source), " "))
}

// usesConstPastFloat64 reports whether expr names a constant past float64, or writes one as a literal.
func (v *Visitor) usesConstPastFloat64(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.Ident:
			if used, ok := v.info.Uses[node].(*types.Const); ok {
				found = found || isConstPastFloat64(used.Val())
			}
		case *ast.BasicLit:
			if node.Kind == token.FLOAT || node.Kind == token.IMAG {
				found = found || isConstPastFloat64(v.info.Types[node].Value)
			}
		}

		return !found
	})

	return found
}

// foldedConstPart is the value of a float constant that uses a constant past float64, or has a step that C# does not compute
// (constStepOutOfReach.go), at the width of its place, or "" for any other expression: an argument of
// `complex(third/1e400, 1)`, and a call `real(c)` or `imag(c)`.
func (v *Visitor) foldedConstPart(expr ast.Expr, isFloat32 bool) string {
	tv := v.info.Types[expr]

	if tv.Value == nil {
		return ""
	}

	operand := ast.Unparen(expr)

	if call, ok := operand.(*ast.CallExpr); ok && v.isComplexPart(call) {
		operand = ast.Unparen(call.Args[0])
	}

	_, isBinary := operand.(*ast.BinaryExpr)
	_, isUnary := operand.(*ast.UnaryExpr)

	isWide := constExprIsIntLiteralArithmetic(operand) && !fitsInt64(v.info.Types[operand].Value)

	if !v.usesConstPastFloat64(expr) && !((isBinary || isUnary) && (isWide || v.isStepOutOfReach(operand, false, false))) {
		return ""
	}

	suffix := "D"

	if isFloat32 {
		suffix = "F"
	}

	return fmt.Sprintf("/* %s */ %s%s", strings.TrimSpace(v.getPrintedNode(expr)),
		exactFloatText(constant.ToFloat(tv.Value), "", isFloat32), suffix)
}
