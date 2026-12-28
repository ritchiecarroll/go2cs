// sealedThroughEmbed_test.go - Gbtc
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
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const sealedEmbedLib = `package lib

type Sealed interface {
	Decode() string
	seal() string
}

type Marker interface{ mark() }
type hidden interface{ seal() string }
type Open interface{ Decode() string }
type Of[T any] interface{ seal() T }

type V struct{}

func (V) Decode() string { return "" }
func (V) seal() string   { return "" }

type P struct{}

func (*P) Decode() string { return "" }
func (*P) seal() string   { return "" }

type M struct{}

func (M) mark() {}

type Gen[T any] struct{}

func (Gen[T]) mark() {}

type Text struct{}

func (Text) Decode() string { return "" }

type Inner struct{ Open }
type Inner2 struct{ Inner }
type held struct{ Open }
type Held struct{ held }
type DV struct{ V }

type wrapped interface{ mark() }
type Wrap struct{ wrapped }
`

type sealedEmbedImporter struct {
	lib  *types.Package
	next types.Importer
}

func (i sealedEmbedImporter) Import(path string) (*types.Package, error) {
	if path == i.lib.Path() {
		return i.lib, nil
	}

	return i.next.Import(path)
}

func sealedEmbedPackage(t *testing.T, path, source string, imports types.Importer) *types.Package {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path+".go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := (&types.Config{Importer: imports}).Check(path, fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	return pkg
}

// TestSealedPairsThroughEmbed: the interfaces recorded at the declaration of T, by value and by pointer.
func TestSealedPairsThroughEmbed(t *testing.T) {
	lib := sealedEmbedPackage(t, "lib", sealedEmbedLib, importer.Default())

	for _, c := range []struct {
		name, source, want string
	}{
		{"value embed", `type T struct{ lib.V }`, "Sealed *Sealed"},
		{"pointer embed", `type T struct{ *lib.V }`, "Sealed *Sealed"},
		{"pointer receiver", `type T struct{ lib.P }`, "*Sealed"},
		{"pointer receiver through a pointer", `type T struct{ *lib.P }`, "Sealed *Sealed"},
		{"two levels", `type U struct{ lib.V }; type T struct{ U }`, "Sealed *Sealed"},
		{"defined over a struct", `type U struct{ lib.V }; type T U`, "Sealed *Sealed"},
		{"generic", `type T[E any] struct { lib.V; e E }`, "Sealed *Sealed"},
		{"own method of the unexported name", `type T struct{ lib.V }; func (T) seal() string { return "" }`, "Sealed *Sealed"},
		{"marker", `type T struct{ lib.M }`, "Marker *Marker"},
		{"two embeds", `type T struct { lib.M; lib.V }`, "Marker *Marker Sealed *Sealed"},
		{"generic embed", `type T struct{ lib.Gen[int] }`, "Marker *Marker"},
		{"own interface over lib's", `type Mine interface { lib.Sealed; X() }; type T struct{ lib.V }; func (*T) X() {}`, "Sealed *Sealed *Mine"},
		{"an embedded interface beside an own method of the name", `type T struct{ lib.Sealed }; func (T) seal() string { return "" }`, "Sealed *Sealed"},
		{"an embedded interface beside a struct with the other method", `type T struct { lib.M; lib.Sealed }; type Both interface { lib.Sealed; lib.Marker }`, "Marker *Marker Both *Both"},
		{"two providers of an exported method", `type U struct{ lib.Text }; type T struct { U; lib.V }`, "Sealed *Sealed"},
		{"one type at two depths", `type U struct{ lib.V }; type T struct { U; lib.V }`, "Sealed *Sealed"},
		{"another package's type below", `type U struct{ lib.P }; type T struct { *lib.V; U }`, "Sealed *Sealed"},
		{"defined over a struct with two embeds", `type U struct{ lib.V }; type S struct { U; lib.V }; type T S`, "Sealed *Sealed"},
		{"generic with two embeds", `type U struct{ lib.V }; type T[E any] struct { U; lib.V; e E }`, "Sealed *Sealed"},

		// Another package's struct that has Decode from an interface, at a depth go2cs-gen cannot read.
		{"beside a deeper interface method of lib's", `type U struct{ lib.V }; type T struct { lib.Inner2; U }`, ""},
		{"the same by pointer", `type U struct{ lib.V }; type T struct { *lib.Inner2; U }`, ""},
		{"the same, generic", `type U struct{ lib.V }; type T[E any] struct { lib.Inner2; U; e E }`, ""},
		{"the same beside lib's own embed", `type T struct { lib.Inner2; lib.DV }`, ""},
		{"behind an unexported embed", `type U struct{ lib.V }; type T struct { lib.Held; U }`, ""},
		{"behind an unexported embed, beside lib's own", `type T struct { lib.Held; lib.DV }`, ""},
		{"the same one struct further down", `type U struct{ lib.V }; type S struct { lib.Inner2; U }; type T struct{ S }`, ""},
		{"beside one, and the method is on the embed", `type T struct { lib.Inner2; lib.V }`, "Sealed *Sealed"},
		{"beside one behind a struct of this package", `type U struct{ lib.V }; type S struct{ lib.Inner2 }; type T struct { S; U }`, "Sealed *Sealed"},

		{"a field, not an embed", `type T struct{ v lib.V }`, ""},
		{"no unexported method", `type T struct{ lib.Text }`, ""},
		{"another signature", `type T struct{ lib.V }; func (T) Decode() int { return 0 }`, ""},
		{"an embedded interface implements itself", `type T struct{ lib.Sealed }`, ""},
		{"an unexported field holds the interface", `type T struct{ lib.Wrap }`, "Marker *Marker"},
		{"two embeds tie for a method", `type T struct { lib.Text; lib.V }`, ""},
		{"no struct", `type T []lib.V`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkg := sealedEmbedPackage(t, "main", "package main\nimport \"lib\"\nvar _ lib.V\n"+c.source+"\nfunc main() {}\n", sealedEmbedImporter{lib, importer.Default()})
			var got []string

			for _, pair := range sealedPairsThroughEmbed(pkg.Scope().Lookup("T").Type().(*types.Named), pkg) {
				_, isPointer := pair.source.(*types.Pointer)
				got = append(got, fmt.Sprintf("%s%s", map[bool]string{true: "*"}[isPointer], pair.target.Obj().Name()))
			}

			if text := strings.Join(got, " "); text != c.want {
				t.Errorf("recorded %q, want %q", text, c.want)
			}
		})
	}
}

