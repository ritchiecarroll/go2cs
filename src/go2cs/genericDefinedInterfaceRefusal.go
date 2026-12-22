// genericDefinedInterfaceRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a defined type over a named interface whose C# form would need type parameters. A defined
// type over a named interface (`type Reader io.Reader`, `type Limiter TypedLimiter[any]`) is a `global using` alias
// of that interface (interfaceAliasRHS), and a `using` alias declares no type parameters. Two declarations would need
// them: a GENERIC defined type (`type Gen[V any] Lookup[string, V]`, `type G[V any] fmt.Stringer`), and a type declared
// inside a generic function over an interface instantiated with that function's type parameters
// (`type L Lookup[string, T]`). Neither had a C# form: the first emitted as a wrapper struct, whose conversions to and
// from the interface are CS0552, or as a comment its uses could not name; the second as a wrapper naming a type
// parameter it does not declare. Rather than write a package that fails at the C# build, the conversion refuses it,
// naming each declaration (GO2CS2024). Go's generic alias, `type Gen[V any] = Lookup[string, V]`, converts: each use
// renders its target (genericAliasTarget).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// genericDefinedInterfaceSite is one refused declaration.
type genericDefinedInterfaceSite struct {
	position token.Position
	text     string
}

// genericDefinedInterfaceRefusal is the error refuseGenericDefinedInterfaces returns: one diagnostic per declaration.
type genericDefinedInterfaceRefusal struct {
	pkgPath string
	sites   []genericDefinedInterfaceSite
}

func (refusal *genericDefinedInterfaceRefusal) Error() string {
	return fmt.Sprintf("package %s declares a defined type over a named interface whose C# alias would need type parameters (%d declaration(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticGenericDefinedInterfaceRefused)
}

// report prints each refused declaration as a canonical diagnostic.
func (refusal *genericDefinedInterfaceRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticGenericDefinedInterfaceRefused, site.text)
	}
}

// refuseGenericDefinedInterfaces finds every type declaration of the package, at package level or in a function body,
// that defines a type over a NAMED interface (not an interface literal) and is either generic itself or names an
// interface instantiated with a type parameter. It returns nil when there is none.
func refuseGenericDefinedInterfaces(pkg *packages.Package) *genericDefinedInterfaceRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	refusal := &genericDefinedInterfaceRefusal{pkgPath: pkg.PkgPath}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			typeSpec, ok := node.(*ast.TypeSpec)

			if !ok || typeSpec.Assign.IsValid() {
				return true
			}

			// An interface LITERAL declares a C# interface of its own, generic or not.
			if _, isLiteral := ast.Unparen(typeSpec.Type).(*ast.InterfaceType); isLiteral {
				return true
			}

			typeName, ok := info.Defs[typeSpec.Name].(*types.TypeName)

			if !ok {
				return true
			}

			named, ok := typeName.Type().(*types.Named)

			if !ok {
				return true
			}

			iface, isInterface := named.Underlying().(*types.Interface)

			if !isInterface {
				return true
			}

			// Over the empty interface every use renders `any`, which needs no alias (genericAliasTarget).
			if named.TypeParams().Len() > 0 && iface.Empty() {
				return true
			}

			rhs := types.TypeString(info.TypeOf(typeSpec.Type), types.RelativeTo(pkg.Types))
			var text string

			if named.TypeParams().Len() > 0 {
				text = fmt.Sprintf("type %s is a generic defined type over the interface %s, which go2cs declares as a `using` alias, and an alias takes no type parameters; "+
					"declare it as a generic alias (`type %s[%s] = %s`), or use the interface directly (docs/KnownIssues.md#generic-defined-interface-refused)",
					typeSpec.Name.Name, rhs, typeSpec.Name.Name, typeParamListText(typeSpec.TypeParams), types.ExprString(typeSpec.Type))
			} else if mentionsTypeParam(iface, map[types.Type]bool{}) || instantiationArgsMentionTypeParam(typeSpec.Type, named) {
				text = fmt.Sprintf("type %s is defined over the interface %s, instantiated with a type parameter of the generic function that declares it, which go2cs declares as a `using` alias, and an alias takes no type parameters; "+
					"use the interface directly (docs/KnownIssues.md#generic-defined-interface-refused)",
					typeSpec.Name.Name, rhs)
			} else {
				return true
			}

			refusal.sites = append(refusal.sites, genericDefinedInterfaceSite{position: pkg.Fset.Position(typeSpec.Name.Pos()), text: text})

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}

// typeParamListText spells a type parameter list as the source writes it, without the brackets: `K comparable, V any`.
func typeParamListText(list *ast.FieldList) string {
	text := ""

	for i, field := range list.List {
		if i > 0 {
			text += ", "
		}

		for j, name := range field.Names {
			if j > 0 {
				text += ", "
			}

			text += name.Name
		}

		text += " " + types.ExprString(field.Type)
	}

	return text
}
