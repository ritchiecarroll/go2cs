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
// literal kind (slice, array, map, chan, func, struct, interface) then takes exactly the path its direct
// `type D <literal>` spelling takes (visitTypeSpec). Read through the alias's own name instead, each kind fell to the
// alias's C# spelling, where a foreign element's package path read as a namespace (`/*slice<io.fs.FileMode>*/`), a
// channel declared a `channel<T>` go2cs-gen never implements, and an interface declared nothing at all.
//
// A POINTER literal is not followed: a defined type over a named pointer type, alias or not, already declares the
// pointer struct from the go/types target (visitIdent's definedOverNamedPointer), with a rooted element.
//
// The literal is written in the defined type's file, while its syntax was written in the alias's: a qualifier there
// may name another package here (`fs` for io/fs there, for a module package here). The kinds above spell their
// element, key, field, parameter and method types from go/types, rooted where needed; an interface's EMBEDS are
// spelled from the syntax, so an embed whose qualifier this file does not bind to the same package is spelled through
// its own namespace instead (rootedForeignFileEmbed).
//
// Only a SAME-package chain is followed to its declaration. An alias declared in another package has no TypeSpec in
// this package's syntax, nor has a generic alias's instantiation a literal of its own: those are declared from the
// alias's go/types target where an emitter takes one (slice, array, map, chan: emitDefinedOverAliasTarget; pointer:
// definedOverNamedPointer), and refused by name where none does (func, struct: definedOverAliasTargetRefusal.go). A
// chain that ends at a NAMED type keeps its current route.

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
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
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.StructType, *ast.InterfaceType:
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
// It reports whether it declared the type. A func or struct target is refused before conversion
// (definedOverAliasTargetRefusal.go), a pointer target takes visitIdent's named-pointer route, and an interface
// target takes visitTypeSpec's interface-alias route.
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

// rootedForeignFileEmbed answers the C# spelling of an interface embed, given as text, for the file being converted.
// An embed written in another file of this package (an alias's literal, reached by definedOverAliasLiteral) and
// qualified by a name this file does not bind to the same package is spelled through that package's own namespace
// (`global::go.io.fs_package.DirEntry`): through the qualifier it bound a different package here, or none. Every other
// embed keeps its text.
func (v *Visitor) rootedForeignFileEmbed(embed ast.Expr, text string) string {
	file := v.astFile

	if file == nil || v.info == nil || (embed.Pos() >= file.FileStart && embed.Pos() <= file.FileEnd) {
		return text
	}

	qualified := ast.Unparen(embed)

	switch generic := qualified.(type) {
	case *ast.IndexExpr:
		qualified = generic.X
	case *ast.IndexListExpr:
		qualified = generic.X
	}

	var (
		imported *types.Package
		bound    string
	)

	switch expr := qualified.(type) {
	case *ast.SelectorExpr:
		qualifier, ok := expr.X.(*ast.Ident)

		if !ok {
			return text
		}

		pkgName, ok := v.info.Uses[qualifier].(*types.PkgName)

		if !ok {
			return text
		}

		imported, bound = pkgName.Imported(), qualifier.Name
	case *ast.Ident:
		// A dot-imported embed: this file binds it only through the same dot import.
		obj := v.info.Uses[expr]

		if obj == nil || obj.Pkg() == nil || obj.Pkg() == v.pkg {
			return text
		}

		imported, bound = obj.Pkg(), "."
	default:
		return text
	}

	for _, spec := range file.Imports {
		pkgName := v.info.PkgNameOf(spec)

		if pkgName == nil || pkgName.Imported() != imported {
			continue
		}

		name := pkgName.Name()

		if spec.Name != nil {
			name = spec.Name.Name
		}

		if name == bound {
			return text
		}
	}

	namespace := "global::" + RootNamespace + "." + convertImportPathToNamespace(imported.Path(), PackageSuffix)

	if bound == "." {
		return namespace + "." + text
	}

	if _, rest, found := strings.Cut(text, "."); found {
		return namespace + "." + rest
	}

	return text
}
