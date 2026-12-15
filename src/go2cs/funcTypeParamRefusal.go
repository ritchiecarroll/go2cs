// funcTypeParamRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a type parameter whose constraint names a func type: `func poll[F ~func() (bool, error)](f F)`,
// `[F interface{ func(int) }]`, `[F interface{ ~func(); M() }]`, a union with a func term. go2cs writes a type
// parameter as a C# type parameter, and no C# constraint makes one callable or names a delegate type set, so the
// declaration's `where` clause and its calls of F do not compile. The cure is to erase such a type parameter to the
// func type its constraint names (docs/KnownIssues.md#func-type-parameter-refused); until then the package is refused
// rather than written to fail at the C# build.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// funcTypeParamSite is one refused type parameter.
type funcTypeParamSite struct {
	position token.Position
	text     string
}

// funcTypeParamRefusal is the error refuseFuncTypeParams returns: one canonical diagnostic per type parameter.
type funcTypeParamRefusal struct {
	pkgPath string
	sites   []funcTypeParamSite
}

func (refusal *funcTypeParamRefusal) Error() string {
	return fmt.Sprintf("package %s declares a type parameter constrained to a func type, which go2cs does not convert (%d type parameter(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticFuncTypeParamRefused)
}

// report prints each refused type parameter as a canonical diagnostic.
func (refusal *funcTypeParamRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticFuncTypeParamRefused, site.text)
	}
}

// refuseFuncTypeParams finds every type parameter of the package's generic functions and types whose constraint names a
// func type. It returns nil when there is none.
func refuseFuncTypeParams(pkg *packages.Package) *funcTypeParamRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	qualifier := types.RelativeTo(pkg.Types)
	refusal := &funcTypeParamRefusal{pkgPath: pkg.PkgPath}

	refuse := func(kind, name string, list *ast.FieldList) {
		if list == nil {
			return
		}

		for _, field := range list.List {
			for _, ident := range field.Names {
				typeName, ok := info.Defs[ident].(*types.TypeName)

				if !ok {
					continue
				}

				typeParam, ok := typeName.Type().(*types.TypeParam)

				if !ok {
					continue
				}

				funcTerm := typeParamFuncTerm(typeParam)

				if funcTerm == nil {
					continue
				}

				refusal.sites = append(refusal.sites, funcTypeParamSite{
					position: pkg.Fset.Position(ident.Pos()),
					text: fmt.Sprintf("%s %s declares the type parameter %s with the func type %s in its constraint (%s), which go2cs does not convert: "+
						"no C# constraint makes a type parameter callable; use the func type in place of %s (`%s`), "+
						"or a named func type (docs/KnownIssues.md#func-type-parameter-refused)",
						kind, name, ident.Name, types.TypeString(funcTerm, qualifier), types.TypeString(typeParam.Constraint(), qualifier),
						ident.Name, types.TypeString(funcTerm.Underlying(), qualifier)),
				})
			}
		}
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			switch decl := node.(type) {
			case *ast.FuncDecl:
				// A method declares no type parameters of its own; its receiver's are its type's, refused there.
				refuse("func", decl.Name.Name, decl.Type.TypeParams)
			case *ast.TypeSpec:
				refuse("type", decl.Name.Name, decl.TypeParams)
			}

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}

// typeParamFuncTerm returns the first term of a type parameter's constraint whose underlying type is a func type, or
// nil when no term is one. A constraint with no type terms (`any`, a method set, `comparable`) names no func type even
// though its type set holds func types, and a type parameter so constrained converts.
func typeParamFuncTerm(typeParam *types.TypeParam) types.Type {
	for _, term := range typeParamTermTypes(typeParam) {
		if _, ok := term.Underlying().(*types.Signature); ok {
			return term
		}
	}

	return nil
}