// TestSealedPairsOfOtherPackages: the interfaces of the packages between lib and main are recorded too, whether main imports
// them (mid) or one of its imports does (far, which mid2 imports). A package that has nothing of lib's adds none.
func TestSealedPairsOfOtherPackages(t *testing.T) {
	imports := types.Importer(sealedEmbedImporter{sealedEmbedPackage(t, "lib", sealedEmbedLib, importer.Default()), importer.Default()})

	for _, pkg := range []struct{ path, source string }{
		{"far", `package far; import "lib"; type Far interface { lib.Sealed; Far() }; type hidden interface{ lib.Sealed }`},
		{"mid2", `package mid2; import "far"; type Mid2 interface{ far.Far }; type Plain interface{ Decode() string }`},
		{"mid", `package mid; import "lib"; type Mid interface { lib.Sealed; Name() string }`},
		{"other", `package other; type Sealed interface { Decode() string; seal() string }`},
	} {
		imports = sealedEmbedImporter{sealedEmbedPackage(t, pkg.path, pkg.source, imports), imports}
	}

	for _, c := range []struct {
		name, source, want string
	}{
		{"a struct's method", `type T struct{ lib.V }; func (T) Name() string { return "" }`, "lib.Sealed *lib.Sealed mid.Mid *mid.Mid"},
		{"a pointer method beside it", `type T struct{ lib.V }; func (*T) Name() string { return "" }`, "lib.Sealed *lib.Sealed *mid.Mid"},
		{"through an import's import", `type T struct{ lib.V }; func (T) Far() {}`, "far.Far *far.Far lib.Sealed *lib.Sealed mid2.Mid2 *mid2.Mid2"},
		{"the embedded interface", `type T struct{ mid.Mid }`, ""},
		{"the embedded interface beside an own method", `type T struct{ mid.Mid }; func (T) seal() int { return 0 }`, "lib.Sealed *lib.Sealed mid.Mid *mid.Mid"},
		{"the same one struct down", `type U struct{ mid.Mid }; type T struct{ U }; func (*T) seal() string { return "" }`, "lib.Sealed *lib.Sealed mid.Mid *mid.Mid"},
		{"the same beside another embed's method", `type U struct{ mid.Mid }; type own struct{}; func (own) seal() {}; type T struct { U; own }`, "lib.Sealed *lib.Sealed mid.Mid *mid.Mid"},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkg := sealedEmbedPackage(t, "main", "package main\nimport (\"lib\"; \"mid\"; _ \"mid2\"; _ \"other\")\nvar _ lib.V\nvar _ mid.Mid\n"+c.source+"\nfunc main() {}\n", imports)
			var got []string

			for _, pair := range sealedPairsThroughEmbed(pkg.Scope().Lookup("T").Type().(*types.Named), pkg) {
				_, isPointer := pair.source.(*types.Pointer)
				got = append(got, fmt.Sprintf("%s%s", map[bool]string{true: "*"}[isPointer], pair.target))
			}

			if text := strings.Join(got, " "); text != c.want {
				t.Errorf("recorded %q, want %q", text, c.want)
			}
		})
	}
}

