// parenMethodCalls.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// normalizeParenMethodCalls rewrites every call whose function is a PARENTHESIZED method selector, `(o.Read)()`,
// to the plain call `o.Read()` in the package's syntax, before any analysis or visit reads it.
//
// The two calls are the same in Go: the parentheses select nothing and bind nothing. Left in the tree, the
// parenthesized form reached the converter as a method VALUE (convParenExpr renders the selector on its own),
// `(() => oʗ1.Read())()`, which C# cannot call (CS0149) and which, past another package's unexported embed, names
// a field C# keeps internal (CS0122). Unwrapping only where the call is emitted is not enough: the go and defer
// lowerings and the receiver-address analysis each recognize the plain form by the call's Fun, so a call emitted
// plain but analysed as a value disagreed with them (`go (p.Send)(c)` lost its bound lambda; `defer (r.Move)(1)`
// and `(sb.WriteString)("x")` lost the receiver's box). Rewriting the syntax once makes every pass see one form.
//
// Only a method selection (types.MethodVal) is rewritten. A parenthesized func-typed FIELD, `(s.fn)()`, a
// qualified function, `(fmt.Println)(x)`, and a conversion, `(T)(x)`, keep their parentheses. go/types records the
// inner selector's type and selection on the selector node itself, so dropping the ParenExpr loses no fact a later
// pass reads.
func normalizeParenMethodCalls(pkg *packages.Package) {
	if pkg.TypesInfo == nil {
		return
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)

			if !isCall {
				return true
			}

			if _, isParen := call.Fun.(*ast.ParenExpr); !isParen {
				return true
			}

			selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)

			if !isSelector {
				return true
			}

			if selection := pkg.TypesInfo.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
				call.Fun = selector
			}

			return true
		})
	}
}
