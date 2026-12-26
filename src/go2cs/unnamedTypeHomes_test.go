// unnamedTypeHomes_test.go - Gbtc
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

// unnamedKeyFixture declares pairs of one type written in two ways (A and B), and types that no other package can write.
const unnamedKeyFixture = `package lib

import "io"

type Point struct{ X, Y int }
type Alias = Point
type Num = int
type List[T any] struct{ V T }
type hidden struct{ N int }

type (
	Grouped_A  = struct{ X, Y int }
	Grouped_B  = struct{ X int; Y int }
	Byte_A     = struct{ B []byte; R rune }
	Byte_B     = struct{ B []uint8; R int32 }
	Any_A      = struct{ V any }
	Any_B      = struct{ V interface{} }
	Aliased_A  = struct{ P Alias; N Num }
	Aliased_B  = struct{ P Point; N int }
	Params_A   = struct{ F func(a, b int) (n int, err error) }
	Params_B   = struct{ F func(int, int) (int, error) }
	Order_A    = interface{ Close() error; Read(p []byte) (int, error) }
	Order_B    = interface{ Read(b []byte) (n int, err error); Close() error }
	Embeds_A   = interface{ io.Reader; io.Writer }
	Embeds_B   = interface{ Write([]byte) (int, error); Read(p []byte) (n int, err error) }
	Generic_A  = struct{ L List[Num] }
	Generic_B  = struct{ L List[int] }
)

type (
	Tag_1      = struct{ X int }
	Tag_2      = struct{ X int "json:\"x\"" }
	Embed_1    = struct{ Point }
	Embed_2    = struct{ Point Point }
	Embed_3    = struct{ Alias }
	Pointer_1  = struct{ *Point }
	Length_1   = struct{ A [2]int }
	Length_2   = struct{ A [3]int }
	Dir_1      = struct{ C chan int }
	Dir_2      = struct{ C <-chan int }
	Dir_3      = struct{ C chan (<-chan int) }
	Dir_4      = struct{ C chan<- chan int }
	Variadic_1 = struct{ F func(...int) }
	Variadic_2 = struct{ F func([]int) }
	Method_1   = interface{ Get() int }
	Method_2   = interface{ Get() Point }
)

type (
	Private_1 = struct{ x int }
	Private_2 = struct{ X struct{ y int } }
	Private_3 = struct{ H hidden }
	Private_4 = struct{ H []*hidden }
	Private_5 = interface{ get() int }
	Private_6 = struct{ hidden }
)

func Over[T any]() any { return struct{ OverT T }{} }

func Local() any { type Inner int; return struct{ LocalI Inner }{} }
`

// TestUnnamedTypeKey pins the key of an unnamed type's home: one key for one Go type however it is written, two for two, and
// none for a type that another package cannot write.
func TestUnnamedTypeKey(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "lib.go", unnamedKeyFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := config.Check("example.com/lib", fset, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	owner := map[string]string{}

	for _, name := range pkg.Scope().Names() {
		obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)

		if !ok || !obj.IsAlias() || name == "Alias" || name == "Num" {
			continue
		}

		key, ok := unnamedTypeKey(obj.Type())
		stem, form := name[:len(name)-2], name[len(name)-1:]

		if stem == "Private" {
			if ok {
				t.Errorf("%s: another package cannot write this type, and it has the key %s", name, key)
			}

			continue
		}

		if !ok {
			t.Errorf("%s: no key", name)
			continue
		}

		// Identical types share a key, and only they do.
		of := name

		if form == "A" || form == "B" {
			of = stem
		}

		if other, seen := owner[key]; seen && other != of {
			t.Errorf("%s and %s have one key: %s", name, other, key)
		} else if !seen && form == "B" {
			t.Errorf("%s: its key is not that of %s_A: %s", name, stem, key)
		}

		owner[key] = of
	}

	if len(owner) != 24 {
		t.Errorf("the fixture gives %d keys, not 24", len(owner))
	}

	for expr, tv := range info.Types {
		literal, ok := expr.(*ast.StructType)

		if !ok || len(literal.Fields.List) != 1 || len(literal.Fields.List[0].Names) != 1 {
			continue
		}

		if field := literal.Fields.List[0].Names[0].Name; field == "OverT" || field == "LocalI" {
			if key, ok := unnamedTypeKey(tv.Type); ok {
				t.Errorf("%s: a type over a type parameter or a local type has the key %s", field, key)
			}
		}
	}
}
