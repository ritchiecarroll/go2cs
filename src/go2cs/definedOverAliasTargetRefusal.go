// definedOverAliasTargetRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A defined type over an alias of a FUNC or STRUCT literal type is declared from the literal itself, the way
// `type D <literal>` declares it: a delegate with the parameter names, a struct with its fields
// (definedAliasTypeExpr.go). Those emitters read the literal's syntax. A same-package alias leads to that syntax; another
// package's alias (`type DF lib.FA`), one reached through a dot import or through an alias of such an alias, and an
// instantiated generic alias do not, and no emitter builds these two kinds from a go/types type. Declared from the
// alias's spelling instead, each was a wrapper struct that cannot be called or have its fields read (CS0149,
// CS1061). Rather than convert such a package to C# that does not compile, the conversion refuses it, naming each
// declaration (GO2CS2023). Slice, array, map and chan targets convert (emitDefinedOverAliasTarget), a pointer target
// declares the pointer struct from its go/types target (visitIdent's definedOverNamedPointer), and an interface target
// converts too (a `global using`, visitTypeSpec).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

type definedOverAliasTargetRefusal struct {
	pkgPath string
	sites   []definedOverAliasTargetSite
}

type definedOverAliasTargetSite struct {
	position token.Position
	text     string
}

func (refusal *definedOverAliasTargetRefusal) Error() string {
	return fmt.Sprintf("package %s declares a defined type over another package's alias of a func or struct type (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticDefinedOverAliasTargetRefused)
}

func (refusal *definedOverAliasTargetRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticDefinedOverAliasTargetRefused, site.text)
	}
}

// refuseDefinedOverAliasTargets returns the refusal for pkg's defined types whose right-hand side is an alias of a
// func or struct literal that no declaration in pkg spells, or nil when there are none.
func refuseDefinedOverAliasTargets(pkg *packages.Package) *definedOverAliasTargetRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	specs := aliasTypeSpecs(info, pkg.Syntax)
	specOf := func(alias *types.TypeName) *ast.TypeSpec { return specs[alias] }
	refusal := &definedOverAliasTargetRefusal{pkgPath: pkg.PkgPath}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)

			if !ok || spec.Assign.IsValid() {
				return true
			}

			rhs := definedOverAliasLiteral(spec.Type, info, specOf)
			alias, ok := info.TypeOf(rhs).(*types.Alias)

			if !ok {
				return true
			}

			var kind string

			switch types.Unalias(alias).(type) {
			case *types.Signature:
				kind = "func"
			case *types.Struct:
				kind = "struct"
			default:
				return true
			}

			refusal.sites = append(refusal.sites, definedOverAliasTargetSite{
				position: pkg.Fset.Position(spec.Pos()),
				text: fmt.Sprintf("type %s %s is a defined type over an alias of the %s type %s, which go2cs declares from that literal's own syntax: "+
					"declare it over the literal (`type %s %s`), or alias it in this package",
					spec.Name.Name, types.ExprString(spec.Type), kind, types.TypeString(types.Unalias(alias), types.RelativeTo(pkg.Types)),
					spec.Name.Name, types.TypeString(types.Unalias(alias), types.RelativeTo(pkg.Types))),
			})

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}
