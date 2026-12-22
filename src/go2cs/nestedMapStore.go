// nestedMapStore.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A WRITE to an element of a map that is itself an element of a map: `m[a][b]++`, `m[a][b] += v`, `m[a][b], ok = f()`,
// `for m[a][b] = range s`. golib's map<K, V> is a struct and `m[a]` is a value its indexer returns, so C# refuses the
// indexer setter on it (CS1612). The inner map is cast to IMap<K, V> first, `((IMap<K, V>)m[a])[b]++`: an interface is a
// reference, so the setter is allowed, the cast value holds the same map, and each key is evaluated once. A plain
// `m[a][b] = v` keeps its own form, `m[a].Set(b, v)` (visitAssignStmt).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// nestedMapStoreBase casts baseExpr, the rendered base of an index expression that is an assignment TARGET, to its map
// interface when the base is an element of a map. Every other base is returned as it is.
func (v *Visitor) nestedMapStoreBase(indexExpr *ast.IndexExpr, baseExpr string) string {
	outer, isIndex := ast.Unparen(indexExpr.X).(*ast.IndexExpr)

	if !isIndex || mapCoreOf(v.getType(outer.X, false)) == nil {
		return baseExpr
	}

	inner := mapCoreOf(v.getType(indexExpr.X, false))

	if inner == nil {
		return baseExpr
	}

	typeArguments := strings.TrimPrefix(v.getCSharpTypeName(inner), "map<")

	return fmt.Sprintf("((IMap<%s)%s)", typeArguments, baseExpr)
}

// mapCoreOf returns the map type t is, or is defined over, or has as its core type when it is a type parameter; nil when
// t is no map.
func mapCoreOf(t types.Type) *types.Map {
	if t == nil {
		return nil
	}

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return typeParamMapCore(typeParam)
	}

	mapType, _ := t.Underlying().(*types.Map)

	return mapType
}
