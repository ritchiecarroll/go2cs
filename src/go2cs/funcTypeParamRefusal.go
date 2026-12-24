// funcTypeParamRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a type parameter whose constraint names a func type in a form go2cs has no C# for: a func term beside
// a method (`[F interface{ ~func(); M() }]`), a union with a term that is no func type (`[F int | func()]`), and a func type over
// a struct or interface written in place. Every other one converts (funcTypeParams.go). See
// docs/KnownIssues.md#func-type-parameter-refused.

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
// func type in a form go2cs does not convert, and writes the conversions the others need into the syntax
// (makeFuncTypeParamConversionsExplicit). It returns nil when there is nothing to refuse.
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

				if funcTerm == nil || typeParamIsFuncOnly(typeParam) {
					continue
				}

				refusal.sites = append(refusal.sites, funcTypeParamSite{
					position: pkg.Fset.Position(ident.Pos()),
					text: fmt.Sprintf("%s %s declares the type parameter %s with the func type %s in its constraint (%s), which go2cs does not convert: "+
						"it converts one whose terms are all func types, without a method and without a struct or interface written in place; use the func type in place of %s (`%s`), "+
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

	for _, missed := range makeFuncTypeParamConversionsExplicit(pkg) {
		refusal.sites = append(refusal.sites, funcTypeParamSite{
			position: pkg.Fset.Position(missed.Pos()),
			text: fmt.Sprintf("the values of %s are assigned to variables of their own, and one of them converts between a type parameter constrained to "+
				"a func type and that func type, which go2cs does not convert: declare the variables with := first, then assign "+
				"(docs/KnownIssues.md#func-type-parameter-refused)", types.ExprString(missed)),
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
