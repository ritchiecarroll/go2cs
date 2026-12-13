// closureRepointedParams_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// A type parameter with a pointer core is erased to its box like a plain pointer parameter, so a func literal that
// assigns it must find it here (P4-REPOINT-TYPEPARAM; behavioral row RepointTypeParamPointer). The candidate filter
// keyed on the Go type's underlying type being a pointer, which a type parameter's never is. The caller still decides
// with paramPointerType; this set includes every parameter that can be erased and no other.
const closureRepointedParamsFixture = `package rp

type pair struct{ x int }

type intPtr interface{ *int }

type setter[T any] interface {
	*T
	set(int)
}

func plain(p *int, other *int)              { f := func() { p = other }; f() }
func generic[P *int](p P, other P)          { f := func() { p = other }; f() }
func named[P intPtr](p P, other P)          { f := func() { p = other }; f() }
func field[P *pair](p P, other P)           { f := func() { p = other }; f() }
func idiom[T any, PT setter[T]](p PT, o PT) { f := func() { p = o }; f() }
func shadowed[P *int](p P, other P)         { f := func() { p := other; _ = p }; f() }
func body[P *int](p P, other P)             { p = other }
func value[T any](p T, other T)             { f := func() { p = other }; f() }
`

func TestClosureRepointedParamsIncludePointerCoreTypeParams(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "rp.go", closureRepointedParamsFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}

	if _, err := (&types.Config{Importer: importer.Default()}).Check("rp", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)

		if !ok {
			continue
		}

		for obj := range closureRepointedPointerParams(funcDecl, info) {
			got[funcDecl.Name.Name+"."+obj.Name()] = true
		}
	}

	for _, want := range []string{"plain.p", "generic.p", "named.p", "field.p", "idiom.p"} {
		if !got[want] {
			t.Errorf("%s: a parameter a func literal assigns must be found (got %v)", want, got)
		}
	}

	// value.p has no pointer core, so it is never erased; shadowed and body assign no parameter from a literal.
	for _, refused := range []string{"value.p", "shadowed.p", "body.p", "shadowed.other", "generic.other"} {
		if got[refused] {
			t.Errorf("%s: not assigned by a func literal, must not be found (got %v)", refused, got)
		}
	}
}
