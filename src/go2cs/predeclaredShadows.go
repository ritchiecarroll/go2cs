// predeclaredShadows.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
)

// Go lets a declaration take a predeclared name: `func pick[string any](s string) string` returns its own type
// parameter, and `nil := "s"` declares a variable. Two of those the emission cannot spell:
//
//   - a TYPE PARAMETER named like anything predeclared. A type name is rendered from its text, so `string` was the
//     Go string, and `any`, `int` or `len` rendered as nothing at all (CS1031);
//   - a function-level `nil`. golib's nil is a member C# finds by its simple name, so a local of that name hides it for
//     the whole block, a use above the declaration included (CS0841); and rules throughout the converter read an
//     identifier spelled `nil` as the zero value, so `switch nil := x.(type)` wrote `case nint default:` (CS1003).
//
// Each takes the Δ prefix of any other rename, `Δstring` or `Δnil`, where the file is parsed and before go/types runs,
// as a blank type parameter takes its name (blankTypeParams.go). Every later pass then sees an ordinary name. The
// parser has already resolved each identifier within its function, so a rename reaches its own uses and no others.

// namePredeclaredShadows renames each type parameter named like a predeclared identifier, and each function-level
// declaration named nil, with their uses.
func namePredeclaredShadows(file *ast.File) {
	shadows := map[*ast.Object]bool{}
	typeParams := map[*ast.Object]bool{}

	markTypeParams := func(idents []*ast.Ident) {
		for _, ident := range idents {
			if ident != nil && ident.Obj != nil && types.Universe.Lookup(ident.Name) != nil {
				shadows[ident.Obj] = true
				typeParams[ident.Obj] = true
			}
		}
	}

	members := map[*ast.Object]bool{}
	fieldKeys := map[*ast.Ident]bool{}

	// The identifiers to rename that the parser gives no object: a receiver's type parameters and their uses.
	shadowed := map[*ast.Ident]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncDecl:
			if n.Recv != nil && len(n.Recv.List) == 1 {
				receiverUses(file, n, shadowed)
			}

			markTypeParams(fieldListIdents(n.Type.TypeParams))
		case *ast.TypeSpec:
			markTypeParams(fieldListIdents(n.TypeParams))
		case *ast.StructType:
			for _, ident := range fieldListIdents(n.Fields) {
				members[ident.Obj] = true
			}
		case *ast.InterfaceType:
			for _, ident := range fieldListIdents(n.Methods) {
				members[ident.Obj] = true
			}
		case *ast.KeyValueExpr:
			if key, isIdent := n.Key.(*ast.Ident); isIdent {
				fieldKeys[key] = true
			}
		}

		return true
	})

	// A package-level nil keeps its name: another file's use of it is not resolved here.
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, isIdent := node.(*ast.Ident); isIdent && ident.Name == "nil" && ident.Obj != nil && ident.Obj.Kind != ast.Lbl &&
			!members[ident.Obj] && file.Scope.Lookup(ident.Name) != ident.Obj {
			shadows[ident.Obj] = true
		}

		return true
	})

	if len(shadows) == 0 && len(shadowed) == 0 {
		return
	}

	ast.Inspect(file, func(node ast.Node) bool {
		ident, isIdent := node.(*ast.Ident)

		// The parser resolves a struct literal's key to a type parameter of the same name; no type is a key, so it is a field.
		if !isIdent || !shadowed[ident] && (!shadows[ident.Obj] || fieldKeys[ident] && typeParams[ident.Obj]) {
			return true
		}

		ident.Name = ShadowVarMarker + ident.Name

		blankTypeParamLock.Lock()
		blankTypeParamDefs[ident] = true
		blankTypeParamLock.Unlock()

		return true
	})
}

// receiverUses adds to shadowed the type parameters decl's receiver declares under a predeclared name, with their uses.
// The parser declares a receiver's type parameters in the method's scope and gives neither them nor their uses an
// object (go.dev/issue/50956), but it reports every other name it cannot resolve, a predeclared one included. So an
// identifier of that name which has no object and is not reported is a use, unless the parser never looks it up: a
// selected name, a literal's key, a label or the method's own name.
func receiverUses(file *ast.File, decl *ast.FuncDecl, shadowed map[*ast.Ident]bool) {
	recv := decl.Recv.List[0].Type

	if star, isPointer := recv.(*ast.StarExpr); isPointer {
		recv = star.X
	}

	// A parenthesized receiver's type parameters are not declared at all, so renaming one would leave its uses behind.
	if _, isParen := recv.(*ast.ParenExpr); isParen {
		return
	}

	names := map[string]bool{}

	for _, ident := range receiverTypeParamIdents(recv) {
		if ident != nil && types.Universe.Lookup(ident.Name) != nil {
			names[ident.Name] = true
		}
	}

	if len(names) == 0 {
		return
	}

	otherwise := map[*ast.Ident]bool{decl.Name: true}

	for _, ident := range file.Unresolved {
		otherwise[ident] = true
	}

	ast.Inspect(decl, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			otherwise[n.Sel] = true
		case *ast.KeyValueExpr:
			if key, isIdent := n.Key.(*ast.Ident); isIdent {
				otherwise[key] = true
			}
		case *ast.LabeledStmt:
			otherwise[n.Label] = true
		case *ast.BranchStmt:
			otherwise[n.Label] = true
		case *ast.Ident:
			if names[n.Name] && n.Obj == nil && !otherwise[n] {
				shadowed[n] = true
			}
		}

		return true
	})
}
