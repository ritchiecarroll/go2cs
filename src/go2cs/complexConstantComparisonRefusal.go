// complexConstantComparisonRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of an untyped constant compared with a type parameter whose set admits a COMPLEX type
// (`v == 1` with `T ~complex64 | ~complex128`). Go types the constant as T. go2cs materializes such a constant
// through golib's ConvertToType<T> for integer and float sets, and golib has no complex counterpart (a defined complex
// type has no generated numeric wrapper to reach either), so the constant stays a plain number and the comparison
// binds AreEqual(object, object): false where Go answers true, with no error anywhere. Arithmetic with such a constant
// (`v*2 + 1`) is not refused here: it fails the C# build, so it is already loud.
//
// The silent shapes refused: `==` and `!=` with a constant operand typed as such a parameter, a tagged switch over
// such a parameter with a constant case label, and a variable declared as such a parameter with a constant value
// (`var o T = 1`, which would hold the plain number in an `any` and compare false where Go has a T). Known issues names the workaround; the cure is a golib complex
// conversion plus a wrapper member for a defined complex type (BOARD, OPEN 2026-12-01).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// complexConstantComparisonSite is one refused comparison.
type complexConstantComparisonSite struct {
	position token.Position
	text     string
}

// complexConstantComparisonRefusal is the error refuseComplexConstantComparisons returns: one canonical diagnostic per
// refused site.
type complexConstantComparisonRefusal struct {
	pkgPath string
	sites   []complexConstantComparisonSite
}

func (refusal *complexConstantComparisonRefusal) Error() string {
	return fmt.Sprintf("package %s compares or declares an untyped constant with a type parameter whose set admits a complex type (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticComplexConstantComparisonRefused)
}

// report prints each refused site as a canonical diagnostic.
func (refusal *complexConstantComparisonRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticComplexConstantComparisonRefused, site.text)
	}
}

// typeParamAdmitsComplex reports whether any term of the type parameter's set, read through named terms as
// constraintTermTypes reads it, has a complex underlying.
func typeParamAdmitsComplex(tp *types.TypeParam) bool {
	for _, term := range typeParamTermTypes(tp) {
		if basic, ok := term.Underlying().(*types.Basic); ok && basic.Info()&types.IsComplex != 0 {
			return true
		}
	}

	return false
}

// refuseComplexConstantComparisons finds every refused comparison in pkg. It returns nil when there is none.
func refuseComplexConstantComparisons(pkg *packages.Package) *complexConstantComparisonRefusal {
	if pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	var sites []complexConstantComparisonSite

	// complexParam reports the type parameter expr is typed as, when its set admits a complex type.
	complexParam := func(expr ast.Expr) (*types.TypeParam, bool) {
		tv, ok := info.Types[expr]

		if !ok || tv.Type == nil {
			return nil, false
		}

		tp, ok := types.Unalias(tv.Type).(*types.TypeParam)
		return tp, ok && typeParamAdmitsComplex(tp)
	}

	isConstant := func(expr ast.Expr) bool {
		tv, ok := info.Types[expr]
		return ok && tv.Value != nil
	}

	refuse := func(pos token.Pos, constant ast.Expr, tp *types.TypeParam) {
		sites = append(sites, complexConstantComparisonSite{
			position: pkg.Fset.Position(pos),
			text: fmt.Sprintf("the constant %s is compared with type parameter %s, whose set admits a complex type. go2cs cannot convert a constant to such a parameter, so the comparison would answer false where Go answers true. go2cs refuses this comparison; pass the constant in as a %s from a call site whose type is concrete",
				types.ExprString(constant), tp.Obj().Name(), tp.Obj().Name()),
		})
	}

	// refuseDeclaration is the declared variable's form, `var o T = 1`: it would be declared as `any` holding the plain
	// number, so what reads it compares or prints that number where Go has a T.
	refuseDeclaration := func(pos token.Pos, constant ast.Expr, tp *types.TypeParam) {
		sites = append(sites, complexConstantComparisonSite{
			position: pkg.Fset.Position(pos),
			text: fmt.Sprintf("a variable of type parameter %s, whose set admits a complex type, is declared with the constant %s. go2cs cannot convert a constant to such a parameter, so the variable would hold a plain number and compare false where Go has a %s. go2cs refuses this declaration; pass the value in as a %s from a call site whose type is concrete",
				tp.Obj().Name(), types.ExprString(constant), tp.Obj().Name(), tp.Obj().Name()),
		})
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.BinaryExpr:
				if n.Op != token.EQL && n.Op != token.NEQ {
					return true
				}

				// Go types the constant side as the parameter, so the constant's own recorded type names it.
				for _, side := range []ast.Expr{n.X, n.Y} {
					if tp, ok := complexParam(side); ok && isConstant(side) {
						refuse(n.OpPos, side, tp)
						break
					}
				}
			case *ast.ValueSpec:
				// A declared type with a constant value (`var o T = 1`): Go types the constant as the declared parameter.
				if n.Type == nil {
					return true
				}

				for _, value := range n.Values {
					if tp, ok := complexParam(value); ok && isConstant(value) {
						refuseDeclaration(value.Pos(), value, tp)
					}
				}
			case *ast.SwitchStmt:
				if n.Tag == nil {
					return true
				}

				if _, ok := complexParam(n.Tag); !ok {
					return true
				}

				for _, stmt := range n.Body.List {
					clause, ok := stmt.(*ast.CaseClause)

					if !ok {
						continue
					}

					for _, label := range clause.List {
						if tp, ok := complexParam(label); ok && isConstant(label) {
							refuse(label.Pos(), label, tp)
						}
					}
				}
			}

			return true
		})
	}

	if len(sites) == 0 {
		return nil
	}

	return &complexConstantComparisonRefusal{pkgPath: pkg.PkgPath, sites: sites}
}
