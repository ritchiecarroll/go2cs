// genericNamedPointerRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a GENERIC named pointer type (`type G[T any] *T`) and of a defined type over an
// instantiation of one (`type G2 G[pair]`). A named pointer emits as a `[GoType("ж<T>")] partial struct` that
// go2cs-gen implements over the box, and that declaration takes no type parameters: `G<pair>` named a class of
// arity 0 (CS0308), so the package did not compile. A non-generic named pointer, and a defined type over one in
// the same package or another (`type P2 P`, `type B lib.P`), convert; the generic remainder is disclosed in
// docs/KnownIssues.md and refused here rather than written to fail at the C# build.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// genericNamedPointerSite is one refused declaration.
type genericNamedPointerSite struct {
	position token.Position
	text     string
}

// genericNamedPointerRefusal is the error refuseGenericNamedPointers returns: one canonical diagnostic per declaration.
type genericNamedPointerRefusal struct {
	pkgPath string
	sites   []genericNamedPointerSite
}

func (refusal *genericNamedPointerRefusal) Error() string {
	return fmt.Sprintf("package %s declares a generic named pointer type, or a type over one, which go2cs does not convert (%d declaration(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticGenericNamedPointerRefused)
}

// report prints each refused declaration as a canonical diagnostic.
func (refusal *genericNamedPointerRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticGenericNamedPointerRefused, site.text)
	}
}

// refuseGenericNamedPointers finds every type declaration of the package, at package level or in a function body,
// that declares a generic named pointer type or a defined type over an instantiated one. It returns nil when there
// is none.
func refuseGenericNamedPointers(pkg *packages.Package) *genericNamedPointerRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	refusal := &genericNamedPointerRefusal{pkgPath: pkg.PkgPath}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			typeSpec, ok := node.(*ast.TypeSpec)

			if !ok || typeSpec.Assign.IsValid() {
				return true
			}

			named, ok := info.Defs[typeSpec.Name].Type().(*types.Named)

			if !ok {
				return true
			}

			if _, isPointer := named.Underlying().(*types.Pointer); !isPointer {
				return true
			}

			var text string

			if named.TypeParams().Len() > 0 {
				text = fmt.Sprintf("type %s is a generic named pointer type, which go2cs does not convert: its pointer struct takes no type parameters; "+
					"declare the pointer type for each type argument the package uses (`type %sInt *int`), or use the pointer type `*T` directly (docs/KnownIssues.md#generic-named-pointer-refused)",
					typeSpec.Name.Name, typeSpec.Name.Name)
			} else if base, ok := types.Unalias(info.TypeOf(typeSpec.Type)).(*types.Named); ok && base.TypeArgs().Len() > 0 {
				text = fmt.Sprintf("type %s is defined over %s, an instantiation of a generic named pointer type, which go2cs does not convert; "+
					"define it over the pointer type it names (`type %s %s`; docs/KnownIssues.md#generic-named-pointer-refused)",
					typeSpec.Name.Name, types.TypeString(base, types.RelativeTo(pkg.Types)), typeSpec.Name.Name, types.TypeString(named.Underlying(), types.RelativeTo(pkg.Types)))
			} else {
				return true
			}

			refusal.sites = append(refusal.sites, genericNamedPointerSite{position: pkg.Fset.Position(typeSpec.Name.Pos()), text: text})

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}
