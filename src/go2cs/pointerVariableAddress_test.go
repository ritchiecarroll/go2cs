// pointerVariableAddress_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// TestPointerVariableAddressFold rewrites one statement per case and compares the syntax with Go's shorter spelling. It then
// brings the rewrite to a second package's information, as a test variant's is, and asks both for the type of every expression.
func TestPointerVariableAddressFold(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"read", `_ = *(**int)(unsafe.Pointer(&p))`, `(*int)(p)`},
		{"read twice", `_ = **(**int)(unsafe.Pointer(&p))`, `*(*int)(p)`},
		{"in parentheses", `_ = (*((**int)(unsafe.Pointer(&(p)))))`, `((*int)(p))`},
		{"a field", `_ = *(**int)(unsafe.Pointer(&h.p))`, `(*int)(h.p)`},
		{"a uintptr", `_ = *(**int)(unsafe.Pointer(&u))`, `(*int)(unsafe.Pointer(u))`},
		{"a word stored", `**(**unsafe.Pointer)(unsafe.Pointer(&p)) = nil`, `nil`},
		{"stored", `*(**int)(unsafe.Pointer(&p)) = q`, `unsafe.Pointer(q)`},
		{"nil stored", `*(**int)(unsafe.Pointer(&p)) = nil`, `nil`},
		{"stored in a uintptr", `*(**int)(unsafe.Pointer(&u)) = q`, `q`},
		{"its address", `_ = &*(**int)(unsafe.Pointer(&p))`, `&*(**int)(unsafe.Pointer(&p))`},
		{"a pointer of another type", `_ = *(**uint)(unsafe.Pointer(&q))`, `*(**uint)(unsafe.Pointer(&q))`},
		{"a value of another kind", `_ = *(*uintptr)(unsafe.Pointer(&p))`, `*(*uintptr)(unsafe.Pointer(&p))`},
		{"a defined pointer type", `_ = *(**int)(unsafe.Pointer(&d))`, `*(**int)(unsafe.Pointer(&d))`},
	}
	targets := map[string]string{"a word stored": `*(*unsafe.Pointer)(p)`, "stored": `p`, "nil stored": `p`, "stored in a uintptr": `*(**int)(unsafe.Pointer(&u))`}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "main.go", "package main\n\nimport \"unsafe\"\n\ntype word unsafe.Pointer\n\nvar p unsafe.Pointer\nvar q *int\nvar u uintptr\nvar d word\nvar h struct{ p unsafe.Pointer }\n\nfunc main() {\n\t"+c.body+"\n}\n", 0)

			if err != nil {
				t.Fatal(err)
			}

			infos := []*types.Info{}

			for range 2 {
				info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}

				if _, err := (&types.Config{Importer: importer.Default()}).Check("main", fset, []*ast.File{file}, info); err != nil {
					t.Fatal(err)
				}

				infos = append(infos, info)
			}

			for _, record := range foldPointerVariableAddresses(file, infos[0]) {
				record(infos[1])
			}

			body := file.Decls[len(file.Decls)-1].(*ast.FuncDecl).Body
			statement := body.List[0].(*ast.AssignStmt)

			if got := types.ExprString(statement.Rhs[0]); got != c.want {
				t.Errorf("value %s, want %s", got, c.want)
			}

			if want, stored := targets[c.name]; stored {
				if got := types.ExprString(statement.Lhs[0]); got != want {
					t.Errorf("target %s, want %s", got, want)
				}
			}

			ast.Inspect(statement, func(node ast.Node) bool {
				expr, isExpr := node.(ast.Expr)

				if name, isName := node.(*ast.Ident); !isExpr || isName && (name.Name == "_" || name.Name == "unsafe") {
					return true
				}

				for i, info := range infos {
					if info.TypeOf(expr) == nil {
						t.Errorf("package %d has no type for %s", i, types.ExprString(expr))
					}
				}

				// Pointer in unsafe.Pointer is recorded as a use, not as an expression.
				_, isSelector := node.(*ast.SelectorExpr)

				return !isSelector
			})
		})
	}
}
