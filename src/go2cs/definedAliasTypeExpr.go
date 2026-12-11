// definedAliasTypeExpr.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A DEFINED type written over a same-package ALIAS of a literal type is a defined type over that literal:
//
//	type SA = []fs.FileMode
//	type DS SA              // declares what `type DS []fs.FileMode` declares
//
// The alias is no type of its own, so the declaration takes the type expression the alias chain ends at, and every
// kind (slice, array, map, chan, func, pointer, struct, interface) then takes exactly the path its direct
// `type D <literal>` spelling takes (visitTypeSpec). Read through the alias's own name instead, each kind fell to the
// alias's C# spelling, where a foreign element's package path read as a namespace (`/*slice<io.fs.FileMode>*/`), a
// channel declared a `channel<T>` go2cs-gen never implements, and an interface declared nothing at all.
//
// Only a SAME-package chain is followed to its declaration. An alias declared in another package has no TypeSpec in
// this package's syntax, nor has a generic alias's instantiation a literal of its own: those are declared from the
// alias's go/types target where an emitter takes one (slice, array, map, chan: emitDefinedOverAliasTarget), and
// refused by name where none does (func, pointer, struct: definedOverAliasTargetRefusal.go). A chain that ends at a
// NAMED type keeps its current route.

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

// packageAliasTypeSpecs maps each alias declared in the package being converted, at package level or inside a
// function, to its TypeSpec. Filled by collectAliasTypeSpecs, which every driver runs from collectMovedInitVars, and
// reset per package.
var packageAliasTypeSpecs = map[*types.TypeName]*ast.TypeSpec{}

// collectAliasTypeSpecs records every alias declaration in syntax, the whole package as the compiler sees it.
func collectAliasTypeSpecs(info *types.Info, syntax []*ast.File) {
	packageAliasTypeSpecs = aliasTypeSpecs(info, syntax)
}

// aliasTypeSpecs maps every alias declared in syntax, at package level or inside a function, to its TypeSpec.
func aliasTypeSpecs(info *types.Info, syntax []*ast.File) map[*types.TypeName]*ast.TypeSpec {
	specs := map[*types.TypeName]*ast.TypeSpec{}

	for _, file := range syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			if spec, ok := node.(*ast.TypeSpec); ok && spec.Assign.IsValid() {
				if alias, ok := info.Defs[spec.Name].(*types.TypeName); ok {
					specs[alias] = spec
				}
			}

			return true
		})
	}

	return specs
}

// definedOverAliasLiteral returns the literal type expression a defined type's right-hand side reaches through a
// chain of aliases declared in the same package (`type DS SA` over `type SA = AA` over `type AA = []fs.FileMode`
// answers the `[]fs.FileMode` node), or rhs itself when the right-hand side names no such chain. specOf finds an
// alias's declaration in that package's syntax, or nil.
func definedOverAliasLiteral(rhs ast.Expr, info *types.Info, specOf func(*types.TypeName) *ast.TypeSpec) ast.Expr {
	if info == nil {
		return rhs
	}

	seen := map[*types.TypeName]bool{}
	expr := rhs

	for {
		ident, ok := ast.Unparen(expr).(*ast.Ident)

		if !ok {
			break
		}

		alias, ok := info.Uses[ident].(*types.TypeName)

		if !ok || !alias.IsAlias() || seen[alias] {
			return rhs
		}

		seen[alias] = true
		spec := specOf(alias)

		if spec == nil || spec.TypeParams != nil {
			return rhs
		}

		expr = spec.Type
	}

	if expr == rhs {
		return rhs
	}

	switch literal := ast.Unparen(expr).(type) {
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.StarExpr, *ast.StructType, *ast.InterfaceType:
		return literal
	}

	return rhs
}

// convertingPackageAliasSpec is definedOverAliasLiteral's lookup for the package being converted, which knows its
// function-local aliases too.
func convertingPackageAliasSpec(alias *types.TypeName) *ast.TypeSpec {
	return packageAliasTypeSpecs[alias]
}

// packageLevelAliasSpec returns a lookup of the package-level alias declarations in syntax, for a package other than
// the one being converted (definedTypeSpecRHS).
func packageLevelAliasSpec(syntax []*ast.File, info *types.Info) func(*types.TypeName) *ast.TypeSpec {
	return func(alias *types.TypeName) *ast.TypeSpec {
		for _, file := range syntax {
			for _, decl := range file.Decls {
				genDecl, isGenDecl := decl.(*ast.GenDecl)

				if !isGenDecl {
					continue
				}

				for _, spec := range genDecl.Specs {
					if typeSpec, isTypeSpec := spec.(*ast.TypeSpec); isTypeSpec && typeSpec.Assign.IsValid() && info.Defs[typeSpec.Name] == alias {
						return typeSpec
					}
				}
			}
		}

		return nil
	}
}

// emitDefinedOverAliasTarget declares a defined type whose right-hand side is an alias of a slice, array, map or
// channel literal that definedOverAliasLiteral could not follow to a literal of this package: another package's alias
// (`type DS lib.SA`), one reached through a dot import, a same-package alias of such an alias, or an instantiated
// generic alias. The declaration is built from the alias's go/types target by the emitter the literal itself uses.
// It reports whether it declared the type. A func, pointer or struct target is refused before conversion
// (definedOverAliasTargetRefusal.go), and an interface target takes visitTypeSpec's interface-alias route.
func (v *Visitor) emitDefinedOverAliasTarget(rhs ast.Expr, identType types.Type, name string) bool {
	alias, ok := v.info.TypeOf(rhs).(*types.Alias)

	if !ok {
		return false
	}

	switch target := types.Unalias(alias).(type) {
	case *types.Slice:
		v.emitDefinedAliasedArrayType(target.Elem(), nil, identType, name)
	case *types.Array:
		arrayLen := strconv.FormatInt(target.Len(), 10)
		v.emitDefinedAliasedArrayType(target.Elem(), func() (string, string) { return arrayLen, arrayLen }, identType, name)
	case *types.Map:
		v.emitDefinedMapType(target.Key(), target.Elem(), identType, name)
	case *types.Chan:
		v.emitDefinedChanType(target.Elem(), identType, name)
	default:
		return false
	}

	return true
}

// emitDefinedAliasedArrayType hands a defined type over a slice or array alias to the array emitter, its element named
// the way visitArrayType names a composite element: fully qualified, so the generated array partial, which lives
// without this file's package aliases, resolves it.
func (v *Visitor) emitDefinedAliasedArrayType(eltType types.Type, length func() (value, expr string), identType types.Type, name string) {
	csTypeName := canonicalizeQualifierRename(convertToCSTypeName(v.getFullyQualifiedTypeName(eltType, false)))
	v.emitDefinedArrayType(csTypeName, csTypeName, eltType, length, identType, name, nil, token.NoPos)
}
