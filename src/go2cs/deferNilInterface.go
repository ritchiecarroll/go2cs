// deferNilInterface.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"strings"
)

// interfaceMethodValue reports whether an expression selects a method of an INTERFACE value, `c.Close` or one promoted
// through an embedded interface. Go reads the interface's method table where the selector is evaluated, so a nil
// interface panics there: at the `defer` or `go` statement, or at the method value, not when the method runs. A type
// parameter's method is not one: its C# receiver is the type argument, whatever that is.
func (v *Visitor) interfaceMethodValue(expr ast.Expr) bool {
	selectorExpr, ok := ast.Unparen(expr).(*ast.SelectorExpr)

	if !ok {
		return false
	}

	selection, ok := v.info.Selections[selectorExpr]

	if !ok || selection.Kind() != types.MethodVal {
		return false
	}

	if _, isTypeParam := types.Unalias(selection.Recv()).(*types.TypeParam); isTypeParam {
		return false
	}

	sig, ok := selection.Obj().Type().(*types.Signature)

	return ok && sig.Recv() != nil && types.IsInterface(sig.Recv().Type())
}

// interfaceCalleeForm picks the form a `defer` or `go` statement gives an interface method callee, which has to read the
// receiver at the statement (see interfaceMethodValue). A method group does, since C# refuses to bind one to null, and a
// method WITH results takes it as one without does: `defer(c.Close, ref ᒐ)` (golib's arity-0 `defer` and `go` have a Func
// twin that discards the result). Where a lambda is the form (a variadic method, a spread, an argument converted
// to an interface), the receiver is the thunk's nil-checked snapshot: `defer((ᴛ0, ᴛ1) => ᴛ0.Take(ᴛ1), builtin.nonnil(c), n, ref ᒐ)`.
func interfaceCalleeForm(paramCount int, renderLambdaParams, variadicCallee bool) (methodGroup, snapshot bool) {
	if paramCount == 0 {
		return !variadicCallee, variadicCallee
	}

	return !renderLambdaParams, renderLambdaParams && paramCount < 16
}

// nonNilInterface wraps a rendered interface receiver in golib's nil check, which panics as Go's method lookup does.
func nonNilInterface(receiver string) string {
	return "builtin.nonnil(" + receiver + ")"
}

// nonNilMethodValue nil-checks the receiver of a rendered interface method value whose result is discarded. C# drops a
// delegate nothing uses, and with it the null check that creating the delegate makes; Go still panics for `_ = c.Close`.
func (v *Visitor) nonNilMethodValue(expr ast.Expr, rendered string) string {
	if !v.interfaceMethodValue(expr) {
		return rendered
	}

	dot := strings.LastIndex(rendered, ".")

	if dot <= 0 || !isPlainIdentifier(rendered[dot+1:]) {
		return rendered
	}

	return nonNilInterface(rendered[:dot]) + rendered[dot:]
}

// deferGoInterfaceReceiver renders the interface a deferred or spawned call's method is promoted from, walked embed by
// embed, when it lies two or more embeds down (`outer{ *wrap }`, `wrap{ Closer }`): `defer(o.wrap.Value.Closer.Close, …)`.
// The struct's own promoted member would bind over the struct and read the interface when the call ran. "" for one embed
// down, which convSelectorExpr already walks, and past an embed hidden in another package, which does not bind from here.
func (v *Visitor) deferGoInterfaceReceiver(selectorExpr *ast.SelectorExpr) string {
	selection := v.info.Selections[selectorExpr]

	if !v.interfaceMethodValue(selectorExpr) || len(selection.Index()) < 3 {
		return ""
	}

	path, _ := promotedPath(selection)

	if path == nil || len(v.pathBeforeHiddenEmbed(path)) != len(path) {
		return ""
	}

	base := v.convExpr(selectorExpr.X, nil)

	if base == "" {
		return ""
	}

	return v.pointerPromotedWalk(selectorExpr, base, path)
}
