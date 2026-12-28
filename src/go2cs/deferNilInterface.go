// deferNilInterface.go - Gbtc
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
// receiver at the statement (see interfaceMethodValue). A method group does, since C# refuses to bind one to null:
// `defer(c.Lock, ref ᒐ)`, and `deferᶠ(c.Close, ref ᒐ)` for a method with a result. Where a lambda is the form (a variadic
// method, a spread, an argument converted to an interface, a spawned method with a result), the receiver is the thunk's
// nil-checked snapshot: `defer((ᴛ0, ᴛ1) => ᴛ0.Take(ᴛ1), builtin.nonnil(c), n, ref ᒐ)`, `goǃ(ᴛ0 => ᴛ0.Close(), builtin.nonnil(c))`.
func interfaceCalleeForm(paramCount int, renderLambdaParams, variadicCallee bool) (methodGroup, snapshot bool) {
	if paramCount == 0 {
		return !variadicCallee, variadicCallee
	}

	return !renderLambdaParams, renderLambdaParams
}

// dropInterfaceGroupCapture removes a deferred or spawned interface call's capture copies when its form is a method group
// with no argument, `deferᶠ(c.Close, ref ᒐ)`: creating the delegate reads the receiver at the statement, so nothing is
// captured and the copy (`var cʗ1 = c;`) would only repeat the read. A spawned method with a result takes a lambda, whose
// receiver is a snapshot argument, also read at the statement.
func (v *Visitor) dropInterfaceGroupCapture(stmt ast.Stmt, call *ast.CallExpr) {
	if len(call.Args) != 0 || !v.interfaceMethodValue(call.Fun) {
		return
	}

	hasLiteral := false

	ast.Inspect(call.Fun, func(n ast.Node) bool {
		_, isLiteral := n.(*ast.FuncLit)
		hasLiteral = hasLiteral || isLiteral
		return !hasLiteral
	})

	if !hasLiteral {
		delete(v.lambdaCapture.stmtCaptures, stmt)
	}
}

// witnessReceiverSnapshot moves the receiver of a deferred or spawned call through a shape witness into the thunk's `ᴛ0`
// slot, `defer(ᴛ0 => TΔcloser.Close(ᴛ0), Ꮡb.Value.c, ref ᒐ)`: Go evaluates b.c at the statement, and the thunk would read
// it when it runs. An identifier is copied by the statement's capture copy already, unless its value can hold an array, which
// that copy shares. It returns the snapshot, "" for any other call, and the thunk's call.
func (v *Visitor) witnessReceiverSnapshot(call *ast.CallExpr, rendered string) (string, string) {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok {
		return "", rendered
	}

	if _, isIdent := ast.Unparen(selector.X).(*ast.Ident); isIdent && v.typeParamReceiverCopyType(selector) == nil {
		return "", rendered
	}

	witnessFunc, receiver, ok := v.shapeWitnessCallParts(call)

	if !ok || !strings.HasPrefix(rendered, witnessFunc+"("+receiver) {
		return "", rendered
	}

	thunkCall := fmt.Sprintf("%s(%s0%s", witnessFunc, TempVarMarker, rendered[len(witnessFunc)+1+len(receiver):])

	return v.deferGoReceiverCopy(call, receiver), thunkCall
}

// nonNilInterface wraps a rendered interface receiver in golib's nil check, which panics as Go's method lookup does.
func nonNilInterface(receiver string) string {
	return "builtin.nonnil(" + receiver + ")"
}

// typeParamMethodValue reports a method value off a type parameter that keeps its C# constraint. Its type argument can be an
// interface, whose value can be nil.
func (v *Visitor) typeParamMethodValue(expr ast.Expr) bool {
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)

	if !ok || !selectsInterfaceMethod(v.info.Selections[selector]) {
		return false
	}

	recvType := v.getExprType(selector.X)

	return recvType != nil && typeIsTypeParam(recvType) && v.shapeWitnessReceiverCall(selector.X) == ""
}

// nonNilMethodValue nil-checks the receiver of a rendered interface method value whose result is discarded. C# drops a
// delegate nothing uses, and with it the null check that creating the delegate makes; Go still panics for `_ = c.Close`.
func (v *Visitor) nonNilMethodValue(expr ast.Expr, rendered string) string {
	if !v.interfaceMethodValue(expr) && !v.typeParamMethodValue(expr) {
		return rendered
	}

	dot := strings.LastIndex(rendered, ".")

	if dot <= 0 || !isPlainIdentifier(rendered[dot+1:]) || strings.HasPrefix(rendered, "builtin.nonnilEmbed(") {
		return rendered
	}

	return nonNilInterface(rendered[:dot]) + rendered[dot:]
}

// deferGoInterfaceReceiver renders the interface a deferred or spawned call's method is promoted from, walked embed by
// embed, when it lies two or more embeds down (`outer{ *wrap }`, `wrap{ Closer }`): `defer(o.wrap.Value.Closer.Close, …)`.
// The struct's own promoted member would bind over the struct and read the interface when the call ran. Past an embed hidden in
// another package it renders what a method value binds (promotedInterfaceReceiver). "" for one embed down, which
// convSelectorExpr already walks.
func (v *Visitor) deferGoInterfaceReceiver(selectorExpr *ast.SelectorExpr) string {
	selection := v.info.Selections[selectorExpr]

	if !v.interfaceMethodValue(selectorExpr) {
		return ""
	}

	path, _ := promotedPath(selection)

	if path != nil && len(v.pathBeforeHiddenEmbed(path)) != len(path) {
		return v.promotedInterfaceReceiver(selectorExpr)
	}

	if path == nil || len(path) < 2 {
		return ""
	}

	base := v.convExpr(selectorExpr.X, nil)

	if base == "" {
		return ""
	}

	return v.pointerPromotedWalk(selectorExpr, base, path)
}
