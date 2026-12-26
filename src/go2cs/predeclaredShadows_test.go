// predeclaredShadows_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/importer"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const predeclaredShadowsSource = `package m

type Box[string any, T any] struct {
	string string
	v      T
}

func (b *Box[int, _]) Get(x int) int {
	b.string = x
	n := len("a")
	_ = Box[int, bool]{string: x}
	_ = n
	return b.string
}

func (b Box[string, T]) Len() int { return b.len() }

func (b Box[S, T]) len() int { return len("ab") }

func pick[any comparable, E error](a any, e E) any { return a }

func local(p *int) (bool, string) {
	isNil := p == nil
	nil := "s"
	return isNil, nil
}

func guard(x any) any {
	switch nil := x.(type) {
	case int:
		return nil
	}
	return nil
}

type fields struct{ nil int }

type list []*fields

func (f fields) read() int { return f.nil }

func keys(nil int) (fields, list, map[fields]fields, any, map[int]int) {
	type nil2 = fields
	return fields{nil: nil}, list{{nil: nil}, 3: {nil: 1}}, map[fields]fields{{nil: 1}: {nil: nil}},
		struct{ nil nil2 }{nil: nil2{nil: nil}}, map[int]int{nil: nil}
}

func array() [9]int {
	const nil = 4
	return [9]int{nil: 1}
}

func localType() any {
	type nil struct{ nil int }
	return nil{nil: 1}
}

type rows[T any] []T

type table[K comparable, V any] map[K]V

type nested[E any] rows[*E]

type pair[A, B any] struct {
	nil A
	b   B
}

type rowsOf = rows[fields]

func generic(nil int) (rows[fields], table[string, fields], table[fields, *fields], nested[fields], rows[pair[int, fields]], rowsOf, table[int, int]) {
	return rows[fields]{{nil: nil}}, table[string, fields]{"k": {nil: nil}}, table[fields, *fields]{{nil: nil}: {nil: nil}},
		nested[fields]{{nil: nil}}, rows[pair[int, fields]]{{nil: nil, b: fields{nil: nil}}}, rowsOf{{nil: nil}}, table[int, int]{nil: nil}
}
`

const predeclaredShadowsWant = `package m

type Box[Δstring any, T any] struct {
	string Δstring
	v      T
}

func (b *Box[Δint, _Δt1]) Get(x Δint) Δint {
	b.string = x
	n := len("a")
	_ = Box[Δint, bool]{string: x}
	_ = n
	return b.string
}

func (b Box[Δstring, T]) Len() int { return b.len() }

func (b Box[S, T]) len() int { return len("ab") }

func pick[Δany comparable, E error](a Δany, e E) Δany { return a }

func local(p *int) (bool, string) {
	isNil := p == nil
	Δnil := "s"
	return isNil, Δnil
}

func guard(x any) any {
	switch Δnil := x.(type) {
	case int:
		return Δnil
	}
	return nil
}

type fields struct{ nil int }

type list []*fields

func (f fields) read() int { return f.nil }

func keys(Δnil int) (fields, list, map[fields]fields, any, map[int]int) {
	type nil2 = fields
	return fields{nil: Δnil}, list{{nil: Δnil}, 3: {nil: 1}}, map[fields]fields{{nil: 1}: {nil: Δnil}},
		struct{ nil nil2 }{nil: nil2{nil: Δnil}}, map[int]int{Δnil: Δnil}
}

func array() [9]int {
	const Δnil = 4
	return [9]int{Δnil: 1}
}

func localType() any {
	type nil struct{ nil int }
	return nil{nil: 1}
}

type rows[T any] []T

type table[K comparable, V any] map[K]V

type nested[E any] rows[*E]

type pair[A, B any] struct {
	nil A
	b   B
}

type rowsOf = rows[fields]

func generic(Δnil int) (rows[fields], table[string, fields], table[fields, *fields], nested[fields], rows[pair[int, fields]], rowsOf, table[int, int]) {
	return rows[fields]{{nil: Δnil}}, table[string, fields]{"k": {nil: Δnil}}, table[fields, *fields]{{nil: Δnil}: {nil: Δnil}},
		nested[fields]{{nil: Δnil}}, rows[pair[int, fields]]{{nil: Δnil, b: fields{nil: Δnil}}}, rowsOf{{nil: Δnil}}, table[int, int]{Δnil: Δnil}
}
`

// A type parameter named like a predeclared identifier, and a function-level nil, are renamed with their own uses where
// the file is parsed; a field, a method, a struct literal's key, a local type and the predeclared name itself are not.
func TestPredeclaredShadowsAreRenamedWithTheirUses(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parseFileUnparenAddressOperands(fset, "m.go", []byte(predeclaredShadowsSource))

	if err != nil {
		t.Fatal(err)
	}

	var got bytes.Buffer

	if err := format.Node(&got, fset, file); err != nil {
		t.Fatal(err)
	}

	// The printer aligns by the renamed widths, so both sides are formatted.
	want, err := format.Source([]byte(predeclaredShadowsWant))

	if err != nil {
		t.Fatal(err)
	}

	if got.String() != string(want) {
		t.Errorf("got\n%s\nwant\n%s", got.String(), want)
	}

	config := types.Config{Importer: importer.Default()}

	if _, err := config.Check("m", fset, []*ast.File{file}, nil); err != nil {
		t.Errorf("the renamed file does not type-check: %v", err)
	}
}

// Known issue (a field named nil, in a literal with its type left out inside another package's generic slice or map
// type): the pass reads one directory, so the element of lib.List[rec] is not seen as a struct and its key is renamed
// with the variable, which does not build (CS1739). The plain slice beside it is the control. A cure turns this red and
// retires the entry.
func TestKnownIssueForeignGenericElidedNilKeyIsRenamedPinned(t *testing.T) {
	const source = `package m

import "example.com/lib"

type rec struct{ nil int }

func f(nil int) (lib.List[rec], lib.Dict[string, rec], []rec) {
	return lib.List[rec]{{nil: nil}}, lib.Dict[string, rec]{"k": {nil: nil}}, []rec{{nil: nil}}
}
`

	fset := token.NewFileSet()
	file, err := parseFileUnparenAddressOperands(fset, "m.go", []byte(source))

	if err != nil {
		t.Fatal(err)
	}

	var got bytes.Buffer

	if err := format.Node(&got, fset, file); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"lib.List[rec]{{Δnil: Δnil}}",
		`lib.Dict[string, rec]{"k": {Δnil: Δnil}}`,
		"[]rec{{nil: Δnil}}",
	} {
		if !strings.Contains(got.String(), want) {
			t.Errorf("%s is not in\n%s", want, got.String())
		}
	}
}

// Go exports a name whose first letter is upper case, so a letter without case is not exported.
func TestAccessOfANameWithoutLetterCase(t *testing.T) {
	for name, want := range map[string]string{
		"世界": "internal", "作る": "internal", "ǅ": "internal", "name": "internal", "_x": "internal", "@string": "internal", "Δname": "internal",
		"Name": "public", "Éa": "public", "ΔName": "public",
	} {
		if got := getAccess(name); got != want {
			t.Errorf("getAccess(%s) = %s, want %s", name, got, want)
		}
	}
}
