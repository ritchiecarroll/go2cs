// floatToIntegerConversion.go - Gbtc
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

// floatToIntegerConversion renders the conversion of a float value to an integer type, `int64(f)`, as golib's
// `trunc<int64>(f)`. In range it is the cast's own answer. Out of range, and for NaN, Go leaves the value to the
// compiler: gc takes the processor's conversion instruction, while a C# cast saturates and reads NaN as 0, so
// `uint32(f)` with f -1.0 was 0 for gc's 4294967295. A narrower type drops bits after its conversion to int32 or
// int64, which golib's trunc does too.
//
// A defined target type wraps the result, `((Level)trunc<int32>(f))`, and a defined float type converts to the float64
// parameter by its own implicit operator. A constant has no conversion at run time, and a type parameter takes golib's
// ConvertToType or ConvertNumeric.
func (v *Visitor) floatToIntegerConversion(callExpr *ast.CallExpr, arg ast.Expr, targetTypeName string, expr string) (string, bool) {
	if tv, ok := v.info.Types[callExpr]; !ok || tv.Value != nil {
		return "", false
	}

	target := types.Unalias(v.info.TypeOf(callExpr))
	source := types.Unalias(v.info.TypeOf(arg))

	if target == nil || source == nil {
		return "", false
	}

	integer, ok := target.Underlying().(*types.Basic)

	if !ok || integer.Info()&types.IsInteger == 0 {
		return "", false
	}

	float, ok := source.Underlying().(*types.Basic)

	if !ok || float.Info()&types.IsFloat == 0 {
		return "", false
	}

	if wrappedWhole(expr) {
		expr = expr[1 : len(expr)-1]
	}

	if _, ok := target.(*types.Named); ok {
		return fmt.Sprintf("((%s)%s<%s>(%s))", targetTypeName, v.golibCall("trunc"), v.getCSharpTypeName(integer), expr), true
	}

	return fmt.Sprintf("%s<%s>(%s)", v.golibCall("trunc"), targetTypeName, expr), true
}
