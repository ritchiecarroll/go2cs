// addressOfParenOperand.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/packages"
)

// parseFileUnparenAddressOperands is the loader's ParseFile for every load whose syntax is converted. It parses
// exactly as the loader's default does, then removes the parentheses around the operand of every address-of
// operator, `&(x)` is `&x` and `&((*T)(p).f)` is `&(*T)(p).f`, and around the base of every selector and index
// whose bare form is the same expression: `(r).get()` is `r.get()`, `((r).x).f` is `r.x.f`.
//
// The converter's address-of rules match the operand's SHAPE (an identifier, a selector, an index, a field
// reached through a pointer conversion), and so does every analysis that decides a variable is
// address-taken and boxes it. A parenthesized operand matched none of them, fell to the last form, `Ꮡ(x)`,
// which boxes a COPY, and every write through the address was lost: libc's pthread mutex owner,
// `atomic.CompareAndSwapInt32(&((*pthreadMutex)(unsafe.Pointer(m)).owner), 0, tls.ID)`, was never stored, and
// sqlite's recursive init mutex deadlocked on re-entry. Removing the parentheses where the file is parsed,
// before go/types runs, means every rule and every analysis sees the one form, with no rule to remember.
//
// A pointer method takes its operand's address the same way, with no `&` written: `(r).get()` is `(&r).get()`.
// Its parenthesized operand matched none of the receiver rules either, and the method was called on the value
// (CS1929, G's address-chain hunt root K2, 300 cells); a parenthesized receiver inside a method also escaped the
// analysis that boxes a receiver a pointer method is called on. The selector's base loses its parentheses for
// every selection, not only a pointer method's, since the parser knows no types: the standard library writes
// no parenthesized selector or index base at all (four targets), so only a source that does reads differently.
func parseFileUnparenAddressOperands(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
	return parseConvertedFile(fset, filename, src, &declarationReader{load: &packages.Config{}})
}

// parseFor is that ParseFile for the load load describes: what the parse reads beside the file, it reads for the same build.
func parseFor(load *packages.Config) func(*token.FileSet, string, []byte) (*ast.File, error) {
	reader := &declarationReader{load: load}

	return func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
		return parseConvertedFile(fset, filename, src, reader)
	}
}

func parseConvertedFile(fset *token.FileSet, filename string, src []byte, reader *declarationReader) (*ast.File, error) {
	// The loader's default mode (golang.org/x/tools/go/packages, loader.parseFile).
	const mode = parser.AllErrors | parser.ParseComments

	file, err := parser.ParseFile(fset, filename, src, mode)

	if file != nil {
		unparenAddressOperands(file)
		nameBlankTypeParams(file)
		namePredeclaredShadows(file, filename, reader)
	}

	return file, err
}

// unparenAddressOperands replaces the operand of each `&` in node with the operand inside its parentheses, and
// the base of each selector and index with the base inside its parentheses, so a path loses them all the way to
// its variable: `&((pt).X)` is `&pt.X`, `&((arr)[1])` is `&arr[1]`, `(r).x.get()` is `r.x.get()`. A base loses
// them only where the parser writes the same base bare (an identifier, a selector, an index); `(*p).f` and
// `((*T)(p)).f` keep theirs, since the bare form would read as another expression.
func unparenAddressOperands(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		// Inspect visits a node before its children, so each base below is visited after its parentheses go.
		switch path := n.(type) {
		case *ast.UnaryExpr:
			if path.Op == token.AND {
				path.X = ast.Unparen(path.X)
			}
		case *ast.SelectorExpr:
			path.X = unparenPathBase(path.X)
		case *ast.IndexExpr:
			path.X = unparenPathBase(path.X)
		case *ast.IndexListExpr:
			path.X = unparenPathBase(path.X)
		}

		return true
	})
}

// unparenPathBase removes the parentheses around a selector's or an index's base where its bare form is the same
// expression: an identifier, a selector or an index.
func unparenPathBase(base ast.Expr) ast.Expr {
	switch ast.Unparen(base).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		return ast.Unparen(base)
	}

	return base
}
