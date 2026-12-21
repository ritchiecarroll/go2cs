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

	"golang.org/x/tools/go/packages"
)

// normalizeParenMethodCalls rewrites every call whose function is a PARENTHESIZED name, selector or index expression,
// `(o.Read)()`, `(s.fn)()`, `(fmt.Println)(x)`, `(f)(x)`, `(gen[int])(9)` or `(fs[0])()`, to the plain call `o.Read()`,
// `s.fn()`, `fmt.Println(x)`, `f(x)`, `gen[int](9)` or `fs[0]()` in the package's syntax, before any analysis or
// visit reads it.
//
// The two calls are the same in Go: the parentheses select nothing and bind nothing. Left in the tree, the
// parenthesized form reached the converter as a VALUE. For a method, convParenExpr rendered the selector on its own,
// `(() => oʗ1.Read())()`, which C# cannot call (CS0149) and which, past another package's unexported embed, names
// a field C# keeps internal (CS0122). For a func-typed field or a qualified function, the parentheses reached C#,
// which reads a parenthesized dotted name before `(` as a cast: `(s.fn)()` is CS1525, `(s.add)(2)` CS0118 and
// `(strings.ToUpper)("q")` CS0426. Unwrapping only where the call is emitted is not enough: the go and defer
// lowerings and the receiver-address analysis each recognize the plain form by the call's Fun, so a call emitted
// plain but analysed as a value disagreed with them (`go (p.Send)(c)` lost its bound lambda; `defer (r.Move)(1)`
// and `(sb.WriteString)("x")` lost the receiver's box). Rewriting the syntax once makes every pass see one form.
//
// A parenthesized instantiated generic, `(gen[int])(9)`, reached C# as `(gen<nint>)<nint>(9)` (CS0119), and
// `(two[string, int])("k", 1)` as CS1002 and CS1525.
//
// A conversion, `(T)(x)`, `(pkg.T)(x)` or `(List[int])(x)`, keeps its parentheses. The call emission renders a
// parenthesized type-name callee bare already, so the conversion's code is the same either way; what moves is the
// source text the converter echoes beside a folded constant: `unsafe.Sizeof((any)(nil))` (runtime's mfinal.go)
// would read `unsafe.Sizeof(any(nil))`. A parenthesized type expression such as `(*T)(x)` or `(func(int) int)(f)`
// is not a name, a selector or an index at all. go/types records the inner expression's type, selection and use
// on the inner node itself, so dropping the ParenExpr loses no fact a later pass reads.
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

			callee := ast.Unparen(call.Fun)

			switch callee.(type) {
			case *ast.SelectorExpr, *ast.Ident, *ast.IndexExpr, *ast.IndexListExpr:
			default:
				return true
			}

			if value, recorded := pkg.TypesInfo.Types[callee]; !recorded || value.IsType() {
				return true
			}

			call.Fun = callee

			return true
		})
	}
}
