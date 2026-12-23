// boolTypeParam.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A value of a type parameter whose type set is bool alone, `[T ~bool]`. C# has no logical operator, condition,
// constant or conversion on a type parameter, so an expression of type T that is a bool in C# (a constant, a
// comparison, `!a`, `a && b`) becomes a T through golib's BoolToType<T>, and a T that stands where C# needs a bool (a
// condition, an operand of `!`, `&&` and `||`) becomes one through TypeToBool:
//
//	if !a && x == "on" { return true }
//	if (!builtin.TypeToBool(a) && x == "on"u8) { return builtin.BoolToType<T>(true); }
//
// The constant matters most: `v == true` compared a T with a C# bool, which built, and was false for every defined type.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// typeParamIsBool reports whether every term of the type parameter's type set has the underlying type bool.
func typeParamIsBool(tp *types.TypeParam) bool {
	terms := typeParamTermTypes(tp)

	for _, term := range terms {
		if basic, ok := term.Underlying().(*types.Basic); !ok || basic.Kind() != types.Bool {
			return false
		}
	}

	return len(terms) > 0
}

// boolTypeParamOf returns the bool type parameter that is expr's type, or nil.
func (v *Visitor) boolTypeParamOf(expr ast.Expr) *types.TypeParam {
	tv, ok := v.info.Types[expr]

	if !ok || !tv.IsValue() || tv.Type == nil {
		return nil
	}

	if tp, ok := types.Unalias(tv.Type).(*types.TypeParam); ok && typeParamIsBool(tp) {
		return tp
	}

	return nil
}

// markBoolSlots records every expression of a bool type parameter's type that stands where C# needs a bool.
func (v *Visitor) markBoolSlots(file *ast.File) {
	v.boolSlots = map[ast.Expr]bool{}

	mark := func(expr ast.Expr) {
		for expr != nil && v.boolTypeParamOf(expr) != nil {
			v.boolSlots[expr] = true

			paren, ok := expr.(*ast.ParenExpr)

			if !ok {
				return
			}

			expr = paren.X
		}
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			mark(n.Cond)
		case *ast.ForStmt:
			mark(n.Cond)
		case *ast.UnaryExpr:
			if n.Op == token.NOT {
				mark(n.X)
			}
		case *ast.BinaryExpr:
			if n.Op == token.LAND || n.Op == token.LOR {
				mark(n.X)
				mark(n.Y)
			}
		}

		return true
	})
}

// boolTypeParamText gives rendered, the C# of an expression of a bool type parameter's type, the type its place needs.
func (v *Visitor) boolTypeParamText(expr ast.Expr, rendered string) string {
	tp := v.boolTypeParamOf(expr)

	if tp == nil {
		return rendered
	}

	if _, isParen := expr.(*ast.ParenExpr); isParen {
		return rendered
	}

	switch isBool := v.boolTypeParamRendersBool(expr); {
	case isBool && !v.boolSlots[expr]:
		return fmt.Sprintf("builtin.BoolToType<%s>(%s)", v.getCSharpTypeName(tp), stripOuterParens(rendered))
	case !isBool && v.boolSlots[expr]:
		return fmt.Sprintf("builtin.TypeToBool(%s)", stripOuterParens(rendered))
	}

	return rendered
}

// boolTypeParamRendersBool reports whether expr, of a bool type parameter's type, is a bool in C#.
func (v *Visitor) boolTypeParamRendersBool(expr ast.Expr) bool {
	if v.info.Types[expr].Value != nil {
		return true
	}

	switch e := expr.(type) {
	case *ast.UnaryExpr:
		return e.Op == token.NOT
	case *ast.BinaryExpr:
		return true
	}

	return false
}

// boolTypeParamConversion renders a conversion with a bool type parameter on either end: `T(b)`, `bool(t)`, `flag(t)`
// and `U(t)`. It answers false for every other conversion. A conversion to an interface is one of those: `any(t)` boxes t
// as it is, with the type argument's own type, which `any(t).(T)` and a type switch then find.
func (v *Visitor) boolTypeParamConversion(callExpr *ast.CallExpr, arg ast.Expr, expr, targetTypeName string) (string, bool) {
	source, target := v.boolTypeParamOf(arg), v.boolTypeParamOf(callExpr)

	if source == nil && target == nil || source != nil && source == target {
		return expr, source != nil
	}

	if target == nil && types.IsInterface(v.info.TypeOf(callExpr)) {
		return expr, false
	}

	if source != nil {
		expr = fmt.Sprintf("builtin.TypeToBool(%s)", stripOuterParens(expr))
	}

	if target != nil {
		return fmt.Sprintf("builtin.BoolToType<%s>(%s)", targetTypeName, stripOuterParens(expr)), true
	}

	if targetTypeName == "bool" {
		return expr, true
	}

	return fmt.Sprintf("((%s)%s)", targetTypeName, expr), true
}
