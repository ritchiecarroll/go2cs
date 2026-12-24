// pointerParamDefine.go - Gbtc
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
	"strings"
)

// definesPointerParamAgain reports whether an element of a `:=` with several values gives a pointer parameter, or the
// receiver, a new pointer:
//
//	func walk(n *node) { n, depth := n.next, 0; … }
//
// The parameter is read through a ref local, `n`, over the pointer's box, `Ꮡn`. The new pointer goes to the box; stored
// in the ref local it did not compile, or for a pointer to an interface it overwrote the caller's variable.
func (v *Visitor) definesPointerParamAgain(ident *ast.Ident, lhs ast.Expr) bool {
	_, isRealPointer := v.paramPointerType(v.getIdentType(ident))
	return v.exprIsCurrentDirectBoxReceiver(lhs) || isRealPointer && v.identIsParameter(ident)
}

// pointerParamAlias returns the name of the ref local over the box of the pointer parameter called name. The box keeps the
// Go name; the ref local has another where the analysis renamed the parameter, as it does for one that is called like a
// package the file imports (`source *source.Source`: box `Ꮡsource`, ref local `sourceΔ1`).
func (v *Visitor) pointerParamAlias(name string) string {
	if v.currentFuncSignature == nil {
		return name
	}

	if recv := v.currentFuncSignature.Recv(); recv != nil && recv.Name() == name && v.varNames[recv] != "" {
		return v.varNames[recv]
	}

	params := v.currentFuncSignature.Params()

	for i := range params.Len() {
		if param := params.At(i); param.Name() == name && v.varNames[param] != "" {
			return v.varNames[param]
		}
	}

	return name
}

// pointerParamTarget renders the box such an element is stored in, and the statement after the store that points the ref
// local at it, `n = ref Ꮡn.DerefOrNull();`. There is no ref local inside a function literal, or where a literal gives the
// parameter a new pointer (closureRepointedPointerParams).
func (v *Visitor) pointerParamTarget(lhs ast.Expr, lambdaContext LambdaContext) (target, reAlias string) {
	context := DefaultIdentContext()
	context.isPointer = true
	target = v.convExpr(lhs, []ExprContext{context, lambdaContext})

	if name, isBox := strings.CutPrefix(target, AddressPrefix); isBox && !strings.Contains(target, ".") &&
		(v.lambdaCapture == nil || !v.lambdaCapture.conversionInLambda) && !v.boxNameReadsThroughBox(target) {
		reAlias = fmt.Sprintf(" %s = ref %s.%s;", getSanitizedIdentifier(v.pointerParamAlias(name)), target, NilDeferringDerefAccessor)
	}

	return target, reAlias
}
