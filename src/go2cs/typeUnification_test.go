// typeUnification_test.go - Gbtc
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

// What a type and an interface ask of each other's type parameters is read from their methods alone, so it is the same for every
// conversion of the pair. `-` is a pair that no arguments make agree, `?` a parameter that may be any type.
func TestTypeArgumentsSettledByMethods(t *testing.T) {
	const source = `package p

type box[A, B any] struct{ a A; b B }

func (box[A, B]) Name() B                { panic(0) }
func (box[A, B]) First() A               { panic(0) }
func (box[A, B]) Rest() []B              { panic(0) }
func (box[A, B]) Swap(a A, b B) (B, A)   { return b, a }
func (box[A, B]) Table(map[int]A) func(B) { return nil }
func (box[A, B]) Self() box[A, B]        { panic(0) }
func (box[A, B]) Many(...A)              {}
func (box[A, B]) Fixed() int             { return 0 }

type namer interface{ Name() string }
type numbered interface{ Name() string; Fixed() string }
type keyed[K any] interface{ First() K; Name() string }
type open[K, L any] interface{ First() L }
type nested[K any] interface{ Name() []K }
type swapper[X any] interface{ Swap(X, X) (X, X) }
type table[X any] interface{ Table(map[int]X) func([]X) }
type self[X any] interface{ Self() box[X, string] }
type spread[X any] interface{ Many(...X) }
type listed[X any] interface{ Many([]X) }
type looped[X any] interface{ Name() X; Rest() X }
type crossed[X any] interface{ First() X; Name() []X; Rest() [][]string }
`
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("p", set, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	named := func(name string) *types.Named { return pkg.Scope().Lookup(name).Type().(*types.Named) }

	params := func(named *types.Named) (list []*types.TypeParam) {
		for i := range named.TypeParams().Len() {
			list = append(list, named.TypeParams().At(i))
		}

		return list
	}

	write := func(params []*types.TypeParam, settled map[*types.TypeParam]types.Type) (text string) {
		for _, param := range params {
			if argument := settled[param]; argument == nil {
				text += " ?"
			} else {
				text += " " + types.TypeString(argument, func(*types.Package) string { return "" })
			}
		}

		return text
	}

	box := named("box")

	for iface, want := range map[string]string{
		"namer":    " ? string |",
		"numbered": "-",
		"keyed":    " ? string | A",
		"open":     " ? ? | ? A",
		"nested":   " ? []K | ?",
		"swapper":  " ? A | A",
		"table":    " ? []A | A",
		"self":     " ? string | A",
		"spread":   " ? ? | A",
		"listed":   "-",
		"looped":   "-",
		"crossed":  " string []string | string",
	} {
		definition := named(iface)
		settled, own, ok := typeArgumentsSettledBy(box, params(box), definition.Underlying().(*types.Interface), params(definition))
		got := "-"

		if ok {
			got = write(params(box), own) + " |" + write(params(definition), settled)
		}

		if got != want {
			t.Errorf("%s: got %q, want %q", iface, got, want)
		}
	}
}
