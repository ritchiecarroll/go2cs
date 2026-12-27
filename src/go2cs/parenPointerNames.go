// parenPointerNames.go - Gbtc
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

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

// normalizeParenPointerNamesInLoad removes the parentheses around every variable that holds a pointer in the load,
// before anything reads a function body: `x := (p)` becomes `x := p`, and `qt.New((t))` becomes `qt.New(t)`.
//
// A pointer parameter p has two C# names, the box and a reference to what it points at, and each place that wants the
// box asks whether its operand is an identifier. None took a ParenExpr, so `(p)` was the pointed-at value: a call, a
// return or a comparison did not compile, and `x := (p)` did, with x a copy that no later write through p or x reached.
// go/types records the use on the identifier, so dropping the ParenExpr loses no fact a later pass reads.
//
// `(*p)` keeps its parentheses. A tree a test variant shares with its production package is rewritten once; the rewrite
// is idempotent.
func normalizeParenPointerNamesInLoad(loaded []*packages.Package) {
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil {
			return
		}

		for _, file := range pkg.Syntax {
			astutil.Apply(file, func(cursor *astutil.Cursor) bool {
				paren, ok := cursor.Node().(*ast.ParenExpr)

				if !ok {
					return true
				}

				if name, ok := ast.Unparen(paren).(*ast.Ident); ok && isPointerVariable(pkg.TypesInfo.Uses[name]) {
					cursor.Replace(name)
				}

				return true
			}, nil)
		}
	})
}

// isPointerVariable reports whether obj is a variable whose type is a pointer, or a type parameter, which may be one.
func isPointerVariable(obj types.Object) bool {
	variable, ok := obj.(*types.Var)

	if !ok {
		return false
	}

	if _, ok := types.Unalias(variable.Type()).(*types.TypeParam); ok {
		return true
	}

	_, ok = variable.Type().Underlying().(*types.Pointer)

	return ok
}
