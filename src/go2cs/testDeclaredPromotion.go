// testDeclaredPromotion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A method that a test file adds to an embedded struct is called through the embedded field.
//
// `func (c *baseClient) Pool() *pool` in export_test.go is a method of every struct that embeds *baseClient, so a test
// writes `c.Pool()` on a *Client. The member that would pass the call on is generated with Client, in the package's own
// assembly, which has no test files: the method is not there, and neither is the member (CS1929). The converter spells the
// path the promotion takes instead, `c.baseClient.Pool()`, which is the same call in Go.

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// spellTestDeclaredPromotions writes the embedded fields of each promoted selection of a method a test file declares, in
// every package of the load.
func spellTestDeclaredPromotions(loaded []*packages.Package) {
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil || pkg.Fset == nil {
			return
		}

		for _, file := range pkg.Syntax {
			if !isTestFilePosition(pkg.Fset, file.Pos()) {
				continue
			}

			ast.Inspect(file, func(node ast.Node) bool {
				if selector, ok := node.(*ast.SelectorExpr); ok {
					spellTestDeclaredPromotion(selector, pkg.Fset, pkg.TypesInfo)
				}

				return true
			})
		}
	})
}

// spellTestDeclaredPromotion writes `x.m` as `x.f.m`, with every embedded field f on the way to m, where m is a method that
// a test file declares and another file's struct promotes. A selector whose path holds a field that C# keeps from the test
// (another package's unexported embed) stays as it is.
func spellTestDeclaredPromotion(selector *ast.SelectorExpr, fset *token.FileSet, info *types.Info) {
	selection, ok := info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal || len(selection.Index()) < 2 ||
		!isTestFilePosition(fset, selection.Obj().Pos()) {
		return
	}

	method, path := selection.Obj(), selection.Index()

	// A type of a test file has its methods, and the structs that embed it their members, in the test assembly.
	receiver := promotionNamed(method.Type().(*types.Signature).Recv().Type())

	if receiver == nil || isTestFilePosition(fset, receiver.Obj().Pos()) {
		return
	}

	base, owner := selector.X, info.TypeOf(selector.X)
	scratch := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	uses := map[*ast.Ident]types.Object{}

	for _, index := range path[:len(path)-1] {
		structType, ok := promotionDeref(owner).Underlying().(*types.Struct)

		if !ok || index >= structType.NumFields() {
			return
		}

		field := structType.Field(index)

		if !field.Exported() && field.Pkg().Path() != method.Pkg().Path() {
			return
		}

		hop := &ast.SelectorExpr{X: base, Sel: &ast.Ident{NamePos: selector.X.End(), Name: field.Name()}}

		if !checkSelection(hop, owner, field.Pkg(), fset, scratch) {
			return
		}

		uses[hop.Sel] = field
		base, owner = hop, field.Type()
	}

	// The type and the use of the selector itself are those of the promoted form.
	if !checkSelection(selector, owner, method.Pkg(), fset, scratch) || scratch.Selections[selector].Obj() != method {
		return
	}

	selector.X = base

	for checked, selection := range scratch.Selections {
		info.Selections[checked] = selection
	}

	for expr, typeAndValue := range scratch.Types {
		info.Types[expr] = typeAndValue
	}

	for ident, object := range uses {
		info.Uses[ident] = object
	}
}

// checkSelection records in scratch what Go's type checker says of selector's name selected off a variable of type owner,
// as pkg sees it: the package under test for an unexported embed, whose name its external tests cannot write.
func checkSelection(selector *ast.SelectorExpr, owner types.Type, pkg *types.Package, fset *token.FileSet, scratch *types.Info) bool {
	const operand = "x"

	viewer := types.NewPackage(pkg.Path(), pkg.Name())
	viewer.Scope().Insert(types.NewVar(token.NoPos, viewer, operand, owner))

	probe := &ast.SelectorExpr{X: ast.NewIdent(operand), Sel: ast.NewIdent(selector.Sel.Name)}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}

	if types.CheckExpr(fset, viewer, token.NoPos, probe, info) != nil || info.Selections[probe] == nil {
		return false
	}

	scratch.Selections[selector], scratch.Types[selector] = info.Selections[probe], info.Types[probe]

	return true
}

// isTestFilePosition reports whether pos lies in a _test.go file.
func isTestFilePosition(fset *token.FileSet, pos token.Pos) bool {
	return strings.HasSuffix(fset.Position(pos).Filename, "_test.go")
}
