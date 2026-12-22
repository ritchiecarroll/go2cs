// closedCarrier_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/hex"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/ritchiecarroll/hashset"
)

// TestClosedCarrierRoute pins closedCarrierRouteOf, the converter's choice of a closed adapter class for one
// instantiation of a generic type converted to a non-generic interface. The closed route is taken only when a method
// the interface requires names a type parameter of the generic definition; a promoted method among the required
// ones refuses the pair; every other row answers closedCarrierNone, which leaves the emission as it was.
func TestClosedCarrierRoute(t *testing.T) {
	const src = `package lib

type point struct{ x, y int }

type valuer interface{ val() point }
type setter interface{ set(p point) }
type sizer interface{ size() int }
type both interface {
	val() point
	size() int
}
type source[T any] interface{ val() T }

type box[T any] struct{ v T }

func (b box[T]) val() T   { return b.v }
func (b box[T]) size() int { return 1 }

type cell[T any] struct{ v T }

func (c *cell[T]) val() T  { return c.v }
func (c *cell[T]) set(v T) { c.v = v }

type pair[T, U any] struct {
	a T
	b U
}

func (p pair[T, U]) val() T { return p.a }

// outer promotes val, which names outer's own type parameter through the embedded box[T].
type outer[T any] struct {
	box[T]
	n int
}

// fixed embeds a closed box: its promoted val returns point and names no type parameter.
type fixed[T any] struct {
	box[point]
	t T
}

// mixed declares val itself and promotes size from a non-generic field.
type counter struct{}

func (counter) size() int { return 2 }

type mixed[T any] struct {
	counter
	v T
}

func (m mixed[T]) val() T { return m.v }

// plain is not generic, and embeds a closed box.
type plain struct{ box[point] }

func generic[T any](b box[T]) {}

func genericInterface[T any](s source[T]) {}

// taker's set takes S, which is []E at each instantiation and is not []E in the definition.
type settable[E any] interface{ set(s []E) }

type taker[S ~[]E, E any] struct{ s S }

func (t *taker[S, E]) set(s S) { t.s = s }

// keeper's set is written over E, so the interface re-opens to settable[E], through the slice.
type keeper[K, E any] struct{ s []E }

func (k *keeper[K, E]) set(s []E) { k.s = s }

// second's val returns its second parameter: at identical arguments the first one tried is the wrong one.
type second[K, V any] struct{ v V }

func (s second[K, V]) val() V { return s.v }

// fixedSource's interface argument is point for every instantiation, and its method names no parameter.
type fixedSource[T any] struct{ t T }

func (fixedSource[T]) val() point { return point{} }

// mapper's second interface argument is the method's own result; the first is mapper's parameter.
type mapping[T, R any] interface{ do(T) R }

type mapper[T any] struct{}

func (mapper[T]) do(T) int { return 0 }

// halfMapper takes one interface argument from itself and fixes the other where the method writes its parameter.
type halfMapper[T, R any] struct{}

func (halfMapper[T, R]) do(T) R { var r R; return r }
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "lib.go", src, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := (&types.Config{Importer: importer.Default()}).Check("lib", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	other := types.NewPackage("other", "other")
	lookup := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }

	instantiate := func(name string, args ...types.Type) types.Type {
		inst, err := types.Instantiate(nil, lookup(name), args, true)

		if err != nil {
			t.Fatalf("instantiate %s: %v", name, err)
		}

		return inst
	}

	point, integer, str := lookup("point"), types.Typ[types.Int], types.Typ[types.String]

	// box[T] over the type parameter of the generic function: an open target.
	genericParam := lookup("generic").(*types.Signature).Params().At(0).Type()

	genericSource := lookup("genericInterface").(*types.Signature).Params().At(0).Type()

	points := types.NewSlice(point)

	cases := []struct {
		name   string
		target types.Type
		iface  types.Type
		pkg    *types.Package
		want   closedCarrierRoute
	}{
		{"box[point] as valuer: a result names T", instantiate("box", point), lookup("valuer"), pkg, closedCarrierClosed},
		{"*box[point] as valuer: the pointer form", types.NewPointer(instantiate("box", point)), lookup("valuer"), pkg, closedCarrierClosed},
		{"*cell[point] as valuer: a pointer receiver", types.NewPointer(instantiate("cell", point)), lookup("valuer"), pkg, closedCarrierClosed},
		{"*cell[point] as setter: a parameter names T", types.NewPointer(instantiate("cell", point)), lookup("setter"), pkg, closedCarrierClosed},
		{"box[point] as both: one method names T, one does not", instantiate("box", point), lookup("both"), pkg, closedCarrierClosed},
		{"pair[point, int] as valuer: two type parameters", instantiate("pair", point, integer), lookup("valuer"), pkg, closedCarrierClosed},
		{"mixed[point] as both: a promoted method beside a named one", instantiate("mixed", point), lookup("both"), pkg, closedCarrierRefused},
		{"outer[point] as valuer: promoted and naming T", instantiate("outer", point), lookup("valuer"), pkg, closedCarrierRefused},
		{"box[point] as sizer (control): no method names T", instantiate("box", point), lookup("sizer"), pkg, closedCarrierNone},
		{"box[string] as sizer (control): any instantiation", instantiate("box", str), lookup("sizer"), pkg, closedCarrierNone},
		{"box[point] as source[point]: a generic interface", instantiate("box", point), instantiate("source", point), pkg, closedCarrierNone},
		{"*taker[[]point, point] as settable[point]: S where the interface writes []E", types.NewPointer(instantiate("taker", points, point)), instantiate("settable", point), pkg, closedCarrierClosed},
		{"*keeper[int, point] as settable[point] (control): re-opens to settable[E]", types.NewPointer(instantiate("keeper", integer, point)), instantiate("settable", point), pkg, closedCarrierNone},
		{"second[point, point] as source[point] (control): re-opens at the second parameter", instantiate("second", point, point), instantiate("source", point), pkg, closedCarrierNone},
		{"box[[]point] as source[[]point] (control): the argument is composite", instantiate("box", points), instantiate("source", points), pkg, closedCarrierNone},
		{"outer[point] as source[point] (control): a promoted method re-opens", instantiate("outer", point), instantiate("source", point), pkg, closedCarrierNone},
		{"fixedSource[int] as source[point] (control): no method names T", instantiate("fixedSource", integer), instantiate("source", point), pkg, closedCarrierNone},
		{"mapper[point] as mapping[point, int] (control): the fixed argument stays", instantiate("mapper", point), instantiate("mapping", point, integer), pkg, closedCarrierNone},
		{"mapper[int] as mapping[int, int]: int stands for T in one place and not in the other", instantiate("mapper", integer), instantiate("mapping", integer, integer), pkg, closedCarrierClosed},
		{"halfMapper[int, int] as mapping[int, int]: one argument at two parameters", instantiate("halfMapper", integer, integer), instantiate("mapping", integer, integer), pkg, closedCarrierClosed},
		{"halfMapper[int, string] as mapping[int, string] (control)", instantiate("halfMapper", integer, str), instantiate("mapping", integer, str), pkg, closedCarrierNone},
		{"box[point] as source[T]: an open interface", instantiate("box", point), genericSource, pkg, closedCarrierNone},
		{"fixed[int] as valuer: promoted from a closed field", instantiate("fixed", integer), lookup("valuer"), pkg, closedCarrierNone},
		{"plain as valuer: not generic", lookup("plain"), lookup("valuer"), pkg, closedCarrierNone},
		{"box[T] as valuer: an open instantiation", genericParam, lookup("valuer"), pkg, closedCarrierNone},
		{"box[point] as valuer from another package: not this package's generic", instantiate("box", point), lookup("valuer"), other, closedCarrierNone},
		{"box[point] as an interface literal: lifted, so carried like a named one", instantiate("box", point), lookup("valuer").Underlying(), pkg, closedCarrierClosed},
		{"*box[point] as an interface literal: the pointer form", types.NewPointer(instantiate("box", point)), lookup("valuer").Underlying(), pkg, closedCarrierClosed},
		{"box[point] as an interface literal (control): no method names T", instantiate("box", point), lookup("sizer").Underlying(), pkg, closedCarrierNone},
		{"point as valuer: no such method", point, lookup("valuer"), pkg, closedCarrierNone},
	}

	for _, c := range cases {
		if got := closedCarrierRouteOf(c.target, c.iface, c.pkg); got != c.want {
			t.Errorf("%s: closedCarrierRouteOf = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestClosedCarrierRecordsAreNotTrustedByAnImporter pins the other half of the marker: an importing package reads a
// declaring package's records to learn that a type implements an interface in C#, and a closed pair's type does not.
// The marked records must reach neither set, so the importer records and generates a carrier of its own. The
// unmarked forms are the positive controls.
func TestClosedCarrierRecordsAreNotTrustedByAnImporter(t *testing.T) {
	marked := []string{
		"[assembly: GoImplement<Box<Point>, Valuer>(Closed = true)]",
		"[assembly: GoImplement<Box<Point>, Valuer>(Pointer = true, Closed = true)]",
	}

	if pairs := parseExportedValueImplementLines(marked); len(pairs) != 0 {
		t.Errorf("value records read from closed-carrier lines: %v", pairs)
	}

	if pairs := parseExportedPointerImplementLines(marked); len(pairs) != 0 {
		t.Errorf("pointer records read from closed-carrier lines: %v", pairs)
	}

	if pairs := parseExportedValueImplementLines([]string{"[assembly: GoImplement<Box<Point>, Valuer>]"}); len(pairs) != 1 {
		t.Errorf("control: the unmarked value record reads as %v", pairs)
	}

	if pairs := parseExportedPointerImplementLines([]string{"[assembly: GoImplement<Box<Point>, Valuer>(Pointer = true)]"}); len(pairs) != 1 {
		t.Errorf("control: the unmarked pointer record reads as %v", pairs)
	}
}

// TestClosedAdapterOrdinals pins the numbers closed adapters take when several compose one class name: the first record
// keeps the name, each later one of the group takes the next number, a record already in the file keeps the number it
// has, and a record whose adapter is written once for every instantiation takes none.
func TestClosedAdapterOrdinals(t *testing.T) {
	const (
		pairInt      = "[assembly: GoImplement<pair<point, nint>, valuer>(Closed = true)]"
		pairString   = "[assembly: GoImplement<pair<point, @string>, valuer>(Closed = true)]"
		pairPointer  = "[assembly: GoImplement<pair<point, nint>, valuer>(Pointer = true, Closed = true)]"
		foreignInt   = "[assembly: GoImplement<lib_package.Entry<@string, nint>, lib_package.Keyed>]"
		foreignBool  = "[assembly: GoImplement<lib_package.Entry<@string, bool>, lib_package.Keyed>]"
		sharedInt    = "[assembly: GoImplement<box<nint>, sizer>(Pointer = true)]"
		sharedString = "[assembly: GoImplement<box<@string>, sizer>(Pointer = true)]"
		plain        = "[assembly: GoImplement<lib_package.Thing, valuer>]"
		sourceInt    = "[assembly: GoImplement<lib_package.Getter<slice<nint>>, lister<nint>>]"
		sourceString = "[assembly: GoImplement<lib_package.Getter<slice<@string>>, lister<@string>>]"
		oneInt       = "[assembly: GoImplement<lib_package.Thing, tagged<nint>>]"
		oneBool      = "[assembly: GoImplement<lib_package.Thing, tagged<bool>>]"
		localInt     = "[assembly: GoImplement<thing, tagged<nint>>(Pointer = true)]"
		localBool    = "[assembly: GoImplement<thing, tagged<bool>>(Pointer = true)]"
	)

	number := func(merged []string, own ...string) []string {
		lines, sites := hashset.HashSet[string]{}, map[string][]string{}

		for _, line := range append(append([]string{}, merged...), own...) {
			lines.Add(line)
		}

		for _, record := range own {
			if record != sharedInt && record != sharedString && record != plain {
				sites[record] = []string{"site " + record}
			}
		}

		sorted := lines.Keys()
		sort.Strings(sorted)
		return assignClosedAdapterOrdinals(sorted, sites, hashset.NewHashSet(merged))
	}

	cases := []struct {
		name   string
		merged []string
		own    []string
		want   []string
	}{
		{"one record", nil, []string{pairInt}, []string{pairInt}},
		{"two of one name", nil, []string{pairInt, pairString}, []string{pairString, withClosedAdapterOrdinal(pairInt, 2)}},
		{"the pointer form is another name", nil, []string{pairInt, pairPointer}, []string{pairInt, pairPointer}},
		{"foreign, with no arguments", nil, []string{foreignInt, foreignBool, plain},
			[]string{foreignBool, "[assembly: GoImplement<lib_package.Entry<@string, nint>, lib_package.Keyed>(Ordinal = 2)]", plain}},
		{"an interface source", nil, []string{sourceInt, sourceString}, []string{sourceString, withClosedAdapterOrdinal(sourceInt, 2)}},
		{"one type, two interfaces of one definition", nil, []string{oneInt, oneBool}, []string{oneBool, withClosedAdapterOrdinal(oneInt, 2)}},
		{"the same, in a merged file", []string{oneInt}, []string{oneBool}, []string{withClosedAdapterOrdinal(oneBool, 2), oneInt}},
		{"the package's own type by pointer", []string{localInt}, []string{localBool}, []string{withClosedAdapterOrdinal(localBool, 2), localInt}},
		{"one shared adapter", nil, []string{sharedInt, sharedString}, []string{sharedString, sharedInt}},
		{"a merged record keeps the bare name", []string{pairInt}, []string{pairString}, []string{withClosedAdapterOrdinal(pairString, 2), pairInt}},
		{"a merged record written again", []string{pairInt}, []string{pairInt, pairString}, []string{withClosedAdapterOrdinal(pairString, 2), pairInt}},
		{"a merged number written again", []string{pairString, withClosedAdapterOrdinal(pairInt, 2)}, []string{pairInt}, []string{pairString, withClosedAdapterOrdinal(pairInt, 2)}},
	}

	for _, c := range cases {
		if got := number(c.merged, c.own...); !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}

	for _, record := range []string{pairInt, pairPointer, foreignInt, oneInt, localInt} {
		if got, ordinal := splitClosedAdapterOrdinal(withClosedAdapterOrdinal(record, 12)); got != record || ordinal != 12 {
			t.Errorf("split of %q numbered 12 = %q, %d", record, got, ordinal)
		}
	}

	// The site of a numbered record writes the number after the name, and the first one writes nothing.
	number(nil, pairInt, pairString)
	marker := func(record string) string {
		return closedAdapterMarkerPrefix + hex.EncodeToString([]byte("site "+record)) + closedAdapterMarkerSuffix
	}

	file := filepath.Join(t.TempDir(), "main.cs")

	if err := os.WriteFile(file, []byte("new pairᴠvaluer"+marker(pairInt)+"(a), new pairᴠvaluer"+marker(pairString)+"(b)"), 0644); err != nil {
		t.Fatal(err)
	}

	resolveClosedAdapterMarkers([]string{file})
	content, err := os.ReadFile(file)

	if want := "new pairᴠvaluerᴛ2(a), new pairᴠvaluer(b)"; err != nil || string(content) != want {
		t.Errorf("resolved sites = %q (%v), want %q", content, err, want)
	}
}

// TestClosedCarrierBareName pins the name an adapter class is composed from.
func TestClosedCarrierBareName(t *testing.T) {
	for typeName, want := range map[string]string{
		"box<point>": "box",
		"boxlib_package.Box<boxlib_package.Point>": "boxlib_package.Box",
		"pair<point, map<@string, nint>>":          "pair",
		"point":                                    "point",
	} {
		if got := closedCarrierBareName(typeName); got != want {
			t.Errorf("closedCarrierBareName(%q) = %q, want %q", typeName, got, want)
		}
	}
}
