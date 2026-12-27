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
	"go/token"
	"go/types"
)

// constantComplexPart renders `real(c)` or `imag(c)` of an untyped constant that C# would take at the wrong width. golib
// has the two parts of a complex64 and of a complex128, and C# picks complex64 for a constant that converts to both, so
// `fmt.Println(real(c))` printed a float32. The operand is cast to the complex type of the call's own float type:
// `real((complex128)c)`. An operand whose rendering is complex already is left as it is.
func (v *Visitor) constantComplexPart(name string, callExpr *ast.CallExpr) (string, bool) {
	if name != "real" && name != "imag" || len(callExpr.Args) != 1 || v.info.Types[callExpr].Value == nil {
		return "", false
	}

	arg := callExpr.Args[0]

	if folded := v.foldedConstPart(callExpr, isFloat32Type(v.info.TypeOf(callExpr))); folded != "" {
		return folded, true
	}

	if !v.containsUntypedNamedConstRef(arg) && v.rendersAsComplex(arg) {
		return "", false
	}

	complexType := types.Typ[types.Complex128]

	if part, ok := v.info.TypeOf(callExpr).Underlying().(*types.Basic); ok && part.Kind() == types.Float32 {
		complexType = types.Typ[types.Complex64]
	}

	complexName, operand := v.getCSharpTypeName(complexType), v.convExpr(arg, nil)

	if _, isIdent := arg.(*ast.Ident); isIdent {
		return fmt.Sprintf("%s((%s)%s)", name, complexName, operand), true
	}

	return fmt.Sprintf("%s(%s)", name, castOf(complexName, operand)), true
}

// rendersAsComplex reports whether a constant operand is written with an imaginary literal, a typed complex constant or a
// `complex(re, im)` call, each of which gives its C# rendering a complex type.
func (v *Visitor) rendersAsComplex(operand ast.Expr) bool {
	found := false

	ast.Inspect(operand, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BasicLit:
			found = found || node.Kind == token.IMAG
		case *ast.Ident:
			switch used := v.info.Uses[node].(type) {
			case *types.Const:
				basic, isBasic := used.Type().Underlying().(*types.Basic)
				found = found || isBasic && basic.Info()&types.IsComplex != 0
			case *types.Builtin:
				found = found || used.Name() == "complex"
			}
		}

		return !found
	})

	return found
}
