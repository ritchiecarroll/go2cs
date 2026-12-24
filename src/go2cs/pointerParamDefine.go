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
	"go/types"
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

// pointerParamTarget renders the box such an element is stored in, and the statement after the store that points the ref
// local at it, `n = ref Ꮡn.DerefOrNull();`. There is no ref local inside a function literal, or where a literal gives the
// parameter a new pointer (closureRepointedPointerParams).
func (v *Visitor) pointerParamTarget(lhs ast.Expr, lambdaContext LambdaContext) (target, reAlias string) {
	context := DefaultIdentContext()
	context.isPointer = true
	target = v.convExpr(lhs, []ExprContext{context, lambdaContext})

	if name, isBox := strings.CutPrefix(target, AddressPrefix); isBox && !strings.Contains(target, ".") &&
		(v.lambdaCapture == nil || !v.lambdaCapture.conversionInLambda) && !v.boxNameReadsThroughBox(target) {
		reAlias = fmt.Sprintf(" %s = ref %s.%s;", v.pointerAliasName(lhs, name), target, NilDeferringDerefAccessor)
	}

	return target, reAlias
}

// pointerAliasName is the name of the ref local over a pointer parameter's box: the one the body reads. A parameter named
// like a package its function uses is renamed there (`source *source.Source`, `sourceΔ1`) and its box is not (`Ꮡsource`),
// so the name cut from the box, boxBase, is the package's in that case: CS0118 where the pointer is assigned again.
func (v *Visitor) pointerAliasName(lhs ast.Expr, boxBase string) string {
	if ident, ok := ast.Unparen(lhs).(*ast.Ident); ok {
		if param, ok := v.info.ObjectOf(ident).(*types.Var); ok {
			if renamed := v.varNames[param]; renamed != "" && param.Name() == boxBase {
				return getSanitizedIdentifier(renamed)
			}
		}
	}

	return getSanitizedIdentifier(boxBase)
}
