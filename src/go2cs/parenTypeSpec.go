// parenTypeSpec.go - Gbtc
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

// normalizeParenTypeSpecsInLoad removes the parentheses around every type declaration's right-hand side in the
// load, `type PX (lib.ID[int])` becoming `type PX lib.ID[int]`, before anything reads a declaration. Go reads them
// as grouping alone, and go/types records the same type for the parenthesized expression and for the one inside it,
// so the declaration converts as its unparenthesized twin does: `partial struct PX /*num:nint*/;`. Every emitter of
// a declaration dispatches on the right-hand side's syntax, and none took a ParenExpr: the declaration was the base's
// type text alone, `(lib.ID<nint>)`, an orphan expression at class scope (CS8124), and no wrapper was declared.
//
// A type argument loses its parentheses the same way, `box[(int)]` becoming `box[int]`. It is rendered from its syntax, and
// C# reads `box<(nint)>` as a tuple type (CS8124), `box<(Action)>` and a parenthesized channel type as an expression.
//
// A tree a test variant shares with its production package is rewritten once; the rewrite is idempotent.
func normalizeParenTypeSpecsInLoad(loaded []*packages.Package) {
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.TypeSpec:
					if _, parenthesized := node.Type.(*ast.ParenExpr); parenthesized {
						node.Type = ast.Unparen(node.Type)
					}
				case *ast.IndexExpr:
					if _, parenthesized := node.Index.(*ast.ParenExpr); parenthesized && pkg.TypesInfo != nil && pkg.TypesInfo.Types[node.Index].IsType() {
						node.Index = ast.Unparen(node.Index)
					}
				case *ast.IndexListExpr:
					// Only an instantiation has a list of indexes, and each is a type.
					for i, index := range node.Indices {
						node.Indices[i] = ast.Unparen(index)
					}
				}

				return true
			})
		}
	})
}