// TestDefinedOverStruct: only the type that is written with the fields declares them.
func TestDefinedOverStruct(t *testing.T) {
	pkg := sealedEmbedPackage(t, "main", `package main

type After Declares
type Declares struct{ X int }
type Before Declares
type Again Before
type Alone struct{ X int }
type Empty struct{}
`, importer.Default())

	for name, want := range map[string]bool{"After": true, "Declares": false, "Before": true, "Again": true, "Alone": false, "Empty": false} {
		if got := definedOverStruct(pkg.Scope().Lookup(name).Type().(*types.Named)); got != want {
			t.Errorf("definedOverStruct(%s) = %t, want %t", name, got, want)
		}
	}
}

// TestEmbeddedInterfaceMethodRecords: which of the unexported methods a type meets an interface with are recorded where an
// embedded interface has one of them, and the embeds each is reached through.
func TestEmbeddedInterfaceMethodRecords(t *testing.T) {
	lib := sealedEmbedPackage(t, "lib", sealedEmbedLib+`
type Embeds struct{ Sealed }
`, importer.Default())

	main := sealedEmbedPackage(t, "main", `package main

import "lib"

type own interface{ seal() string }

type Alone struct{ lib.Sealed }
type Rival struct{ lib.Sealed }

func (Rival) seal() string { return "" }

type OtherResult struct{ lib.Sealed }

func (*OtherResult) seal() int { return 0 }

type Below struct{ Rival }
type Over Alone
type Value struct{}

func (Value) seal() string { return "" }

type Beside struct {
	Value
	lib.Sealed
}
type Field struct {
	lib.Sealed
	seal string
}
`, sealedEmbedImporter{lib, importer.Default()})

	sealed, own := lib.Scope().Lookup("Sealed").Type(), main.Scope().Lookup("own").Type()

	for _, c := range []struct {
		source types.Object
		target types.Type
		want   string
	}{
		{main.Scope().Lookup("Alone"), sealed, ""},
		{main.Scope().Lookup("Field"), sealed, ""},
		{main.Scope().Lookup("Rival"), sealed, "Sealed"},
		{main.Scope().Lookup("Rival"), own, ""},
		{main.Scope().Lookup("OtherResult"), sealed, "Sealed"},
		{main.Scope().Lookup("Below"), sealed, "Rival.Sealed"},
		{main.Scope().Lookup("Over"), sealed, "Sealed"},
		{main.Scope().Lookup("Beside"), sealed, "Sealed"},
		{main.Scope().Lookup("Beside"), own, "Value"},
		{lib.Scope().Lookup("Embeds"), sealed, "Sealed"},
	} {
		for _, source := range []types.Type{c.source.Type(), types.NewPointer(c.source.Type())} {
			var got []string

			for _, promotion := range foreignUnexportedPromotions(source, c.target, main) {
				if reason := promotion.reason(main); reason != "" {
					t.Errorf("%s to %s is refused: %s", source, c.target, reason)
				}

				got = append(got, strings.Join(embedPathNames(source, promotion.path), "."))
			}

			if text := strings.Join(got, " "); text != c.want {
				t.Errorf("%s to %s: recorded %q, want %q", source, c.target, text, c.want)
			}
		}
	}
}
