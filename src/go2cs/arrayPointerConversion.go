// arrayPointerConversion.go - Gbtc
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
	"strings"
)

// arrayPointerConversionEmission renders Go's conversion of a pointer to an array to a pointer to another array type of
// the same underlying type, with `type arr [3]int` and `type sib [3]int`:
//
//	(*[3]int)(&b)    Ꮡb.Reinterpret<arr, array<nint>>()
//	(*sib)(&b)       Ꮡb.Reinterpret<arr, sib>()
//	(*arr)(&a)       Ꮡa.Reinterpret<array<nint>, arr>()
//
// arg is the converted pointer; argElem and resultElem are the two pointees. Go's result is the same pointer: a write
// through either is read through the other, two conversions of one pointer are equal and one map key, and a nil pointer
// converts to nil. golib's Reinterpret answers all of that with a pointer that shares the source's elements and has its
// identity (SharedArrayBox). It used to be a new box over the elements, `Ꮡ((Ꮡb).Value.Value)`, which was equal to nothing
// and dereferenced its source, so a nil one panicked; the third form was a cast C# does not have (CS0030).
//
// A conversion passed straight to a parameter lowered to `ref` never gets here: it passes a value over the same
// elements and makes no pointer (convCallExpr's ref arguments).
func (v *Visitor) arrayPointerConversionEmission(arg ast.Expr, argElem types.Type, resultElem types.Type) (string, bool) {
	if _, ok := argElem.Underlying().(*types.Array); !ok || types.Identical(argElem, resultElem) ||
		!types.Identical(argElem.Underlying(), resultElem.Underlying()) {
		return "", false
	}

	if emission, ok := v.freshArrayPointerEmission(arg, argElem, resultElem); ok {
		return emission, true
	}

	identContext := DefaultIdentContext()
	identContext.isPointer = true

	return fmt.Sprintf("%s.Reinterpret<%s, %s>()",
		v.parenthesizeConversionBase(arg, v.convExpr(arg, []ExprContext{identContext})),
		convertToCSTypeName(v.getAliasQualifiedTypeName(argElem, false)),
		convertToCSTypeName(v.getAliasQualifiedTypeName(resultElem, false))), true
}

// freshArrayPointerEmission renders the conversion where the pointer converted is `new` of an unnamed array, reflect's
// `(*MyBytesArray0)(new([0]byte))` or Go 1.26's `(*row)(new(raw))`. No other name reaches that array, so the defined type
// is constructed over it, as `&MyBytesArray{…}` is: `Ꮡ(new MyBytesArray0(new array<byte>(0)))`, `Ꮡ(new row(raw.Clone()))`.
func (v *Visitor) freshArrayPointerEmission(arg ast.Expr, argElem types.Type, resultElem types.Type) (string, bool) {
	call, isCall := ast.Unparen(arg).(*ast.CallExpr)

	if !isCall {
		return "", false
	}

	if ident, isIdent := ast.Unparen(call.Fun).(*ast.Ident); !isIdent || ident.Name != "new" || !v.identIsUniverseBuiltin(ident) {
		return "", false
	}

	_, argUnnamed := types.Unalias(argElem).(*types.Array)
	_, resultNamed := types.Unalias(resultElem).(*types.Named)
	allocation := v.convExpr(ast.Unparen(arg), nil)

	if !argUnnamed || !resultNamed || !strings.HasPrefix(allocation, AddressPrefix+"(") || !isFullyParenthesized(strings.TrimPrefix(allocation, AddressPrefix)) {
		return "", false
	}

	return fmt.Sprintf("%s(new %s%s)", AddressPrefix,
		convertToCSTypeName(v.getAliasQualifiedTypeName(resultElem, false)), strings.TrimPrefix(allocation, AddressPrefix)), true
}
