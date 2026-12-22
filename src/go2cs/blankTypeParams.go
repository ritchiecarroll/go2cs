// blankTypeParams.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"sync"
)

// BLANK TYPE PARAMETERS. Go lets a type parameter be the blank identifier wherever one is declared: on a generic
// function (`func first[_ any, T any](_ int, v T) T`), on a generic type (`type Tag[_ any] struct{…}`) and on a
// method's receiver (`func (b Box[_]) Kind(_ int) string`). C# has no blank type parameter. Emitted as `_`, the name
// is a type parameter beside a parameter `_` (`Kind<_>(this Box<_> b, nint _)`), a duplicate in an all-blank list
// (`pair<_, _>`), and a type name that turns every `_ = x` discard in the body into an assignment to a type.
//
// A blank type parameter is never referenced, so it can take any name no other declaration in its scope has. Each is
// renamed _ΔtN where the file is parsed, before go/types runs, N being its position in its own list: `Pair[_, V]` is
// `Pair[_Δt0, V]`, `pair[_, _ any]` is `pair[_Δt0, _Δt1 any]`. Every later pass, the type checker included, then sees
// an ordinary named type parameter, with no rule to remember. The name is collision-proof because a Go identifier of
// that shape is refused (markerGlyphRefusal.go, deltaBlankTypeParamPattern); the identifiers renamed here are exempt
// from that refusal (isBlankTypeParamDef), as the range-over-func lowering's own temporaries are.

// BlankTypeParamPrefix starts the name a blank type parameter is given: _ΔtN.
const BlankTypeParamPrefix = "_" + ShadowVarMarker + "t"

// blankTypeParamDefs holds every identifier nameBlankTypeParams or namePredeclaredShadows renamed: names go2cs generated,
// which the refusal of a SOURCE name spelled like one must not read as the package's own. Files are parsed concurrently, so it is locked.
var (
	blankTypeParamDefs = map[*ast.Ident]bool{}
	blankTypeParamLock sync.RWMutex
)

// isBlankTypeParamDef reports whether ident was renamed where its file was parsed, by nameBlankTypeParams or
// namePredeclaredShadows.
func isBlankTypeParamDef(ident *ast.Ident) bool {
	blankTypeParamLock.RLock()
	defer blankTypeParamLock.RUnlock()

	return blankTypeParamDefs[ident]
}

// nameBlankTypeParams renames each blank type parameter file declares: those of its generic functions and types, and
// those of its methods' receivers.
func nameBlankTypeParams(file *ast.File) {
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Recv != nil && len(decl.Recv.List) == 1 {
				nameBlankIdents(receiverTypeParamIdents(decl.Recv.List[0].Type))
			}

			nameBlankIdents(fieldListIdents(decl.Type.TypeParams))
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if typeSpec, isType := spec.(*ast.TypeSpec); isType {
					nameBlankIdents(fieldListIdents(typeSpec.TypeParams))
				}
			}
		}
	}
}

// receiverTypeParamIdents answers the type parameters a receiver type declares, in order: `Pair[K, _]` and
// `*(Pair[K, _])` declare K and _. An index that is not an identifier is a syntax error the type checker reports.
func receiverTypeParamIdents(recv ast.Expr) []*ast.Ident {
	for {
		switch expr := recv.(type) {
		case *ast.ParenExpr:
			recv = expr.X
			continue
		case *ast.StarExpr:
			recv = expr.X
			continue
		case *ast.IndexExpr:
			return identsOf([]ast.Expr{expr.Index})
		case *ast.IndexListExpr:
			return identsOf(expr.Indices)
		}

		return nil
	}
}

// identsOf answers exprs as identifiers, keeping each position: a non-identifier is nil.
func identsOf(exprs []ast.Expr) []*ast.Ident {
	idents := make([]*ast.Ident, len(exprs))

	for i, expr := range exprs {
		idents[i], _ = expr.(*ast.Ident)
	}

	return idents
}

// fieldListIdents answers the names a type parameter list declares, in order: `[_, _ any, T comparable]` is _, _, T.
func fieldListIdents(list *ast.FieldList) []*ast.Ident {
	if list == nil {
		return nil
	}

	var idents []*ast.Ident

	for _, field := range list.List {
		idents = append(idents, field.Names...)
	}

	return idents
}

// nameBlankIdents renames each blank identifier among idents _ΔtN, N being its position in the list.
func nameBlankIdents(idents []*ast.Ident) {
	for i, ident := range idents {
		if ident == nil || ident.Name != "_" {
			continue
		}

		ident.Name = fmt.Sprintf("%s%d", BlankTypeParamPrefix, i)

		blankTypeParamLock.Lock()
		blankTypeParamDefs[ident] = true
		blankTypeParamLock.Unlock()
	}
}
