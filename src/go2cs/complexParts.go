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
	"math"
	"strings"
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

// foldedComplexArgument renders an argument of complex(re, im) that is a constant expression whose C# form would give the
// part another value than Go, and returns "" where the form Go wrote is right. go/types gives such an argument no type,
// so the folds of the other float constants, which go by the type, do not take it. A name or a literal rounds once as it
// stands, and so does a part of a named constant, `real(c)`. An integer expression in a complex128 is exact in C#, but two
// of them take the float32 form of complex: one that float32 does not hold is cast to float64. In a complex64 its literals
// are float32 ones, and it folds where their steps miss Go's value. Any other expression folds unless its C# steps are
// known to give Go's value.
func (v *Visitor) foldedComplexArgument(arg ast.Expr, isFloat32 bool) string {
	operand := ast.Unparen(arg)

	switch e := operand.(type) {
	case *ast.BasicLit:
		return ""
	case *ast.Ident, *ast.SelectorExpr:
		// A negative constant that rounds to zero is 0, without the sign C# would leave on it.
		if !v.namesNegativeUntypedConst(operand) || roundedConstFloat(v.info.Types[operand].Value, isFloat32) != 0 {
			return ""
		}
	case *ast.CallExpr:
		if v.isComplexPartOfName(e) {
			return ""
		}
	}

	tv := v.info.Types[operand]
	basic, ok := tv.Type.(*types.Basic)

	if !ok || tv.Value == nil || basic.Info()&types.IsUntyped == 0 || tv.Value.Kind() == constant.Complex {
		return ""
	}

	value := roundedConstFloat(tv.Value, isFloat32)

	isInteger := basic.Info()&types.IsInteger != 0

	if isInteger && !isFloat32 {
		if value == roundedConstFloat(tv.Value, true) {
			return ""
		}

		return castOf("float64", v.convExpr(arg, nil))
	}

	stepped, ok := 0.0, false

	if isLiteralConst(operand, true) {
		stepped, ok = v.steppedLiteralValue(operand, isFloat32)
	} else if !isFloat32 {
		stepped, ok = v.steppedEmittedValue(operand)
	}

	if isInteger && !ok {
		return ""
	}

	if ok && math.Float64bits(stepped) == math.Float64bits(value) {
		return ""
	}

	return fmt.Sprintf("/* %s */ %s%s", strings.TrimSpace(v.getPrintedNode(operand)), exactFloatText(tv.Value, "", isFloat32), realLiteralSuffix(isFloat32))
}

// isComplexPartOfName reports whether callExpr is `real(c)` or `imag(c)` of a named constant c.
func (v *Visitor) isComplexPartOfName(callExpr *ast.CallExpr) bool {
	name, ok := ast.Unparen(callExpr.Fun).(*ast.Ident)

	if !ok || name.Name != "real" && name.Name != "imag" || len(callExpr.Args) != 1 {
		return false
	}

	_, isBuiltin := v.info.Uses[name].(*types.Builtin)

	return isBuiltin && v.isUntypedNamedConstRef(ast.Unparen(callExpr.Args[0]))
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
