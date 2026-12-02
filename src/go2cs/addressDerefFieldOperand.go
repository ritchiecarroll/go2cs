// addressDerefFieldOperand.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// derefFieldAddressSite is one selector of an address operand's path rewritten from `(*x).f` to `x.f`.
type derefFieldAddressSite struct {
	selector *ast.SelectorExpr
}

// normalizeDerefFieldAddressOperandsInLoad rewrites, in every package one go/packages load returned (the imported
// ones too), each field selected off an explicit dereference on an address operand's path to Go's implicit
// spelling of the same field: `&(*r).c` is `&r.c`, `&(*q).in.x` is `&q.in.x`, `&(*(r)).a[1]` is `&r.a[1]`.
//
// The converter's address-of rules and the analyses that box what is address-taken (a pointer receiver's direct-ж
// form, bodyTakesReceiverFieldAddress) match the operand's SHAPE, rooted at a variable. The explicit dereference
// matched none of them past its first field: `&(*q).in.x` fell to `Ꮡ(value)`, a box over a COPY of `q.in`, and the
// write through the address was lost; `&(*q).a[0]` rendered `Ꮡ(q).a.at<C>(0)` (CS1061); on a pointer receiver even
// `&(*r).c` was `r.Ꮡc` over the `this ref` value (CS8917), since the method was never given its box. Rewriting the
// syntax, as the parentheses around an address operand are removed where the file is parsed
// (addressOfParenOperand.go), means every rule and every analysis sees the one form.
//
// It needs the types, so it runs after the load, beside the range-over-func lowering: `(*x).f` is `x.f` only where
// x is a pointer to a struct. A double pointer (`&(*pprev).alllink` over a `**m`) and a type parameter keep their
// dereference, and so does a base that is not a variable named by identifiers (`(*f()).g`, `(*a[i]).g`), which
// keeps its own arm. The rewritten selector is checked again in each package's information, so its Selection reads
// as Go records `x.f` (Indirect), and a rewrite that would not check as the same field is not made. It returns
// loaded, for the range-over-func lowering that follows it.
func normalizeDerefFieldAddressOperandsInLoad(loaded []*packages.Package) []*packages.Package {
	sites := map[*ast.File][]derefFieldAddressSite{}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if len(pkg.Syntax) == 0 || pkg.TypesInfo == nil || pkg.Types == nil || pkg.Fset == nil {
			return
		}

		for _, file := range pkg.Syntax {
			fileSites, rewritten := sites[file]

			if !rewritten {
				sites[file] = rewriteDerefFieldAddressOperands(file, pkg.Fset, pkg.Types, pkg.TypesInfo)
				continue
			}

			// Another package of the load (a test variant) holds the same tree: its information is brought to the
			// rewritten selectors too.
			for _, site := range fileSites {
				if err := types.CheckExpr(pkg.Fset, pkg.Types, site.selector.X.Pos(), site.selector, pkg.TypesInfo); err != nil {
					showWarning("Address operand `%s` at %s did not check in package %s after its dereference was made implicit: %v",
						types.ExprString(site.selector), pkg.Fset.Position(site.selector.Pos()), pkg.PkgPath, err)
				}
			}
		}
	})

	return loaded
}

// rewriteDerefFieldAddressOperands rewrites the explicit dereferences on every address operand's path in file, and
// records each rewritten selector in info.
func rewriteDerefFieldAddressOperands(file *ast.File, fset *token.FileSet, pkg *types.Package, info *types.Info) []derefFieldAddressSite {
	var sites []derefFieldAddressSite

	ast.Inspect(file, func(node ast.Node) bool {
		unary, ok := node.(*ast.UnaryExpr)

		if !ok || unary.Op != token.AND {
			return true
		}

		for operand := ast.Unparen(unary.X); operand != nil; {
			switch path := operand.(type) {
			case *ast.SelectorExpr:
				if base, ok := derefFieldAddressBase(path, fset, pkg, info); ok {
					explicit := path.X
					path.X = base

					if err := types.CheckExpr(fset, pkg, base.Pos(), path, info); err != nil {
						path.X = explicit
					} else {
						sites = append(sites, derefFieldAddressSite{selector: path})
					}
				}

				operand = ast.Unparen(path.X)
			case *ast.IndexExpr:
				operand = ast.Unparen(path.X)
			case *ast.IndexListExpr:
				operand = ast.Unparen(path.X)
			default:
				operand = nil
			}
		}

		return true
	})

	return sites
}

// derefFieldAddressBase returns x for a field selected off `(*x)` where x is a variable named by identifiers (`q`,
// `o.p`, `pkg.V`) whose type is a pointer to a struct, and the implicit `x.f` checks as the same field.
func derefFieldAddressBase(selector *ast.SelectorExpr, fset *token.FileSet, pkg *types.Package, info *types.Info) (ast.Expr, bool) {
	star, ok := ast.Unparen(selector.X).(*ast.StarExpr)

	if !ok {
		return nil, false
	}

	base := ast.Unparen(star.X)

	if !isIdentifierPath(base) {
		return nil, false
	}

	if selection, ok := info.Selections[selector]; !ok || selection.Kind() != types.FieldVal {
		return nil, false
	}

	baseType := info.TypeOf(base)

	if baseType == nil {
		return nil, false
	}

	pointer, ok := types.Unalias(baseType).Underlying().(*types.Pointer)

	if !ok {
		return nil, false
	}

	if _, ok := pointer.Elem().Underlying().(*types.Struct); !ok {
		return nil, false
	}

	// The implicit form is checked apart first, in information of its own, so the load's is written only by a rewrite
	// that names the same field.
	implicit := &ast.SelectorExpr{X: base, Sel: selector.Sel}
	scratch := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}

	if err := types.CheckExpr(fset, pkg, base.Pos(), implicit, scratch); err != nil {
		return nil, false
	}

	if checked, ok := scratch.Selections[implicit]; !ok || checked.Obj() != info.Selections[selector].Obj() {
		return nil, false
	}

	return base, true
}

// isIdentifierPath reports whether expr is an identifier or a selector chain of identifiers (`q`, `o.p`, `pkg.V`).
func isIdentifierPath(expr ast.Expr) bool {
	for {
		switch x := expr.(type) {
		case *ast.Ident:
			return true
		case *ast.SelectorExpr:
			expr = x.X
		default:
			return false
		}
	}
}
