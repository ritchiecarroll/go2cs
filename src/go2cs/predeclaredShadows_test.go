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
	"path/filepath"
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

// A field named nil, in a literal with its type left out inside another package's generic type (issue 136). The pass reads
// the other package's declaration for it, since the same text is a struct's field in `lib.List[rec]` and a map's key in
// `lib.Counts[rec]`. In an index or a map's key `nil` is the variable, and takes its new name: a key of type any would read Go's
// nil there in silence.
func TestElidedKeysInsideAnotherPackagesGenericType(t *testing.T) {
	const source = `package m

import (
	"example.com/lib"
	. "example.com/dot"
)

type rec struct {
	nil int
	lib.Base
}

type own[T any] lib.List[T]

type box[T any] struct{ nil T }

func f(nil int) []any {
	return []any{
		lib.List[rec]{{nil: nil}},
		lib.List[*rec]{{nil: nil, Base: lib.Base{}}},
		lib.Dict[string, rec]{"k": {nil: nil}},
		lib.Dict[rec, int]{{nil: nil}: nil},
		lib.List[lib.List[rec]]{{{nil: nil}}},
		lib.List[[]rec]{{{nil: nil}}},
		lib.Dict[string, map[rec]rec]{"m": {{nil: nil}: {nil: nil}}},
		lib.List[box[int]]{{nil: nil}},
		lib.List[struct{ nil int }]{{nil: nil}},
		own[rec]{{nil: nil}},
		Dots[rec]{{nil: nil}},
		lib.List[map[int]int]{{nil: 1}},
		lib.List[map[int]rec]{{nil: {nil: nil}}},
		lib.Dict[int, rec]{nil: {nil: nil}},
		lib.AnyBuckets[rec]{{nil: rec{nil: 1}}},
		lib.Buckets[rec]{{nil: rec{nil: 1}}},
		lib.Buckets[rec]{{nil: {nil: nil}}},
		lib.Counts[rec]{{nil: nil}},
		beside{{nil: {nil: nil}}},
		lib.Rows[rec]{{nil: nil}},
	}
}
`

	root := t.TempDir()

	for name, text := range map[string]string{
		"go.mod":     "module example.com\n\ngo 1.23\n",
		"m/m.go":     source,
		"dot/dot.go": "package dot\n\ntype Dots[T any] []T\n",
		"lib/lib.go": "package lib\n\nimport \"example.com/deep-er\"\n\ntype Base struct{ N int }\n\ntype Rows[T any] deeper.Row[T]\n",
		"lib/list.go": "package lib\n\ntype List[T any] []T\n\ntype Dict[K comparable, V any] map[K]V\n\ntype AnyBuckets[T any] []map[any]T\n\n" +
			"type Buckets[T any] []map[int]T\n\ntype Counts[T any] []map[int]int\n",
		"deep-er/row.go": "package deeper\n\ntype Row[E any] []E\n",
		// Files that this build leaves out, each with the name of a type as another kind.
		"lib/zz_ignored.go": "//go:build ignore\n\npackage lib\n\ntype Buckets[T any] []T\n",
		"lib/zz_plan9.go":   "package lib\n\ntype Counts[T any] []T\n",
		"m/zz_ignored.go":   "//go:build ignore\n\npackage m\n\ntype own[T any] []map[int]T\n\ntype beside []rec\n",
		"m/beside.go":       "package m\n\ntype beside []map[int]rec\n",
	} {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), text)
	}

	fset := token.NewFileSet()
	file, err := parseFileUnparenAddressOperands(fset, filepath.Join(root, "m", "m.go"), []byte(source))

	if err != nil {
		t.Fatal(err)
	}

	var got bytes.Buffer

	if err := format.Node(&got, fset, file); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"lib.AnyBuckets[rec]{{Δnil: rec{nil: 1}}}",
		"lib.Buckets[rec]{{Δnil: rec{nil: 1}}}",
		"lib.Buckets[rec]{{Δnil: {nil: Δnil}}}",
		"lib.Counts[rec]{{Δnil: Δnil}}",
		"beside{{Δnil: {nil: Δnil}}}",
		"lib.Rows[rec]{{nil: Δnil}}",
		"lib.List[rec]{{nil: Δnil}}",
		"lib.List[*rec]{{nil: Δnil, Base: lib.Base{}}}",
		`lib.Dict[string, rec]{"k": {nil: Δnil}}`,
		"lib.Dict[rec, int]{{nil: Δnil}: Δnil}",
		"lib.List[lib.List[rec]]{{{nil: Δnil}}}",
		"lib.List[[]rec]{{{nil: Δnil}}}",
		`lib.Dict[string, map[rec]rec]{"m": {{nil: Δnil}: {nil: Δnil}}}`,
		"lib.List[box[int]]{{nil: Δnil}}",
		"lib.List[struct{ nil int }]{{nil: Δnil}}",
		"\t\town[rec]{{nil: Δnil}}",
		"Dots[rec]{{nil: Δnil}}",
		"lib.List[map[int]int]{{Δnil: 1}}",
		"lib.List[map[int]rec]{{Δnil: {nil: Δnil}}}",
		"lib.Dict[int, rec]{Δnil: {nil: Δnil}}",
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
