// shapeWitness_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"fmt"
	"go/build"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// One declaration per selection rule of shapeWitness.go, each marked with what the narrow selection must decide.
const shapeWitnessSelectionFixture = `package sw

import "fmt"

type Script interface {
	FileName() string
	Text() string
}

type lesser[T any] interface{ Less(T) bool }

type treeLike[T any] interface{ Children() []T }

type owned[T owned[T]] interface{ Owner() *owner[T] }

type owner[T owned[T]] struct{ size int }

type file struct{ name string }

func (f *file) FileName() string { return f.name }
func (f *file) Text() string     { return f.name }

type mem struct{}

func (mem) FileName() string { return "m" }
func (mem) Text() string     { return "m" }

type Span[T Script] struct{ S T } // SELECTED type

type Index[T Script] struct{ all []T } // SELECTED carrier

func (x *Index[T]) First() string { return x.all[0].Text() }

var _ Index[*file]

type ( // SELECTED group
	GIndex[T Script]  struct{ all []T }
	GHolder[T Script] struct{ idx GIndex[T] }
)

var _ GHolder[*file]

func Spans[T Script](s T) []Span[T] { return nil } // SELECTED result

func forward[T Script](s T) any { return Spans(s) } // SELECTED closure

var _ = forward(&file{})

func Plain[T Script](s T) string { return s.Text() } // NOT plain parameter

func Reversed[T Script](xs []T) { xs[0], xs[1] = xs[1], xs[0]; xs[0].Text() } // SELECTED written []T parameter

func ReadSlice[T Script](xs []T) string { return xs[0].Text() } // SELECTED []T parameter

func Sorted[T lesser[T]](xs []T) []T { xs[0].Less(xs[0]); return xs } // SELECTED self-referential, []T handed back

func SelfPlain[T lesser[T]](x, y T) T { if x.Less(y) { return x }; return y } // SELECTED self-referential, exported

func selfPlain[T lesser[T]](x, y T) T { if x.Less(y) { return x }; return y } // NOT self-referential, unexported, T by itself

type rank struct{ n int }

func (r *rank) Less(o *rank) bool { return r.n < o.n }

var _ = selfPlain(&rank{}, &rank{})

type SelfFunc[T lesser[T]] struct{ make func() T } // NOT self-referential, T only behind a func

type SelfField[T lesser[T]] struct{ v T } // SELECTED self-referential, a field holds T

func SelfChildren[T treeLike[T]](x T) int { return len(x.Children()) } // SELECTED self-referential, a method hands out []T

func SelfOwner[T owned[T]](xs []T) []T { return xs } // NOT a method names a type constrained the same way

func ViaInline[T interface{ Text() string }](s T) []T { s.Text(); return nil } // SELECTED constraint written in place

func ViaInlineSelf[T interface{ Less(T) bool }](s T) []T { s.Less(s); return nil } // SELECTED self-referential, in place

type cell[T any] struct{ v T }

func (c *cell[T]) FileName() string { return "c" }
func (c *cell[T]) Text() string     { return "c" }

func overCell[T any](v T) Index[*cell[T]] { return Index[*cell[T]]{} } // NOT the pointer has a witness of its own

func ViaForeign[T fmt.Stringer](s T) []T { s.String(); return nil } // SELECTED exported, foreign constraint

func viaForeign[T fmt.Stringer](s T) []T { s.String(); return nil } // NOT foreign constraint, unexported and never instantiated

func viaForeignPointer[T fmt.Stringer](s T) []T { s.String(); return nil } // SELECTED foreign constraint, a pointer instantiation

type label struct{}

func (l *label) String() string { return "l" }

var _ = viaForeignPointer(&label{})

func onlyValue[T Script](s T) []T { s.Text(); return nil } // NOT only a nominal instantiation

var _ = onlyValue(mem{})

func ExportedNominal[T Script](s T) []T { s.Text(); return nil } // SELECTED exported, used only nominally

var _ = ExportedNominal(mem{})

func keptByPointer[T Script](s T) []T { s.Text(); helperText(s); idOf(s); return nil } // SELECTED pointer instantiation

func helperText[T Script](s T) string { return s.Text() } // SELECTED downward

func idOf[T Script](s T) T { return s } // NOT elided clause

var _ = keptByPointer(&file{})

type stringerHolder[S fmt.Stringer] struct{ s S } // SELECTED downward, a type under another package's interface

func (h stringerHolder[S]) Label() string { return h.s.String() }

type Outer[S fmt.Stringer] struct{ stringerHolder[S] } // SELECTED exported, forwarding into it
`

// One site per GO2CS2013 refusal stage 1 had, each on its own marked line, all served since, and none refused.
const shapeWitnessRefusalFixture = `package swr

import (
	"fmt"
	"strings"
)

type writer interface{ WriteString(string) (int, error) }

func collect[T writer](x T) []T { x.WriteString("x"); return []T{x} }

func foreignPair() []*strings.Builder { return collect(&strings.Builder{}) } // FOREIGN-ALLOWED an exported type it can name

type Named interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func values[T Named](xs []T) ([]T, []func() string) {
	var out []func() string
	for _, x := range xs {
		out = append(out, x.Name) // CONVERTS method-value
	}
	return xs, out
}

var _, _ = values([]*item{})

func boxed[T Named](x T) ([]T, Named) {
	var n Named = x // CONVERTS to-interface
	return []T{x}, n
}

var _, _ = boxed(&item{})

func allowed[T Named](x T) []T { x.Name(); return []T{x} }

var _ = allowed(&item{}) // ALLOWED

type stringish interface{ String() string }

type tag struct{ s string }

func (t *tag) String() string { return t.s }

func ext[U interface{ String() string }](u U) string { return u.String() }

func stringer[U fmt.Stringer](u U) string { return u.String() }

func labels[T stringish](x T) []T {
	_ = x.String()
	_ = ext(x)      // CONVERTS onward
	_ = stringer(x) // CONVERTS other-witness
	return []T{x}
}

var _ = labels(&tag{})

type Box[T Named] struct{ v T }

func (b Box[T]) Get() Named { return b.v } // CONVERTS non-carrier

var _ Box[*item]

func closure[T Named](x T) []T {
	x.Name()
	go func() {
		var n Named = x // CONVERTS funclit
		_ = n
	}()
	return []T{x}
}

var _ = closure(&item{})

func positions[T Named](x T, ch chan Named) []T {
	x.Name()
	_ = []Named{x} // CONVERTS composite
	ch <- x        // CONVERTS send
	return []T{x}
}

var _ = positions(&item{}, nil)
`

func loadShapeWitnessFixture(t *testing.T, module, fixture string) *packages.Package {
	t.Helper()

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":       "module example/" + module + "\n\ngo 1.26\n",
		module + ".go": fixture,
	})

	t.Cleanup(resetShapeWitnessState)

	return loadProductionForDir(t, dir)
}

// shapeWitnessFixtureLine is the 1-based line of fixture holding marker.
func shapeWitnessFixtureLine(t *testing.T, fixture, marker string) int {
	t.Helper()

	for i, line := range strings.Split(fixture, "\n") {
		if strings.Contains(line, marker) {
			return i + 1
		}
	}

	t.Fatalf("fixture has no line with %q", marker)
	return 0
}

// TestShapeWitnessRenamedReceiverTypeParams: a method that names its receiver's type parameters otherwise than the type does
// (`func (l *List[W]) First() W` of `type List[V Adder[V]]`) forwards into Adder[W], which is List's own Adder[V] and no
// second family. Taken for one, it declared a witness parameter over the method's name for the type parameter (CS0246).
func TestShapeWitnessRenamedReceiverTypeParams(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swr", `package swr

type Adder[T any] interface{ Add(T) T }

type cell struct{ n int }

func (c *cell) Add(d *cell) *cell { return &cell{c.n + d.n} }

func sum[T Adder[T]](a, b T) T { return a.Add(b) }

type List[V Adder[V]] struct{ v []V }

func (l *List[V]) Put(x V)  { l.v = append(l.v, sum(x, x)) }
func (l *List[W]) First() W { return sum(l.v[0], l.v[0]) }

type Keyed[K comparable, V Adder[V]] struct {
	k K
	l List[V]
}

func (t *Keyed[X, Y]) Put(x X, y Y) Y { t.l.Put(y); return sum(t.l.First(), y) }

var _ = Keyed[int, *cell]{}
`)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	for _, name := range []string{"List", "Keyed"} {
		decl := shapeWitnessDecls[pkg.Types.Scope().Lookup(name)]

		if decl == nil || !decl.carrier || len(decl.extras) != 0 {
			t.Errorf("%s: want a carrier with its own family alone, got %+v", name, decl)
		}
	}
}

// TestShapeWitnessInterfaceKeepsItsClause: an exported function that hands T to a generic interface with a constraint of its
// own (`func Arg[W wrap[T], T Word]` over `type wrap[T Value] interface{ … }`, the standard library's
// internal/runtime/gc/internal/gen) takes a witness for W alone. An interface's C# clause stays, so a witness for T refused
// the package.
func TestShapeWitnessInterfaceKeepsItsClause(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swi", `package swi

type Value interface{ Kind() string }

type Word interface {
	Value
	Bits() int
}

type wrap[T Value] interface {
	Value
	Wrap(n int) T
}

type W64 struct{ n int }

func (W64) Kind() string    { return "w64" }
func (w W64) Bits() int     { return w.n }
func (W64) Wrap(n int) W64  { return W64{n} }

func Arg[W wrap[T], T Word](n int) T {
	var x W
	return x.Wrap(n + x.Wrap(n).Bits())
}

var _ = Arg[W64](1)
`)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	if decl := shapeWitnessDecls[pkg.Types.Scope().Lookup("Arg")]; decl == nil || decl.tps[0] == nil || decl.tps[1] != nil {
		t.Errorf("Arg: want a witness for W alone, got %+v", decl)
	}
}

// TestShapeWitnessStandardLibraryKeepsItsSignature: an exported function over a func that returns T takes the witness in a
// module and not in the standard library, whose packages are published (crypto/hkdf's Extract).
func TestShapeWitnessStandardLibraryKeepsItsSignature(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "sws", `package sws

type Hash interface{ Size() int }

func Extract[H Hash](h func() H) int { return h().Size() }
`)

	extract := pkg.Types.Scope().Lookup("Extract")

	if decl := computeShapeWitnessSelectionFiles(pkg, nil)[extract]; decl == nil || decl.tps[0] == nil {
		t.Errorf("in a module: want a witness for H, got %+v", decl)
	}

	pkg.Dir = filepath.Join(build.Default.GOROOT, "src", "sws")

	if decl := computeShapeWitnessSelectionFiles(pkg, nil)[extract]; decl != nil {
		t.Errorf("in the standard library: want none, got %+v", decl)
	}
}

// TestShapeWitnessSelection: the narrow selection takes exactly the SELECTED declarations -- an aliasing result, a
// generic named type, the closure's forwarder, an unexported declaration a pointer instantiates, a helper a selected body
// hands its T to (DOWNWARD), a self-referential constraint, named or in place, where a value of T is held in storage the
// proxy would replace, an EXPORTED declaration selected from its own source whatever instantiates it (COORD's
// ruling (b)), a foreign constraint and one written in place included, and a []T parameter --
// and none of the NOT ones: a plain parameter, a
// self-referential constraint over a T that is only passed and returned, or whose method names a type constrained the
// same way (each EXPORTED, so the declaration-intrinsic keep holds it and only its own rule can exclude it), a function whose T sits inside a pointer that has a witness of its own (`Index[*cell[T]]`),
// an unexported declaration of either constraint instantiated only nominally, a helper whose clause is
// elided (its T binds the box as it is). Each NOT line is a red arm of its own (safety floor 13): loosen its rule and its name joins the set.
func TestShapeWitnessSelection(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "sw", shapeWitnessSelectionFixture)
	selection := computeShapeWitnessSelection(pkg)

	var got []string

	for object, decl := range selection {
		got = append(got, fmt.Sprintf("%s carrier=%v", object.Name(), decl.carrier))
	}

	sort.Strings(got)

	want := []string{"ExportedNominal carrier=true", "GHolder carrier=false", "GIndex carrier=false", "Index carrier=true", "Outer carrier=true", "ReadSlice carrier=true", "Reversed carrier=true", "SelfChildren carrier=true", "SelfField carrier=false", "SelfPlain carrier=true", "Sorted carrier=true", "Span carrier=false", "Spans carrier=true",
		"ViaForeign carrier=true", "ViaInline carrier=true", "ViaInlineSelf carrier=true", "forward carrier=true", "helperText carrier=true", "keptByPointer carrier=true", "stringerHolder carrier=true", "viaForeignPointer carrier=true"}

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("selected %v\nwant     %v", got, want)
	}
}

// TestShapeWitnessForeignKeptClauseConverts: a witnessed T handed to ANOTHER package's generic that keeps its C# clause
// (a plain parameter, which that package's own conversion does not select) is called with the constraint's interface
// (foreignValuePositionsIn). One whose signature holds T inside a func type, where no value converts, takes a witness in
// its own package. Neither is refused.
func TestShapeWitnessForeignKeptClauseConverts(t *testing.T) {
	const fixture = `package swk

import "example/swk/lib"

type tag struct{ s string }

func (t *tag) String() string { return t.s }

func Labels[T lib.Stringish](x T) []T {
	_ = x.String()
	_ = lib.Ext(x)
	lib.Each(x, func(T) {})
	return []T{x}
}

var _ = Labels(&tag{})
`

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/swk\n\ngo 1.23\n",
		"swk.go": fixture,
		"lib/lib.go": "package lib\n\ntype Stringish interface{ String() string }\n\nfunc Ext[U Stringish](u U) string { return u.String() }\n\n" +
			"func Each[U Stringish](u U, f func(U)) { _ = u.String(); f(u) }\n",
	})

	t.Cleanup(resetShapeWitnessState)
	pkg := loadProductionForDir(t, dir)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	lib := shapeWitnessForeignLoad(pkg.Imports["example/swk/lib"].Types)

	for name, want := range map[string]bool{"Ext": false, "Each": true} {
		if got := lib.selection[pkg.Imports["example/swk/lib"].Types.Scope().Lookup(name)] != nil; got != want {
			t.Errorf("lib.%s takes a witness: %v, want %v", name, got, want)
		}
	}
}

// TestShapeWitnessSitesAreNotRefused: each site stage 1 refused (GO2CS2013) converts: a witnessed value converted to an
// interface, at every position, takes the dynamic conversion, and T handed to a callee whose constraint its own neither is
// nor embeds nor reaches through a bridge (labels to stringer's fmt.Stringer) takes the callee's witness as one more
// parameter.
func TestShapeWitnessSitesAreNotRefused(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swr", shapeWitnessRefusalFixture)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Errorf("refused %d site(s); every one converts:\n%s", len(refusal.sites), refusal.Error())
	}

	labels := shapeWitnessDecls[pkg.Types.Scope().Lookup("labels")]

	if labels == nil || len(labels.extras[0]) != 1 || labels.extras[0][0].constraint.Obj().Name() != "Stringer" {
		t.Errorf("labels: want one extra witness family, fmt.Stringer, got %+v", labels)
	}
}

// TestShapeWitnessTypeTakesItsOwnConstraint: a function under one constraint that names a generic type under another
// takes that type's own witness (shapeWitnessComputeNamed), whether its constraint embeds the type's, spells its
// methods in place beside another, or reaches the type through another function or an alias; one that only calls T's methods
// takes none, and neither does one with an equal constraint in place, which has the type's lift. Holder's witness in Hold's
// result was Hold's own, a second C# type for Go's one: a type assertion to it was false. An unexported constraint a public
// declaration comes to name is public (CS0703).
func TestShapeWitnessTypeTakesItsOwnConstraint(t *testing.T) {
	t.Cleanup(func() { packagePublicizedTypes, packagePublicizedLiftedTypes = nil, nil })

	pkg := loadShapeWitnessFixture(t, "swo", `package swo

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type narrow interface{ Size() int }

type Holder[S Labeler] struct{ s []S }

func (h *Holder[S]) First() string { return h.s[0].Label() }

func Hold[S Both](s ...S) *Holder[S] { return &Holder[S]{s: s} }

func Rehold[S Both](s ...S) any { return Hold(s...) }

func Exact[S Labeler](s ...S) *Holder[S] { return &Holder[S]{s: s} }

type Alias[S Labeler] = map[string]Holder[S]

func ViaAlias[S Both](s ...S) any { return Alias[S]{"k": {s: s}} }

type InPlace[S interface{ Label() string }] struct{ s []S }

func (p *InPlace[S]) First() string { return p.s[0].Label() }

func NewInPlace[S interface{ Label() string }](s ...S) *InPlace[S] { return &InPlace[S]{s: s} }

func NewSized[S interface {
	Label() string
	Size() int
}](s ...S) *InPlace[S] {
	return &InPlace[S]{s: s}
}

func label[S Labeler](s []S) string { return s[0].Label() }

func Calls[S Both](s ...S) (string, []S) { return label(s), s }

type pile[S narrow] struct{ s []S }

func (p pile[S]) total() int { return p.s[0].Size() }

func Total[S Both](s ...S) int { return pile[S]{s}.total() }
`)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	got := map[string]string{}

	for object, decl := range shapeWitnessDecls {
		for _, extra := range decl.extras[0] {
			got[object.Name()] += extra.constraint.Obj().Name()
		}
	}

	if want := map[string]string{"Hold": "Labeler", "Rehold": "Labeler", "ViaAlias": "Labeler", "NewSized": "InPlace_S", "Total": "narrow"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("extra witness families %v, want %v", got, want)
	}

	collectPublicizedTypes(pkg.Types, pkg.Fset)

	if narrow := pkg.Types.Scope().Lookup("narrow"); !packagePublicizedTypes[narrow] {
		t.Error("narrow is internal, and the public Total names its witness")
	}
}

// TestShapeWitnessLiftsNonSelfRefusals: through the pipeline (the selection installed first, as processConversion does),
// the GO2CS2005 shapes the witness carries -- a generic NAMED type over a pointer, a map[string]O parameter, a []O
// result, a zero O used as a receiver or an interface -- are no longer refused, and every shape it does not select still
// is. Remove the shapeWitnessed check in refuseNonSelfConstraintProxies and the first five come back.
func TestShapeWitnessLiftsNonSelfRefusals(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/nsr\n\ngo 1.23\n",
		"nsr.go": nonSelfRefusalFixture,
	})

	pkg := loadProductionForDir(t, dir)

	t.Cleanup(resetShapeWitnessState)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("the class-B fixture holds no stage-1 limit, got:\n%v", refusal.Error())
	}

	refused := map[int]bool{}

	if refusal := refuseNonSelfConstraintProxies(pkg); refusal != nil {
		for _, site := range refusal.sites {
			refused[site.position.Line] = true
		}
	}

	for _, marker := range []string{"REFUSED named", "REFUSED aliasing", "REFUSED aliasing-result", "REFUSED zero-call", "REFUSED zero-any", "REFUSED sibling", "REFUSED onward-any"} {
		if line := nonSelfFixtureLine(t, marker); refused[line] {
			t.Errorf("line %d (%s) is still refused; the shape witness carries it", line, marker)
		}
	}

	for _, marker := range []string{"REFUSED union", "REFUSED onward"} {
		if line := nonSelfFixtureLine(t, marker); !refused[line] {
			t.Errorf("line %d (%s) is no longer refused; the shape witness does not select it", line, marker)
		}
	}
}

// Package a witnesses Set (its own pointer instantiation, which emits the pair for *Item); the importing package
// names it with a witness, through an instantiation of a.Set and through a carrier value no identifier instantiates.
const shapeWitnessForeignA = `package a

type Elem interface{ Name() string }

type Item struct{ n string }

func (i *Item) Name() string { return i.n }

type Set[T Elem] struct{ all []T }

func (s *Set[T]) First() string { return s.all[0].Name() }

var _ Set[*Item]

func Default() Set[*Item] { return Set[*Item]{} }

// Tag is a value of a's own: a names it with its generic witness, so an importer must too.
type Tag string

func (Tag) Name() string { return "" }

// Hold is a's carrier under a GENERIC constraint.
type Getter[U any] interface{ Get() U }

type Hold[T Getter[U], U any] struct{ v T }

func (h Hold[T, U]) Got() U { return h.v.Get() }

type Num int

func (n Num) Get() int { return int(n) }

// Marked's constraint names its own parameter in no method, so a value's methods settle no instantiation of it.
type Marker[U any] interface{ Name() string }

type Marked[T Marker[U], U any] struct{ v T }

// Box's method settles Getter at its own parameter, and Listed's at a slice of it, which no one record states.
type Box[U any] struct{ v U }

func (b Box[U]) Get() U { return b.v }

type Listed[U any] struct{ v []U }

func (l Listed[U]) Get() []U { return l.v }

func Zero[T Getter[U], U any]() U { var z T; return z.Get() }

func (m Marked[T, U]) Got() string { return m.v.Name() }

type Deep struct{ Mid }
type Mid struct{ Elem }
type Linked struct{ *Item }
`

const shapeWitnessForeignRoot = `package swf

import "example/swf/a"

type mine struct{}

func (*mine) Name() string { return "" }

type val struct{}

func (val) Name() string { return "" }

var _ a.Set[*mine] // ALLOWED foreign-dyn

var d = a.Default() // ALLOWED foreign-pair

var _ a.Set[val] // ALLOWED foreign-value

type gval[T any] struct{}

func (gval[T]) Name() string { return "" }

var _ a.Set[gval[int]] // ALLOWED foreign-generic-value

type gitem[T any] struct{ a.Item }

var _ a.Set[*gitem[int]] // ALLOWED foreign-generic-promoted

// Item has Name one level down, and an interface behind a's Deep has it further down.
type grival[T any] struct {
	a.Item
	a.Deep
}

var _ a.Set[*grival[int]] // REFUSED foreign-generic-hidden-rival

// The value has Item's pointer method through the pointer in a's Linked; the pointer to it has it too.
type glinked[T any] struct{ a.Linked }

var _ a.Set[glinked[int]] // REFUSED foreign-generic-through-pointer

var _ a.Set[*glinked[int]] // ALLOWED foreign-generic-through-pointer-box

type gmine[T any] struct{ mine }

var _ a.Set[*gmine[int]] // ALLOWED foreign-generic-own-promoted

type fn func() string

func (fn) Name() string { return "" }

var _ a.Set[fn] // REFUSED foreign-func-value

var _ a.Set[a.Tag] // ALLOWED home-value

var _ a.Hold[a.Num, int] // ALLOWED home-value-generic

var _ a.Marked[a.Tag, int] // ALLOWED home-value-unsettled

var _ a.Hold[a.Box[int], int] // ALLOWED home-generic-value

var _ a.Hold[a.Listed[int], []int] // ALLOWED home-generic-unsettled

var _ = a.Zero[a.Listed[int]]() // ALLOWED home-generic-unsettled-call

type num int

func (n num) Get() int { return int(n) }

var _ a.Hold[num, int] // ALLOWED generic-foreign-value

// Cache holds a's carrier over its own T: it carries a witness of its own, kept with a's carrier.
type Cache[T a.Elem] struct{ s a.Set[T] } // ALLOWED open-t

func (c *Cache[T]) First() string { return c.s.First() }

var _ Cache[val] // ALLOWED open-t-value
`

// TestShapeWitnessForeignInstantiations: another package's kept declaration is instantiated with the witness that
// package's own source names for the pair (COORD's ruling (b)): its pair witness where its instantiations emit one, its
// dynamic witness otherwise, and a declaration of this package forwarding its own T into it carries a witness of its
// own. A value argument takes that package's dynamic witness too, which binds the value's own methods, under a generic
// constraint as well, a generic value type included; a func type, which C# declares as a delegate with no generated
// method set for the witness to bind, stays refused. A generic type with a constraint's method promoted from an embed of a's
// takes it too, but where its generated method set does not hold the method: beside an interface behind an embed of a's, and
// for a value through a pointer in one. A value declared in the witness home takes the
// home's generic witness, the one the home names for it; under a generic constraint the home records the one
// instantiation the value's methods settle, and a value whose methods settle none takes the dynamic witness, which the
// home's own types name for it too (row GenericValueHomeWitness).
func TestShapeWitnessForeignInstantiations(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/swf\n\ngo 1.23\n",
		"swf.go": shapeWitnessForeignRoot,
		"a/a.go": shapeWitnessForeignA,
	})

	t.Cleanup(resetShapeWitnessState)
	t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

	pkg := loadProductionForDir(t, dir)
	refusal := prepareShapeWitness(pkg)
	got := map[int]string{}

	if refusal != nil {
		for _, site := range refusal.sites {
			got[site.position.Line] += site.text + "\n"
		}
	}

	for marker, reason := range map[string]string{
		"REFUSED foreign-generic-hidden-rival":    "the generic type grival has the method Name only from an embed of package example/swf/a",
		"REFUSED foreign-generic-through-pointer": "the generic type glinked has the method Name only from an embed of package example/swf/a",
		"REFUSED foreign-func-value":              "is a func type",
	} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker); !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}
	}

	for _, marker := range []string{"ALLOWED foreign-dyn", "ALLOWED foreign-pair", "ALLOWED foreign-value", "ALLOWED foreign-generic-value", "ALLOWED foreign-generic-own-promoted", "ALLOWED foreign-generic-promoted", "ALLOWED foreign-generic-through-pointer-box", "ALLOWED home-generic-value", "ALLOWED home-value-unsettled", "ALLOWED home-generic-unsettled", "ALLOWED home-generic-unsettled-call", "ALLOWED open-t", "ALLOWED open-t-value", "ALLOWED home-value", "ALLOWED home-value-generic", "ALLOWED generic-foreign-value"} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker); got[line] != "" {
			t.Errorf("line %d (%s): want no refusal, got %q", line, marker, got[line])
		}
	}

	cache, ok := pkg.Types.Scope().Lookup("Cache").(*types.TypeName)

	if decl := shapeWitnessDecls[cache]; !ok || decl == nil || !decl.carrier || decl.tps[0] == nil {
		t.Errorf("Cache forwards its own T into a's kept carrier Set and must carry a witness of its own; got %+v", decl)
	}

	a := pkg.Imports["example/swf/a"].Types
	foreign := shapeWitnessForeignLoad(a)
	elem, item := a.Scope().Lookup("Elem"), a.Scope().Lookup("Item")

	if !foreign.interfaces[elem] {
		t.Error("package a keeps its exported carrier Set under Elem, so it publishes Elem's witnesses with a dynamic one")
	}

	if !foreign.pairs[shapeWitnessForeignPair{elem: item, iface: elem}] || len(foreign.pairs) != 1 {
		t.Errorf("package a emits exactly the pair for its own *Item under Elem; got %v", foreign.pairs)
	}
}

const shapeWitnessErrorRoot = `package swe

import "example/swe/a"

type failure struct{ s string }

func (f *failure) Error() string { return f.s }

type code int

func (code) Error() string { return "" }

var _ a.Box[*failure]

var _ a.Box[*a.Failed]

var _ a.Box[code]

var _ = a.Zero[*failure]()

type Cache[E error] struct{ b a.Box[E] }

func (c *Cache[E]) Text() string { return c.b.Text() }

var _ Cache[*failure]
`

const shapeWitnessErrorLib = `package a

type Failed struct{ n int }

func (f *Failed) Error() string { return "" }

type Box[E error] struct{ err E }

func (b *Box[E]) Text() string { return b.err.Error() }

var _ Box[*Failed]

func Zero[E error]() string { var e E; return e.Error() }
`

// TestShapeWitnessPredeclaredError: a generic under Go's own `error` takes the witness as one under a named interface
// does. No package declares error, so each package declares the witnesses for its own generics, and an importer names
// the ones of the package that declares the generic.
func TestShapeWitnessPredeclaredError(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/swe\n\ngo 1.23\n",
		"swe.go": shapeWitnessErrorRoot,
		"a/a.go": shapeWitnessErrorLib,
	})

	t.Cleanup(resetShapeWitnessState)
	t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

	pkg := loadProductionForDir(t, dir)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Errorf("want no refusal under the constraint error, got %+v", refusal.sites)
	}

	cache, ok := pkg.Types.Scope().Lookup("Cache").(*types.TypeName)

	if decl := shapeWitnessDecls[cache]; !ok || decl == nil || !decl.carrier || decl.tps[0] == nil {
		t.Errorf("Cache hands its own E to a's Box and must carry a witness of its own; got %+v", decl)
	}

	a := pkg.Imports["example/swe/a"].Types
	foreign := shapeWitnessForeignLoad(a)
	predeclared, failed := types.Universe.Lookup("error"), a.Scope().Lookup("Failed")

	if !foreign.interfaces[predeclared] {
		t.Error("package a keeps its exported generics Box and Zero under error, so it publishes error's witnesses")
	}

	if !foreign.pairs[shapeWitnessForeignPair{elem: failed, iface: predeclared}] || len(foreign.pairs) != 1 {
		t.Errorf("package a emits exactly the pair for its own *Failed under error; got %v", foreign.pairs)
	}
}

// The pair's home when the element is another package's (client-go's tools/cache over *metav1.ObjectMeta): this package
// names an exported foreign E, so it mints the pair; an unexported one it cannot name, and a second package of the same
// name declaring the same type name would share the pair, so both stay refused. Wrapped holds a carrier over its own T
// and is instantiated only with a value: it is kept because the carrier is (carrier propagation).
const shapeWitnessForeignPointerRoot = `package fph

import (
	"example/fph/dep"
	dep2 "example/fph/other"
)

type Named interface{ Name() string }

func collect[T Named](x T) []T { x.Name(); return []T{x} }

var _ = collect(&dep.Meta{}) // ALLOWED foreign-exported

var _ = collect(dep.Hidden()) // REFUSED foreign-unexported

var _ = collect(&dep2.Meta{}) // another package named dep: the import paths tell the pairs apart

type Deleted[T Named] struct{ Obj T }

func (d Deleted[T]) Name() string { return d.Obj.Name() }

type Handler[T Named] interface {
	On(x T)
	Gone(d Deleted[T])
}

type Funcs[T Named] struct{ F func(x T) }

func (f Funcs[T]) On(x T) { f.F(x) }

func (f Funcs[T]) Gone(d Deleted[T]) { f.F(d.Obj) }

var _ Handler[*dep.Meta] = Funcs[*dep.Meta]{}

type Wrapped[T Named] struct{ Inner Handler[T] } // ALLOWED carrier-propagation

func (w Wrapped[T]) Add(x T) {
	w.Inner.On(x)
	w.Inner.Gone(Deleted[T]{Obj: x})
}

type val struct{}

func (val) Name() string { return "v" }

var _ = Wrapped[val]{Inner: Funcs[val]{F: func(val) {}}}
`

const shapeWitnessForeignPointerDep = `package dep

type Meta struct{ N string }

func (m *Meta) Name() string { return m.N }

type hidden struct{}

func (*hidden) Name() string { return "h" }

func Hidden() *hidden { return &hidden{} }
`

const shapeWitnessForeignPointerOther = `package dep

type Meta struct{}

func (*Meta) Name() string { return "o" }
`

const shapeWitnessAliasedValueRoot = `package root

import "example/av/dep"

func Exposed(f *dep.StringFlag) string { return f.Show() }

func Nested(f *dep.SliceFlag) string { return f.Show() }

func Hidden() string {
	f := dep.Hide() // REFUSED no-alias
	return f.Show()
}
`

const shapeWitnessAliasedValueDep = `package dep

type Creator[T any] interface{ Text(T) string }

type FlagBase[T any, VC Creator[T]] struct {
	Value   T
	creator VC
}

func (f *FlagBase[T, VC]) Show() string { return f.creator.Text(f.Value) }

type StringFlag = FlagBase[string, stringValue]

type SliceFlag = FlagBase[[]int, SliceBase[int, intValue[int]]]

type stringValue struct{ trim bool }

func (stringValue) Text(s string) string { return s }

type intValue[T int | int8] struct{ base T }

func (intValue[T]) Text(v T) string { return "int" }

type SliceBase[T any, VC Creator[T]] struct{ elem VC }

func (s SliceBase[T, VC]) Text(v []T) string { return s.elem.Text(v[0]) }

type other struct{ n int }

func (other) Text(s string) string { return s }

type hiddenFlag = FlagBase[string, other]

func Hide() *hiddenFlag { return &hiddenFlag{} }
`

// TestShapeWitnessAliasedForeignValue: an importer names an unexported type of another package as a witness's value where
// an exported alias of that package names it, which makes it public there (urfave/cli v3's StringFlag). One that no
// exported alias names stays refused.
func TestShapeWitnessAliasedForeignValue(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/av\n\ngo 1.23\n",
		"av.go":      shapeWitnessAliasedValueRoot,
		"dep/dep.go": shapeWitnessAliasedValueDep,
	})

	t.Cleanup(resetShapeWitnessState)

	refusal := prepareShapeWitness(loadProductionForDir(t, dir))

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds a value type that no exported alias names")
	}

	hidden := shapeWitnessFixtureLine(t, shapeWitnessAliasedValueRoot, "REFUSED no-alias")

	for _, site := range refusal.sites {
		if site.position.Line != hidden && site.position.Line != hidden+1 || !strings.Contains(site.text, "dep.other") {
			t.Errorf("unexpected refusal at line %d: %s", site.position.Line, site.text)
		}
	}
}

// TestShapeWitnessForeignPointerHome: a pointer to an exported type of an imported package is witnessed in this package,
// under a pair name that carries the element's package, by its import path where two imported packages of one name declare
// the type; an unexported element is refused on its own line; and a generic type holding a kept carrier over its own T is selected rather than refused for having no
// witness in scope. At d9b1b9f4d5 every collect line and the Wrapped line are refused.
func TestShapeWitnessForeignPointerHome(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":         "module example/fph\n\ngo 1.23\n",
		"fph.go":         shapeWitnessForeignPointerRoot,
		"dep/dep.go":     shapeWitnessForeignPointerDep,
		"other/other.go": shapeWitnessForeignPointerOther,
	})

	t.Cleanup(resetShapeWitnessState)

	pkg := loadProductionForDir(t, dir)
	refusal := prepareShapeWitness(pkg)

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds an unexported foreign element")
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range map[string]string{
		"REFUSED foreign-unexported": "is not to a named type this package can name",
	} {
		line := shapeWitnessFixtureLine(t, shapeWitnessForeignPointerRoot, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
	}

	var selected []string

	for object, decl := range shapeWitnessDecls {
		selected = append(selected, fmt.Sprintf("%s carrier=%v", object.Name(), decl.carrier))
	}

	sort.Strings(selected)

	if want := []string{"Deleted carrier=true", "Funcs carrier=true", "Handler carrier=true", "Wrapped carrier=true", "collect carrier=true"}; fmt.Sprint(selected) != fmt.Sprint(want) {
		t.Errorf("selected %v\nwant     %v", selected, want)
	}

	owners := map[string]string{}

	for key, owner := range shapeWitnessPairOwners {
		owners[key.elem] = owner.Pkg().Path()
	}

	if want := map[string]string{"example_fph_depꓸMeta": "example/fph/dep", "example_fph_otherꓸMeta": "example/fph/other"}; !maps.Equal(owners, want) {
		t.Errorf("the pairs are owned by %v, want %v", owners, want)
	}
}

// shapeWitnessPhantomRoot instantiates generics over a pointer whose methods never settle the constraint's own type
// argument, in the constraint's package and in an importer of it.
const shapeWitnessPhantomRoot = `package root

import "example/ph/dep"

type size[T any] interface{ Size() int }

type Set[T any] struct{ All []T }

func Count[R size[T], T any](s *Set[T], r R) (R, int) { return r, r.Size() }

type own struct{ N int }

func (o *own) Size() int { return o.N }

func TwoInstances() int {
	_, a := Count(&Set[int]{}, &own{})
	_, b := Count(&Set[string]{}, &own{})
	return a + b
}

func Open[T any](s *Set[T]) int {
	_, n := Count(s, &own{})
	return n
}

func OpenUnexported[T any](s *dep.Set[T]) *dep.Page {
	return dep.Paginate(s, &dep.Page{}) // REFUSED importer-open
}

func ClosedUnexported(s *dep.Set[int]) *dep.Page { return dep.Paginate(s, &dep.Page{}) }
`

const shapeWitnessPhantomDep = `package dep

type cursor[T any] interface{ next() *string }

type Set[T any] struct{ All []T }

type Page struct{ Next string }

func (p *Page) next() *string { return &p.Next }

func Paginate[R cursor[T], T any](s *Set[T], r R) R {
	var zero R
	if len(s.All) == 0 {
		return zero
	}
	*r.next() = "x"
	return r
}

func Closed(s *Set[int]) *Page { return Paginate(s, &Page{}) }

func Open[T any](s *Set[T]) *Page {
	return Paginate(s, &Page{}) // REFUSED home-open
}
`

// TestShapeWitnessPhantomConstraint: a pointer under a generic constraint that its methods do not settle takes the dynamic
// witness, at any number of instantiations, and importers find no pair for it. Under a constraint with an unexported
// method the instantiation has to be closed, in the constraint's package and in an importer alike. At 2f38cb506a every
// call of Count and Paginate is refused.
func TestShapeWitnessPhantomConstraint(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/ph\n\ngo 1.23\n",
		"root.go":    shapeWitnessPhantomRoot,
		"dep/dep.go": shapeWitnessPhantomDep,
	})

	t.Cleanup(resetShapeWitnessState)

	for _, arm := range []struct{ dir, source, marker string }{
		{dir, shapeWitnessPhantomRoot, "REFUSED importer-open"},
		{filepath.Join(dir, "dep"), shapeWitnessPhantomDep, "REFUSED home-open"},
	} {
		refusal := prepareShapeWitness(loadProductionForDir(t, arm.dir))

		if refusal == nil {
			t.Fatalf("%s: no site was refused", arm.marker)
		}

		line := shapeWitnessFixtureLine(t, arm.source, arm.marker)

		for _, site := range refusal.sites {
			if site.position.Line != line || !strings.Contains(site.text, "which has an unexported method, and here they mention a type parameter") {
				t.Errorf("unexpected refusal at line %d: %s", site.position.Line, site.text)
			}
		}

		if len(refusal.sites) == 0 || len(shapeWitnessPairOwners) != 0 {
			t.Errorf("%s: %d site(s), %d pair(s); want the marked site and no pair", arm.marker, len(refusal.sites), len(shapeWitnessPairOwners))
		}
	}
}

// shapeWitnessCrossFamilyRoot: api publishes no witnesses for Object, so lib (this package) and check each declare their
// own. Every carrier of lib forwarding its T into one of check's takes a witness parameter of check's family too
// (shapeWitnessComputeFamilies): a type holding check.Store[T], and functions handing T to check's functions, whether
// their witness builds a type or only calls T's methods (COORD's ruling on SF1). Chain is a type that forwards into a
// lib carrier with check's family, so it takes check's family through it.
const shapeWitnessCrossFamilyRoot = `package lib

import (
	"example/xf/api"
	"example/xf/check"
)

type Client[T api.Object] struct{ S check.Store[T] }

func (c Client[T]) Name(x T) string { return x.GetName() }

type Chain[T api.Object] struct{ C Client[T] }

func ViaUse[T api.Object](x T) string { return check.Use(map[string]T{"k": x}) }

func ViaWrap[T api.Object](x T) any { return check.Wrap(x) }

func Own[T api.Object](xs map[string]T) string { return xs["k"].GetName() }

func Direct() check.Store[*api.Node] { return check.Store[*api.Node]{} }
`

const shapeWitnessCrossFamilyAPI = `package api

type Object interface{ GetName() string }

type Node struct{ Name string }

func (n *Node) GetName() string { return n.Name }
`

const shapeWitnessCrossFamilyCheck = `package check

import "example/xf/api"

type Store[T api.Object] struct{ items []T }

func (s *Store[T]) Add(x T) { s.items = append(s.items, x) }

func (s Store[T]) First() string { return s.items[0].GetName() }

func Use[T api.Object](m map[string]T) string { return m["k"].GetName() }

func Wrap[T api.Object](x T) any {
	var s Store[T]
	s.Add(x)
	return s
}

var _ = Store[*api.Node]{}
`

// TestShapeWitnessCrossFamilyForward: each carrier of lib that forwards its T into check's carriers takes check's family
// as an extra witness family at T, and nothing is refused; a carrier forwarding into none takes none, and check's own
// carriers take none (their own family is check's).
func TestShapeWitnessCrossFamilyForward(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":         "module example/xf\n\ngo 1.23\n",
		"lib.go":         shapeWitnessCrossFamilyRoot,
		"api/api.go":     shapeWitnessCrossFamilyAPI,
		"check/check.go": shapeWitnessCrossFamilyCheck,
	})

	t.Cleanup(resetShapeWitnessState)
	t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

	pkg := loadProductionForDir(t, dir)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("refused %d site(s); every forward converts:\n%s", len(refusal.sites), refusal.Error())
	}

	selection := computeShapeWitnessSelection(pkg)
	scope := pkg.Types.Scope()

	for name, want := range map[string]string{
		"Client":  "example/xf/check example/xf/api.Object",
		"Chain":   "example/xf/check example/xf/api.Object",
		"ViaUse":  "example/xf/check example/xf/api.Object",
		"ViaWrap": "example/xf/check example/xf/api.Object",
		"Own":     "",
	} {
		decl := selection[scope.Lookup(name)]

		if decl == nil {
			if want != "" {
				t.Errorf("lib.%s: not selected; want the extra family %q", name, want)
			}

			continue
		}

		var got []string

		for _, extra := range decl.extras[0] {
			got = append(got, extra.key)
		}

		if strings.Join(got, ";") != want {
			t.Errorf("lib.%s: extra families %q, want %q", name, got, want)
		}
	}

	check := pkg.Imports["example/xf/check"].Types

	for _, name := range []string{"Store", "Use", "Wrap"} {
		if decl := shapeWitnessForeignSelected(check.Scope().Lookup(name)); decl == nil || len(decl.extras) != 0 {
			t.Errorf("check.%s: want a selected carrier with no extra family, got %+v", name, decl)
		}
	}
}

// TestShapeWitnessUnnamedConstraintForward: a type whose T has an UNNAMED constraint, a type set beside the methods, and
// forwards T into another package's carrier forwards the witness of its lift, alone and beside a carrier of the same
// package whose constraint is named (Own, which makes lib declare witnesses for api.Object).
func TestShapeWitnessUnnamedConstraintForward(t *testing.T) {
	for _, tc := range []struct{ name, own string }{
		{"alone", ""},
		{"beside a carrier", "\ntype Own[T api.Object] struct{ x T }\n\nfunc (o Own[T]) N() string { return o.x.GetName() }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()

			writeModuleFiles(t, dir, map[string]string{
				"go.mod": "module example/xf\n\ngo 1.23\n",
				"lib.go": `package lib

import (
	"example/xf/api"
	"example/xf/check"
)

type Narrow[T interface {
	api.Object
	~int | ~string
}] struct{ S check.Store[T] }
` + tc.own,
				"api/api.go":     shapeWitnessCrossFamilyAPI,
				"check/check.go": shapeWitnessCrossFamilyCheck,
			})

			t.Cleanup(resetShapeWitnessState)
			t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

			pkg := loadProductionForDir(t, dir)
			refusal := prepareShapeWitness(pkg)

			if refusal != nil {
				t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
			}

			narrow := shapeWitnessDecls[pkg.Types.Scope().Lookup("Narrow")]

			if narrow == nil || !narrow.carrier || narrow.tps[0] == nil || shapeWitnessNamedConstraint(narrow.tps[0]).Obj().Name() != "Narrow_T" {
				t.Errorf("Narrow: want a carrier under its lift Narrow_T, got %+v", narrow)
			}
		})
	}
}

// TestShapeWitnessTestVariantDivergence: a production declaration only a _test.go file instantiates with a pointer is
// witnessed in the -tests variant and not in production; the variant refuses it by name (finding 6), and a production
// conversion of the same package refuses nothing.
func TestShapeWitnessTestVariantDivergence(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/swt\n\ngo 1.23\n",
		"swt.go": `package swt

type Named interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func values[T Named](xs []T) []T { xs[0].Name(); return xs } // DIVERGES
`,
		"swt_test.go": `package swt

import "testing"

func TestValues(t *testing.T) { _ = values([]*item{{"x"}}) }
`,
	})

	t.Cleanup(resetShapeWitnessState)

	production, internal := loadTestVariantForDir(t, dir)

	if refusal := prepareShapeWitness(production); refusal != nil {
		t.Fatalf("the production conversion refused %d site(s); nothing in production instantiates values with a pointer:\n%s", len(refusal.sites), refusal.Error())
	}

	refusal := prepareShapeWitness(internal)

	if refusal == nil {
		t.Fatal("the -tests variant refused nothing; its _test.go file changes values's selection")
	}

	found := false

	for _, site := range refusal.sites {
		if strings.Contains(site.text, "change values's shape-witness selection") && strings.HasSuffix(site.position.Filename, "swt.go") {
			found = true
		}
	}

	if !found {
		t.Fatalf("no divergence refusal named values at its production declaration:\n%v", refusal.sites)
	}
}

// shapeWitnessNamedPointerMethodFixture is zap's ObjectValues shape: a pointer-method idiom under a NAMED generic
// constraint, exported by a library that never instantiates it, whose bodies reach P's methods only through an
// interface. Inline is the same idiom spelled inline, which erasure carries without a witness.
const shapeWitnessNamedPointerMethodFixture = `package ov

type Marker interface{ Mark() string }

type MarkerPtr[T any] interface {
	*T
	Marker
}

func Values[T any, P MarkerPtr[T]](xs []T) []string {
	out := make([]string, 0, len(xs))
	for i := range xs {
		var p P = &xs[i]
		var m Marker = p
		out = append(out, m.Mark())
	}
	return out
}

type values[T any, P MarkerPtr[T]] []T

func (vs values[T, P]) marks() (out []string) {
	for i := range vs {
		var p P = &vs[i]
		var m Marker = p
		out = append(out, m.Mark())
	}
	return
}

func Marks[T any, P MarkerPtr[T]](xs []T) []string { return values[T, P](xs).marks() }

func Inline[T any, P interface {
	*T
	Marker
}](xs []T) string {
	var p P = &xs[0]
	var m Marker = p
	return m.Mark()
}
`

// shapeWitnessNamedPointerMethodCarrier is the fixture with values' method calling P's method directly, which makes
// values a witness CARRIER: its C# definition takes the witness in P's place (values<T, PΔMarkerPtr>).
func shapeWitnessNamedPointerMethodCarrier(t *testing.T) string {
	t.Helper()

	carrier := strings.Replace(shapeWitnessNamedPointerMethodFixture, "var p P = &vs[i]\n\t\tvar m Marker = p\n\t\tout = append(out, m.Mark())",
		"var p P = &vs[i]\n\t\tout = append(out, p.Mark())", 1)

	if carrier == shapeWitnessNamedPointerMethodFixture {
		t.Fatal("the fixture's values.marks body moved; values is no longer made a carrier")
	}

	return carrier
}

// TestShapeWitnessNamedPointerMethodIsIntrinsic: an exported library declaration under a NAMED pointer-method
// constraint is witnessed from its own source (its importers' pointer instantiations have no other route, GO2CS2005
// ruling 3a), so its arity is the same in production and in a -tests variant whose test instantiates it at a pointer
// (zap's root tests: GO2CS2013 x2 before). The unexported carrier an exported one forwards into is kept with it; the
// inline spelling keeps erasure.
func TestShapeWitnessNamedPointerMethodIsIntrinsic(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/ov\n\ngo 1.23\n",
		"ov.go":  shapeWitnessNamedPointerMethodFixture,
		"ov_test.go": `package ov

import "testing"

type item struct{ n string }

func (i *item) Mark() string { i.n += "!"; return i.n }

func TestValues(t *testing.T) {
	xs := []item{{"a"}, {"b"}}
	_ = Values(xs)
	_ = Marks(xs)
	_ = Inline(xs)
}
`,
	})

	t.Cleanup(resetShapeWitnessState)

	production, internal := loadTestVariantForDir(t, dir)

	if refusal := prepareShapeWitness(production); refusal != nil {
		t.Fatalf("the production conversion refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	selected := map[string]bool{}

	for object := range shapeWitnessDecls {
		selected[object.Name()] = true
	}

	for _, name := range []string{"Values", "values", "Marks"} {
		if !selected[name] {
			t.Errorf("production does not witness %s; an importer's pointer instantiation of it would be refused (GO2CS2005)", name)
		}
	}

	if selected["Inline"] {
		t.Error("production witnesses Inline; the inline pointer-method spelling converts by erasure and keeps its arity")
	}

	if refusal := prepareShapeWitness(internal); refusal != nil {
		t.Fatalf("the -tests variant refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}
}

// TestShapeWitnessSelectsGenericInterfaces: a generic INTERFACE under a method constraint is selected as a generic
// struct is, so an exported generic that hands it its witnessed parameter converts (GO2CS2013 at 1.26.12 development
// builds, where 1.26.11.1 converted it). It is no carrier, so its arity stays, unless a method of its names one. An
// unexported interface is reached downward from the declaration that uses it. The named pointer-method constraint, whose
// P the interface drops, is the second half.
func TestShapeWitnessSelectsGenericInterfaces(t *testing.T) {
	const fixture = `package swi

type Object interface{ Name() string }

type Handler[T Object] interface{ OnAdd(o T) }

type inner[T Object] interface{ Take(o T) }

type Informer[T Object] struct {
	h Handler[T]
	i inner[T]
}

func (i *Informer[T]) Add(o T) string {
	i.h.OnAdd(o)
	i.i.Take(o)
	return o.Name()
}

type Watcher[T Object] interface{ Watch(i *Informer[T]) }

func Notify[T Object](h Handler[T], o T) { h.OnAdd(o) }

type Marker interface{ Mark() string }

type MarkerPtr[T any] interface {
	*T
	Marker
}

type Getter[T any, P MarkerPtr[T]] interface{ Get() P }

type holder[T any, P MarkerPtr[T]] struct{ v T }

func (h *holder[T, P]) Get() P { return &h.v }

func NewGetter[T any, P MarkerPtr[T]](v T) Getter[T, P] { return &holder[T, P]{v} }

type key interface{ Bytes() []byte }

type keyHolder[E key] interface{ Key() E }

type item struct{}

func (*item) Bytes() []byte { return nil }
func (*item) Key() *item    { return nil }

func size[E key, D keyHolder[E]](d D) int { return len(d.Key().Bytes()) }

func held[E key](h keyHolder[E]) int { return len(h.Key().Bytes()) }

func Sizes() int { return size(&item{}) + held[*item](&item{}) }
`

	if refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "swi", fixture)); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	carriers := map[string]bool{}

	for object, decl := range shapeWitnessDecls {
		carriers[object.Name()] = decl.carrier
	}

	for name, carrier := range map[string]bool{
		"Handler": false, "inner": false, "Informer": true, "Watcher": true, "Notify": true, "Getter": false, "NewGetter": true,
	} {
		if got, selected := carriers[name]; !selected {
			t.Errorf("%s is not selected; a generic that hands it a witnessed parameter would be refused", name)
		} else if got != carrier {
			t.Errorf("%s carries a witness parameter: %v, want %v", name, got, carrier)
		}
	}

	// size names the selected keyHolder in its own type parameter list alone. Bound by it, E would stay the pointer while
	// D's argument is widened over key, and the call would not compile (crypto/mlkem's testRoundTrip, CS0311). held takes
	// the interface as a parameter's type, which the control shows still binds.
	if _, selected := carriers["size"]; selected {
		t.Error("size is selected through its type parameter's constraint; its call widens D over key's interface form")
	}

	if _, selected := carriers["held"]; !selected {
		t.Error("control: held, which takes a keyHolder[E], is not selected")
	}
}

// TestShapeWitnessConstraintOnlyInterfaceKnownIssue pins KnownIssues.md's entry on a generic interface that a function
// names only in its own type parameter list. With no witness the function keeps its C# constraint, which a value holder
// at a pointer element does not meet (CS0311 in C#); with one, the package is refused. The interface as a parameter's
// type is the workaround. A change here is likely a cure: retire the entry with it.
func TestShapeWitnessConstraintOnlyInterfaceKnownIssue(t *testing.T) {
	const declarations = `

type key interface{ Bytes() []byte }

type holder[E key] interface{ Key() E }

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte { return k.b }

type pocket struct{ k *smallKey }

func (p pocket) Key() *smallKey { return p.k }
`

	refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "coi", "package coi"+declarations+`
func size[E key, D holder[E]](d D) int { return len(d.Key().Bytes()) }

func Size() int { return size(pocket{&smallKey{}}) }
`))

	if refusal != nil {
		t.Fatalf("size is refused, where it converts to a call that does not compile:\n%s", refusal.Error())
	}

	for object := range shapeWitnessDecls {
		if object.Name() == "size" {
			t.Error("size takes a witness; check whether its call at a value holder now compiles")
		}
	}

	refusal = prepareShapeWitness(loadShapeWitnessFixture(t, "coi", "package coi"+declarations+`
func fill[E key, D holder[E]](dst map[string]E, d D) { dst["a"] = d.Key() }

func Fill() { fill(map[string]*smallKey{}, pocket{&smallKey{}}) }
`))

	if refusal == nil {
		t.Error("fill, whose E needs a witness, is no longer refused")
	}

	refusal = prepareShapeWitness(loadShapeWitnessFixture(t, "coi", "package coi"+declarations+`
func size[E key](h holder[E]) int { return len(h.Key().Bytes()) }

func fill[E key](dst map[string]E, h holder[E]) { dst["a"] = h.Key() }

func Both() int {
	fill(map[string]*smallKey{}, pocket{&smallKey{}})
	return size[*smallKey](pocket{&smallKey{}})
}
`))

	if refusal != nil {
		t.Errorf("the workaround is refused:\n%s", refusal.Error())
	}
}

// TestShapeWitnessTestVariantPairsNameProductionsWitness: in a -tests variant, a test file's type instantiating a
// production witness declaration at a pointer takes a pair that names production's witness interface, and the variant
// declares no interface production already declares. Before, the pair took the variant's qualified spelling of the
// production interface as its NAME (`itemжglobal::go.example.ovp_package.MarkerPtrΔshape`) and package_test_info.cs
// declared the interface and its generic witnesses again under such names: not C#.
func TestShapeWitnessTestVariantPairsNameProductionsWitness(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/ovp\n\ngo 1.23\n",
		"ov/ov.go": shapeWitnessNamedPointerMethodCarrier(t) + `
type own struct{ n string }

func (o *own) Mark() string { return o.n }

var Own = Values([]own{{"o"}})
`,
		"ov/ov_test.go": `package ov

import "testing"

type item struct{ n string }

func (i *item) Mark() string { i.n += "!"; return i.n }

func TestValues(t *testing.T) { _ = Values([]item{{"a"}}) }

func TestMarks(t *testing.T) { _ = values[item, *item]([]item{{"b"}}).marks() }
`,
		"ov/ext_test.go": "package ov_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
	})

	inputPath := filepath.Join(dir, "ov")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: inputPath, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	production := findProductionPackage(loaded, inputPath)
	internal, external := findTestVariants(loaded, production)

	if production == nil || internal == nil || external == nil {
		t.Fatal("the fixture must load a production package and both test variants")
	}

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	options := Options{
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		testPackagePath:     production.PkgPath,
		testPackageName:     production.Name,
	}

	model := selectTestProjectModel(internal, external)

	if _, err = convertTestVariants(model, production, internal, external, selectCompileExcludedTestFiles(internal, external),
		inputPath, outputPath, "go", hashset.NewHashSet(supportedTestCapabilities()), options); err != nil {
		t.Fatalf("convertTestVariants: %v", err)
	}

	testInfo := strings.ReplaceAll(readGenerated(t, filepath.Join(outputPath, testPackageInfoFileName)), "\r\n", "\n")
	internalTest := strings.ReplaceAll(readGenerated(t, filepath.Join(outputPath, "ov_test.cs")), "\r\n", "\n")

	start, end := strings.Index(testInfo, "// <"+ShapeWitnessSection+">"), strings.Index(testInfo, "// </"+ShapeWitnessSection+">")

	if start < 0 || end < start {
		t.Fatalf("package_test_info.cs has no shape-witness section:\n%s", testInfo)
	}

	section := testInfo[start:end]

	if !strings.Contains(section, "readonly partial struct itemжMarkerPtrΔshape : MarkerPtrΔshape<ж<item>, item>") {
		t.Errorf("the test type's pair does not name production's witness interface bare:\n%s", section)
	}

	if strings.Contains(section, "interface ") || strings.Contains(section, "ΔshapeOf<") || strings.Contains(section, "ΔshapeDyn<") {
		t.Errorf("the variant declares a witness interface or generic witness production already declares:\n%s", section)
	}

	if strings.Contains(section, "global::") {
		t.Errorf("a declaration in the variant's section is named through a qualified spelling:\n%s", section)
	}

	if !strings.Contains(internalTest, "Values<item, itemжMarkerPtrΔshape>(") {
		t.Errorf("the test's call does not pass its pair:\n%s", internalTest)
	}

	// A test file naming a production carrier type drops the erased P and passes the witness, as production's own
	// spelling does; the Go pointer in the witness slot is not C# (CS0453 against PΔMarkerPtr : struct).
	if !strings.Contains(internalTest, "values<item, itemжMarkerPtrΔshape>") || strings.Contains(internalTest, "values<item, ж<item>>") {
		t.Errorf("the test's conversion to production's values does not name its witness:\n%s", internalTest)
	}
}

// TestShapeWitnessTestVariantReusesProductionsMintedFamily: production MINTS the witness family of another package's
// interface that publishes none (shapeWitnessMintsInterface: `api.Object` as a production carrier's constraint), and a
// -tests variant calling that carrier names production's family, declaring none of it again. Before, the production
// set (shapeWitnessProductionDeclaredInterfaces) held the package's OWN interfaces only, so the variant re-declared
// `apiꓸObjectΔshape<T>` with its Of and Dyn witnesses; its nested copy shadowed production's (reached through the
// `global using static`), and the call's `apiꓸObjectΔshapeOf<api.Object>` failed production's `where TΔObject`
// constraint: CS0315 x3 in client-go's util/consistencydetector test (client-go R5).
func TestShapeWitnessTestVariantReusesProductionsMintedFamily(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, shapeWitnessMintedFamilyProduction, shapeWitnessMintedFamilyInternalTest,
		"package chk_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")

	internalTest := files["chk_test.cs"]

	// Positive control: the call is witnessed at all, with the minted family's generic witness.
	if !strings.Contains(internalTest, "apiꓸObjectΔshapeOf<api.Object>>(") {
		t.Fatalf("the test's call does not pass the minted family's generic witness:\n%s", internalTest)
	}

	if strings.Contains(internalTest, "global::go.example.mfp.chk_package.apiꓸObjectΔshape") {
		t.Errorf("the test's call names production's witness through a qualified spelling; the bare name resolves through the global using static:\n%s", internalTest)
	}

	for _, name := range []string{testPackageInfoFileName, internalTestPackageInfoFileName} {
		if strings.Contains(shapeWitnessSectionOf(files[name]), "apiꓸObjectΔshape") {
			t.Errorf("%s declares again a witness family production mints, which shadows production's (CS0315):\n%s", name, files[name])
		}
	}
}

// TestShapeWitnessTestVariantMintsAFamilyProductionOnlyNames is the carrier rule's red arm (shapeWitnessProductionDeclaredInterfaces
// skips a decl that is not a carrier): production declares `ListFunc[T api.Object]`, a generic TYPE over the foreign
// interface, and no carrier, so it mints nothing; the carrier `Check` is the internal test's own. The variant mints the
// family itself, into the bridge unit its call resolves in. Counted as production's, it was declared nowhere and the
// call named a type that does not exist (CS0246 x4, the A reviewer's plant p3 on R5).
func TestShapeWitnessTestVariantMintsAFamilyProductionOnlyNames(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, `package chk

import "example/mfp/api"

type ListFunc[T api.Object] func() (T, error)
`, `package chk

import (
	"testing"

	"example/mfp/api"
)

func Check[T api.Object](list ListFunc[T]) string {
	v, _ := list()
	return v.Kind()
}

type item struct{}

func (*item) Kind() string { return "item" }

func TestCheck(t *testing.T) {
	_ = Check(ListFunc[*item](func() (*item, error) { return &item{}, nil }))
}
`, "package chk_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")

	internalTest := files["chk_test.cs"]

	// Positive control: the test's carrier is witnessed, and its call passes the pair witness for `*item`.
	if !strings.Contains(internalTest, "where TΔObject : struct, apiꓸObjectΔshape<T>") || !strings.Contains(internalTest, "itemжapiꓸObjectΔshape>(") {
		t.Fatalf("the test's carrier or its call is not witnessed:\n%s", internalTest)
	}

	if !strings.Contains(shapeWitnessSectionOf(files[internalTestPackageInfoFileName]), "public interface apiꓸObjectΔshape<T>") {
		t.Errorf("the internal variant does not declare the family its own carrier mints, which production does not (CS0246):\n%s",
			files[internalTestPackageInfoFileName])
	}
}

// TestShapeWitnessExternalVariantFamilyStaysInTheTestClass: the EXTERNAL test package mints the family for a carrier of its
// own (`ExtCheck[T api.Object]`), beside an internal test calling production's `Check`, whose family production mints.
// The external variant's witnesses are written into package_test_info.cs, the test class's file; merged into the bridge
// unit as well, they declared a second family inside the bridge, which shadowed production's for the internal call
// (CS0315 x4) and named the external test's own type there (CS0246): A's SHOULD-FIX 1 on R5.
func TestShapeWitnessExternalVariantFamilyStaysInTheTestClass(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, shapeWitnessMintedFamilyProduction, shapeWitnessMintedFamilyInternalTest, shapeWitnessMintedFamilyExternalTest)

	// Positive control: the external variant mints the family for its own carrier, in its own class's file.
	if !strings.Contains(shapeWitnessSectionOf(files[testPackageInfoFileName]), "public interface apiꓸObjectΔshape<T>") {
		t.Fatalf("the external variant does not declare the family its carrier mints:\n%s", files[testPackageInfoFileName])
	}

	if section := shapeWitnessSectionOf(files[internalTestPackageInfoFileName]); strings.Contains(section, "apiꓸObjectΔshape") || strings.Contains(section, "extItem") {
		t.Errorf("the bridge unit declares the external variant's witnesses (CS0315 on the internal call, CS0246 on extItem):\n%s", section)
	}
}

const shapeWitnessMintedFamilyExternalTest = `package chk_test

import (
	"testing"

	"example/mfp/api"
	"example/mfp/chk"
)

func ExtCheck[T api.Object](list chk.ListFunc[T]) string {
	v, _ := list()
	return v.Kind()
}

type extItem struct{}

func (*extItem) Kind() string { return "ext" }

func TestExt(t *testing.T) {
	_ = ExtCheck(chk.ListFunc[*extItem](func() (*extItem, error) { return &extItem{}, nil }))
}
`

// TestShapeWitnessRecompiledExternalSuiteDeclaresItsFamilyInTheTestClass: a package whose ONLY test file is external, and
// which records an interface implementation of a production type (`*Thing` as a fmt.Stringer), is recompiled with its
// production sources, so package_test_info.cs's class is production's. The external carrier's family belongs to the test
// class, in package_info_external_test.cs. Written into production's class, it left the carrier's where clause naming
// nothing (CS0246 x2, A's SHOULD-FIX A on the R5 follow-ups); a test that also declares a type had both.
func TestShapeWitnessRecompiledExternalSuiteDeclaresItsFamilyInTheTestClass(t *testing.T) {
	const production = `package chk

import "example/mfp/api"

type ListFunc[T api.Object] func() (T, error)

type Thing struct{ N string }

func (t *Thing) Kind() string { return t.N }

func (t *Thing) String() string { return t.N }
`

	const external = `package chk_test

import (
	"fmt"
	"testing"

	"example/mfp/api"
	"example/mfp/chk"
)

func ExtCheck[T api.Object](list chk.ListFunc[T]) string {
	v, _ := list()
	return v.Kind()
}

func TestExt(t *testing.T) {
	_ = ExtCheck(chk.ListFunc[*chk.Thing](func() (*chk.Thing, error) { return &chk.Thing{}, nil }))

	var s fmt.Stringer = &chk.Thing{}
	_ = s
}
`

	const declaresType = `
type extItem struct{}

func (*extItem) Kind() string { return "ext" }

func TestExtItem(t *testing.T) {
	_ = ExtCheck(chk.ListFunc[*extItem](func() (*extItem, error) { return &extItem{}, nil }))
}
`

	for name, source := range map[string]string{"no type of its own": external, "a type of its own": external + declaresType} {
		t.Run(name, func(t *testing.T) {
			files := convertShapeWitnessVariantFixture(t, production, "", source)

			// Positive control: the suite took the recompile model, whose first class is production's.
			if !strings.Contains(files[testPackageInfoFileName], "partial class chk_package") {
				t.Fatalf("the fixture was not recompiled with its production sources:\n%s", files[testPackageInfoFileName])
			}

			if !strings.Contains(shapeWitnessSectionOf(files[externalTestPackageInfoFileName]), "public interface apiꓸObjectΔshape<T>") {
				t.Errorf("the test class does not declare the family its carrier mints (CS0246):\n%s", files[externalTestPackageInfoFileName])
			}

			if section := shapeWitnessSectionOf(files[testPackageInfoFileName]); section != "" {
				t.Errorf("production's class declares the external variant's witnesses:\n%s", section)
			}
		})
	}
}

const shapeWitnessMintedFamilyProduction = `package chk

import "example/mfp/api"

type ListFunc[T api.Object] func() (T, error)

func Check[T api.Object](list ListFunc[T]) string {
	v, _ := list()
	return v.Kind()
}
`

const shapeWitnessMintedFamilyInternalTest = `package chk

import (
	"testing"

	"example/mfp/api"
)

type item struct{}

func (*item) Kind() string { return "item" }

type lister struct{}

func (lister) List() (api.Object, error) { return &item{}, nil }

func TestCheck(t *testing.T) {
	var l lister
	_ = Check(l.List)
}
`

// shapeWitnessSectionOf is a package_info.cs's ShapeWitnesses section, or "" when it has none.
func shapeWitnessSectionOf(info string) string {
	start, end := strings.Index(info, "// <"+ShapeWitnessSection+">"), strings.Index(info, "// </"+ShapeWitnessSection+">")

	if start < 0 || end <= start {
		return ""
	}

	return info[start:end]
}

// convertShapeWitnessVariantFixture converts the test variants of module example/mfp's package chk, over package api's
// interface `Object`, from the three given sources, and returns every emitted .cs by name with LF line endings.
func convertShapeWitnessVariantFixture(t *testing.T, chkGo, chkTestGo, extTestGo string) map[string]string {
	t.Helper()
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	dir := t.TempDir()

	sources := map[string]string{
		"go.mod":          "module example/mfp\n\ngo 1.23\n",
		"api/api.go":      "package api\n\ntype Object interface{ Kind() string }\n",
		"chk/chk.go":      chkGo,
		"chk/ext_test.go": extTestGo,
	}

	if chkTestGo != "" {
		sources["chk/chk_test.go"] = chkTestGo
	}

	writeModuleFiles(t, dir, sources)

	inputPath := filepath.Join(dir, "chk")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: inputPath, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	production := findProductionPackage(loaded, inputPath)
	internal, external := findTestVariants(loaded, production)

	if production == nil || (internal == nil) != (chkTestGo == "") || external == nil {
		t.Fatal("the fixture must load a production package and the test variants it has files for")
	}

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go.example.mfp"

	options := Options{
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		testPackagePath:     production.PkgPath,
		testPackageName:     production.Name,
	}

	model := selectTestProjectModel(internal, external)

	if !model.referencesProduction() {
		t.Fatalf("the fixture must select a production-reference model, got %v", model)
	}

	convert := func(model testProjectModel) error {
		_, err := convertTestVariants(model, production, internal, external, selectCompileExcludedTestFiles(internal, external),
			inputPath, outputPath, packageNamespace, hashset.NewHashSet(supportedTestCapabilities()), options)

		return err
	}

	// The fallback processTestConversion makes when a suite's records must anchor to the production class.
	if err = convert(model); errors.Is(err, errProductionAnchoredRecords) {
		// The recompile model builds package_test_info.cs from the production package's metadata file.
		seed := externalTestPackageInfoSeed("go.example.mfp", "chk_package", "chk_package")

		if err = os.WriteFile(filepath.Join(outputPath, "package_info.cs"), []byte(seed), 0644); err != nil {
			t.Fatal(err)
		}

		err = convert(testProjectRecompile)
	}

	if err != nil {
		t.Fatalf("convertTestVariants: %v", err)
	}

	files := map[string]string{}
	entries, err := os.ReadDir(outputPath)

	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".cs") {
			files[entry.Name()] = strings.ReplaceAll(readGenerated(t, filepath.Join(outputPath, entry.Name())), "\r\n", "\n")
		}
	}

	return files
}

// TestShapeWitnessErasedPositionHolderArity: a witnessed generic type's erased pointer-method position is REPLACED by
// its witness, so the open name its method holder records counts the Go parameters (`values<,>`), not the Go
// parameters plus the witness (`values<,,>`, CS0305). Reached once the named spelling's exported declarations are
// witnessed from their own source (TestShapeWitnessNamedPointerMethodIsIntrinsic).
func TestShapeWitnessErasedPositionHolderArity(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/ovh\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "ov", "ov.go"), shapeWitnessNamedPointerMethodCarrier(t))
	writeModuleFile(t, filepath.Join(appDir, "ovn", "ovn.go"), strings.Replace(shapeWitnessNamedPointerMethodFixture, "package ov\n", "package ovn\n", 1))
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/ovh/ov"
	"example.com/ovh/ovn"
)

type item struct{ n string }

func (i *item) Mark() string { return i.n }

func main() {
	_ = ov.Marks([]item{{"a"}})
	_ = ovn.Marks([]item{{"a"}})
}
`)

	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	infos := map[string]string{}

	_ = filepath.WalkDir(options.go2csPath, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() == "package_info.cs" {
			infos[filepath.Base(filepath.Dir(path))] = readGenerated(t, path)
		}

		return nil
	})

	// ov's values is a carrier: P's place holds the witness. ovn's is selected but not a carrier (its method reaches P
	// only through Marker), so P is erased and nothing takes its place: values<T>, an open name of one parameter.
	for _, arm := range []struct{ pkg, want string }{
		{"ov", "[GoMethodHost(typeof(ov_package.values<,>))"},
		{"ovn", "[GoMethodHost(typeof(ovn_package.values<>))"},
	} {
		info, ok := infos[arm.pkg]

		if !ok {
			t.Fatalf("%s's package_info.cs was not emitted under %s", arm.pkg, options.go2csPath)
		}

		if !strings.Contains(info, arm.want) {
			t.Errorf("%s's values holder does not name its C# definition's arity, want %s:\n%s", arm.pkg, arm.want, info)
		}
	}
}

// The pointer-method idiom with a pointer instantiation (PointerMethodConstraint's FromStrings): the package gets the
// witness interface, the generic witness FromStrings_PTΔshapeOf and the per-pair witness LabelжFromStrings_PTΔshape.
const shapeWitnessPartialFixture = `package stamp

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

func FromStrings[T any, PT interface {
	*T
	Set(string)
}](in []string) []T {
	out := make([]T, len(in))
	for i, s := range in {
		PT(&out[i]).Set(s)
	}
	return out
}

func Labels() []Label { return FromStrings[Label]([]string{"a"}) }
`

// TestShapeWitnessDeclarationsArePartial: both witness sites write `readonly partial struct`, as every type converted
// code declares. A build with twins writes a parking member's twin into its type reopened as partial; without it,
// go2cs-gen stopped the build on GO2CS0021 (PointerMethodConstraint, H's --mn run at master 826f66143c). Read at the
// emission: the package_info.cs a module conversion writes.
func TestShapeWitnessDeclarationsArePartial(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	info := convertRootAttributeFixture(t, t.TempDir(), shapeWitnessPartialFixture)

	for _, want := range []string{
		"public readonly partial struct LabelжFromStrings_PTΔshape : FromStrings_PTΔshape<ж<Label>, Label> {",
		"public readonly partial struct FromStrings_PTΔshapeOf<",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs lacks %q:\n%s", want, info)
		}
	}

	for _, line := range strings.Split(info, "\n") {
		if strings.Contains(line, ShapeWitnessSuffix) && strings.Contains(line, " readonly struct ") {
			t.Errorf("a witness is not partial: %s", strings.TrimSpace(line))
		}
	}
}

const shapeWitnessEmbeddedInterfaceFixture = `package lib

type Namer interface{ Name() string }

type Item struct{}

func (*Item) Name() string { return "item" }

type direct struct{ Namer }

type below struct{ *direct }

type over struct{ Namer }

func (o *over) Name() string { return "over " + o.Namer.Name() }

func grow[T Namer](xs []T, x T) []T {
	x.Name()
	return append(xs, x)
}

func Run() int {
	n := &Item{}
	return len(grow(nil, &direct{n})) + len(grow(nil, &below{&direct{n}})) + len(grow(nil, &over{n}))
}
`

// TestShapeWitnessCallsAnEmbeddedInterface: a pointer's pair witness calls a method Go promotes from an embedded interface
// on the field that holds it, since the pointer has no such method in C# (CS1929), and a method the struct declares itself
// on the pointer.
func TestShapeWitnessCallsAnEmbeddedInterface(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	info := convertRootAttributeFixture(t, t.TempDir(), shapeWitnessEmbeddedInterfaceFixture)

	for _, want := range []string{
		"Name(ж<direct> self) => self.Value.Namer.Name();",
		"Name(ж<below> self) => self.Value.direct.Value.Namer.Name();",
		"Name(ж<over> self) => self.Name();",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs lacks %q:\n%s", want, info)
		}
	}
}

// TestShapeWitnessMergeTakesThePartialSpelling: a merging write (a single-file conversion, the -tests path) over a
// package_info.cs an earlier converter wrote keeps that file's witness lines. Kept as written, the old line beside the
// new one declared the witness twice (CS0101); the old line takes the current spelling, so the union holds it once.
func TestShapeWitnessMergeTakesThePartialSpelling(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	const members = " : SetterΔshape<ж<Label>, Label> { public static void Set(ж<Label> self, @string p0) => self.Set(p0); }"
	current := "public readonly partial struct LabelжSetterΔshape" + members

	shapeWitnessPairs["LabelжSetterΔshape"] = current

	lines := applyShapeWitnessSection([]string{
		typeAccessibilityIndent + "// <" + ShapeWitnessSection + ">",
		typeAccessibilityIndent + "public readonly struct LabelжSetterΔshape" + members,
		typeAccessibilityIndent + "// </" + ShapeWitnessSection + ">",
	}, true)

	var witnesses []string

	for _, line := range lines {
		if strings.Contains(line, "LabelжSetterΔshape") {
			witnesses = append(witnesses, strings.TrimSpace(line))
		}
	}

	if len(witnesses) != 1 || witnesses[0] != current {
		t.Fatalf("the merged section holds %d witness line(s), want the current one once:\n%s", len(witnesses), strings.Join(witnesses, "\n"))
	}
}

// TestShapeWitnessMergeReplacesAResolvedAdapterName: a witness that calls through an adapter names it by a marker until
// the file's records are final, and the file a merging write starts from has the name. The union holds the witness once.
func TestShapeWitnessMergeReplacesAResolvedAdapterName(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	const declared = "internal readonly partial struct ownжlibꓸMarkedΔshape"
	const members = " : lib_package.MarkedΔshape<ж<own>> { public static void mark(ж<own> self) => ((lib_package.Marked)new %s(self)).mark(); }"
	current := declared + fmt.Sprintf(members, adapterNameMarker("own", "lib_package.Marked"))

	shapeWitnessPairs["ownжlibꓸMarkedΔshape"] = current

	lines := applyShapeWitnessSection([]string{
		typeAccessibilityIndent + "// <" + ShapeWitnessSection + ">",
		typeAccessibilityIndent + declared + fmt.Sprintf(members, "ownжMarked"),
		typeAccessibilityIndent + "// </" + ShapeWitnessSection + ">",
	}, true)

	if len(lines) != 3 || strings.TrimSpace(lines[1]) != current {
		t.Fatalf("the merged section does not hold this run's witness alone:\n%s", strings.Join(lines, "\n"))
	}
}

// TestShapeWitnessSectionLeavesWithTheLastWitness: a whole-package conversion rebuilds the section from its own
// witnesses, so a package that had one and has none now loses the section and the prose above it, and the file reads
// as it did before the section was first written. A merging write (a single-file conversion, the -tests path) keeps
// the section as it stands: it sees part of the package, and a witness another file needs must stay.
func TestShapeWitnessSectionLeavesWithTheLastWitness(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	before := []string{
		typeAccessibilityIndent + "// <" + ImportInitSection + ">",
		typeAccessibilityIndent + "// </" + ImportInitSection + ">",
		"}",
	}

	shapeWitnessPairs["LabelжSetterΔshape"] = "public readonly partial struct LabelжSetterΔshape : SetterΔshape<ж<Label>, Label> { }"
	with := applyShapeWitnessSection(append([]string(nil), before...), false)

	if !strings.Contains(strings.Join(with, "\n"), "LabelжSetterΔshape") {
		t.Fatalf("the section was not written:\n%s", strings.Join(with, "\n"))
	}

	resetShapeWitnessState()

	if merged := applyShapeWitnessSection(append([]string(nil), with...), true); strings.Join(merged, "\n") != strings.Join(with, "\n") {
		t.Errorf("a merging write with no witness of its own changed the section:\n%s", strings.Join(merged, "\n"))
	}

	if rebuilt := applyShapeWitnessSection(append([]string(nil), with...), false); strings.Join(rebuilt, "\n") != strings.Join(before, "\n") {
		t.Errorf("a whole-package write with no witness left kept the section, want the file as it was before it:\n%s", strings.Join(rebuilt, "\n"))
	}
}

// TestShapeWitnessSectionGoesWhenAReconvertedPackageLosesItsWitness: the iterative loop a user runs. A package whose
// last witnessed generic is removed is converted again over its own output. The package_info.cs that conversion writes
// equals the one a conversion with no earlier output writes: no witness of the removed generic is left to name its
// types (CS0246).
func TestShapeWitnessSectionGoesWhenAReconvertedPackageLosesItsWitness(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	const gone = `package stamp

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }
`

	root := t.TempDir()

	if first := convertRootAttributeFixture(t, root, shapeWitnessPartialFixture); !strings.Contains(first, "<"+ShapeWitnessSection+">") {
		t.Fatalf("the witnessed package wrote no <%s> section:\n%s", ShapeWitnessSection, first)
	}

	reconverted := convertRootAttributeFixture(t, root, gone)

	if strings.Contains(reconverted, ShapeWitnessSection) || strings.Contains(reconverted, ShapeWitnessSuffix) || strings.Contains(reconverted, "SHAPE WITNESS") {
		t.Errorf("the reconverted package_info.cs keeps the removed generic's witnesses:\n%s", reconverted)
	}

	if err := os.Remove(filepath.Join(root, "out", "src", "example.com", "stamp", "package_info.cs")); err != nil {
		t.Fatal(err)
	}

	if fresh := convertRootAttributeFixture(t, root, gone); reconverted != fresh {
		t.Errorf("the reconverted package_info.cs differs from a conversion with no earlier output:\n--- reconverted\n%s\n--- fresh\n%s", reconverted, fresh)
	}
}

// TestShapeWitnessDeclTypeRootsAQualifierAtANameStartOnly: the rooting a witness declaration takes for a foreign package
// class (shapeWitnessDeclType) rewrites the qualifier where it begins a name, inside type arguments and parameters too,
// and never where it continues a longer name or is already rooted.
func TestShapeWitnessDeclTypeRootsAQualifierAtANameStartOnly(t *testing.T) {
	const qualifier, rooted = "wfp.meta_package.", "go.wfp.meta_package."

	for text, want := range map[string]string{
		"wfp.meta_package.ObjectMeta":                                "go.wfp.meta_package.ObjectMeta",
		"ж<wfp.meta_package.ObjectMeta>":                             "ж<go.wfp.meta_package.ObjectMeta>",
		"SetterΔshape<ж<wfp.meta_package.T>, wfp.meta_package.T>":    "SetterΔshape<ж<go.wfp.meta_package.T>, go.wfp.meta_package.T>",
		"go.wfp.meta_package.T":                                      "go.wfp.meta_package.T",
		"global::go.wfp.meta_package.T":                              "global::go.wfp.meta_package.T",
		"xwfp.meta_package.T":                                        "xwfp.meta_package.T",
		"(wfp.meta_package.T self, slice<wfp.meta_package.T> items)": "(go.wfp.meta_package.T self, slice<go.wfp.meta_package.T> items)",
	} {
		if got := replaceQualifierAtTokenStart(text, qualifier, rooted); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

// TestShapeWitnessMethodUsingsSitInsideTheNamespace: the using a pair's forwarders need to bind their element's
// methods goes below package_info.cs's file-scoped namespace declaration, never with the compilation-unit directives,
// where the [assembly:] records name package classes bare and a host namespace holding a package named like a standard
// one made them ambiguous (CS0104; the WitnessForeignConstraintAppend row's fmt sibling). The forwarder pass's
// directives there stay beside it; a whole-package write drops a using no pair needs any more, and the file reads as it
// did before; a merging write keeps the one it read before the forwarder pass took the directives out.
func TestShapeWitnessMethodUsingsSitInsideTheNamespace(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	join := func(lines []string) string { return strings.Join(lines, "\n") }

	before := []string{
		"using go;",
		"[assembly: GoImplement<named, fmt_package.Stringer>]",
		"namespace go;",
		"",
		"[GoPackage(\"main\")]",
	}

	shapeWitnessMethodNamespaces["go.app"] = true
	with := applyShapeWitnessMethodUsings(append([]string(nil), before...), nil)
	want := []string{"using go;", "[assembly: GoImplement<named, fmt_package.Stringer>]", "namespace go;", "", "using go.app;", "", "[GoPackage(\"main\")]"}

	if join(with) != join(want) {
		t.Fatalf("pair using written as:\n%s\nwant:\n%s", join(with), join(want))
	}

	if again := applyShapeWitnessMethodUsings(append([]string(nil), with...), nil); join(again) != join(with) {
		t.Errorf("a second whole-package write moved the block:\n%s", join(again))
	}

	forwarded := []string{"namespace go.archive;", "", "using static go.archive.tar_package;", "using io = go.io_package;", "", "[GoPackage(\"tar\")]"}
	wantForwarded := []string{"namespace go.archive;", "", "using go.app;", "using static go.archive.tar_package;", "using io = go.io_package;", "", "[GoPackage(\"tar\")]"}

	if got := applyShapeWitnessMethodUsings(append([]string(nil), forwarded...), nil); join(got) != join(wantForwarded) {
		t.Errorf("the forwarder pass's directives did not stay beside the pair using:\n%s", join(got))
	}

	resetShapeWitnessState()

	if unchanged := applyShapeWitnessMethodUsings(append([]string(nil), forwarded...), nil); join(unchanged) != join(forwarded) {
		t.Errorf("a file with no pair using changed:\n%s", join(unchanged))
	}

	prior := shapeWitnessMethodUsingLines(with)

	if merged := applyShapeWitnessMethodUsings(append([]string(nil), before...), prior); join(merged) != join(with) {
		t.Errorf("a merging write with no pair of its own dropped the using it read (%v):\n%s", prior, join(merged))
	}

	if rebuilt := applyShapeWitnessMethodUsings(append([]string(nil), with...), nil); join(rebuilt) != join(before) {
		t.Errorf("a whole-package write with no pair left kept the using, want the file as it was:\n%s", join(rebuilt))
	}
}

// TestShapeWitnessOfAMainPackageNeedsNoUsing: a main package's classes are in the root namespace wherever its directory
// is, so a witness over its own type names no namespace. A main in a subdirectory of its module got a using of the
// namespace a library there would have, which no assembly holds (CS0234).
func TestShapeWitnessOfAMainPackageNeedsNoUsing(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	recordShapeWitnessMethodNamespace(types.NewPackage("example.com/app/cmd/tool", "main"))

	if len(shapeWitnessMethodNamespaces) != 0 {
		t.Errorf("a main package's witness recorded %v, want nothing", shapeWitnessMethodNamespaces)
	}

	recordShapeWitnessMethodNamespace(types.NewPackage("example.com/app/cmd/tool", "tool"))

	if !shapeWitnessMethodNamespaces["go.example.com.app.cmd"] {
		t.Errorf("a library's witness recorded %v, want go.example.com.app.cmd", shapeWitnessMethodNamespaces)
	}
}

// TestShapeWitnessMethodUsingsKeepTheFilesNamesBound: the usings sit inside the package's namespace, where they are read
// before the enclosing ones. A go/* package in the import closure makes `go` the namespace go.go there, so the using is
// rooted (CS0234 before). A root-level class the body names bare is rooted when an imported host namespace holds a class
// of its name (`typeof(flag_package)` bound to that one, silently), and only then: a name the file's namespace declares,
// one no host shares, a qualified one and an [assembly:] record above the namespace stay as written.
func TestShapeWitnessMethodUsingsKeepTheFilesNamesBound(t *testing.T) {
	previousQualified, previousChildren, previousNamespace := packageQualifiedNamespaces, packageChildNamespaces, packageNamespace

	t.Cleanup(func() {
		packageQualifiedNamespaces, packageChildNamespaces, packageNamespace = previousQualified, previousChildren, previousNamespace
		resetShapeWitnessState()
	})

	join := func(lines []string) string { return strings.Join(lines, "\n") }

	packageNamespace = "go.app.client"
	packageChildNamespaces = map[string]bool{"go.app": true, "go.app.meta": true, "go.app.client": true}
	packageQualifiedNamespaces = map[string]bool{
		"go.flag_package": true, "go.app.meta.flag_package": true,
		"go.io_package": true, "go.app.meta.io_package": true, "go.app.client.io_package": true,
		"go.strings_package": true, "go.app.meta.v1_package": true,
	}

	file := func(using, flag string) []string {
		return []string{
			"[assembly: GoImplement<named, flag_package.Value>]",
			"namespace go.app.client;",
			"",
			using,
			"",
			"// flag_package in a comment",
			"    [GoInit] internal static void a() => builtin.initPackage(typeof(" + flag + "));",
			"    pair(" + flag + "," + flag + ".Value, io_package.Reader, strings_package.Builder, app.meta.flag_package.F)",
		}
	}

	written := func(lines []string) []string { return append(append([]string(nil), lines[:3]...), lines[5:]...) }

	shapeWitnessMethodNamespaces["go.app.meta"] = true

	want := file("using go.app.meta;", "global::go.flag_package")

	if got := applyShapeWitnessMethodUsings(written(file("", "flag_package")), nil); join(got) != join(want) {
		t.Errorf("written as:\n%s\nwant:\n%s", join(got), join(want))
	}

	packageChildNamespaces["go.go"] = true

	want = file("using global::go.app.meta;", "global::go.flag_package")
	shadowed := applyShapeWitnessMethodUsings(written(file("", "flag_package")), nil)

	if join(shadowed) != join(want) {
		t.Errorf("beside a go/* package, written as:\n%s\nwant:\n%s", join(shadowed), join(want))
	}

	if again := applyShapeWitnessMethodUsings(append([]string(nil), shadowed...), nil); join(again) != join(want) {
		t.Errorf("a second write moved the file:\n%s", join(again))
	}

	// A merging write with no pair of its own reads the host namespaces from the usings it keeps.
	prior := shapeWitnessMethodUsingLines(shadowed)
	resetShapeWitnessState()

	if merged := applyShapeWitnessMethodUsings(written(file("", "flag_package")), prior); join(merged) != join(want) {
		t.Errorf("a merging write left a captured name bare (%v):\n%s", prior, join(merged))
	}
}

// TestShapeWitnessRedeclaresAMethodOfTwoBases: a constraint has Close from two interfaces that each declare it. Its witness
// interface inherited both and declared neither, so a call through it was ambiguous (CS0121) where 1.26.11.1, without a
// witness, built. One interface reached over two paths is one declaration, and `once` declares nothing again. The row
// WitnessTypeOwnConstraint (twice.go) has the calls beside go run.
func TestShapeWitnessRedeclaresAMethodOfTwoBases(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type closer interface{ Close() int }

type source interface {
	Close() int
	Next() int
}

type sink interface {
	Close() int
	Put(int)
}

type pipe interface {
	source
	sink
}

type closing interface {
	closer
	Next() int
}

type once interface {
	closing
	closer
}

type queue struct{ n int }

func (q *queue) Close() int { q.n++; return q.n }
func (q *queue) Next() int  { return q.n }
func (q *queue) Put(n int)  { q.n = n }

type channel[S pipe] struct{ s S }
type door[S once] struct{ s S }

func (c channel[S]) drain() int { return c.s.Close() }
func (d door[S]) shut() int     { return d.s.Close() }

func main() { println(channel[*queue]{&queue{}}.drain(), door[*queue]{&queue{}}.shut()) }
`)

	info := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "package_info.cs"))

	for _, want := range []string{
		"interface pipeΔshape<T> : sourceΔshape<T>, sinkΔshape<T> { new static abstract nint Close(T self); }",
		"interface onceΔshape<T> : closingΔshape<T>, closerΔshape<T> {  }",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs must hold %q:\n%s", want, info)
		}
	}
}

const shapeWitnessContainerFixture = `package main

import "fmt"

type Named interface{ Name() string }
type Equal[T any] interface{ Equal(T) bool }
type Outer[T any] interface{ Out() T }
type item struct{}

func (*item) Name() string       { return "" }
func (*item) Equal(o *item) bool { return o == nil }

func builds[T Named](x T) any              { x.Name(); return []T{x} }
func address[T Named](x T) any             { x.Name(); return &x }
func closes[T Named](x T) any              { x.Name(); return func(T) {} }
func asserts[T Named](x T, a any) bool     { x.Name(); _, ok := a.(*T); return ok }
func assertsOuter[T Named](x T, a any) bool { x.Name(); _, ok := a.(Outer[T]); return ok }
func switches[T Named](x T, a any) bool {
	x.Name()
	switch a.(type) {
	case func(T):
		return true
	}
	return false
}
func hands[T Named](x T) any       { x.Name(); return wrap(x) }
func wrap[E any](x E) any          { return []E{x} }
func selfBuilds[T Equal[T]](x T) any { x.Equal(x); return []T{x} }
func sibling[S ~[]E, E Named](s S) string { return s[0].Name() }
func siblings[D ~[]S, S ~[]E, E Named](d D) string { return d[0][0].Name() }
func selfSibling[S ~[]E, E Equal[E]](s S) bool { return s[0].Equal(s[0]) }

type SliceOf[E any] interface{ ~[]E }
type holderOf[E any] interface{ Item() E }

func (x *item) Item() *item { return x }

func namedSibling[S SliceOf[E], E Named](s S) string { return s[0].Name() }
func methodSibling[E Named, D holderOf[E]](d D) string { return d.Item().Name() } // NOT: D holds no E, it returns one

func plain[T Named](x T) string               { return x.Name() }                                     // NOT
func boxed[T Named](x T) any                  { x.Name(); return x }                                  // NOT
func prints[T Named](x T)                     { x.Name(); fmt.Println(x) }                            // NOT
func selfPlain[T Equal[T]](x, y T) bool       { return x.Equal(y) }                                   // NOT
func nominal[T Named](x T) any                { x.Name(); return []T{x} }                             // NOT: no pointer

type value struct{}

func (value) Name() string { return "" }

func main() {
	x := &item{}
	builds(x)
	address(x)
	closes(x)
	asserts(x, nil)
	assertsOuter(x, nil)
	switches(x, nil)
	hands(x)
	selfBuilds(x)
	sibling([]*item{x})
	siblings([][]*item{{x}})
	selfSibling([]*item{x})
	namedSibling([]*item{x})
	methodSibling(x)
	plain(x)
	boxed(x)
	prints(x)
	selfPlain(x, x)
	nominal(value{})
}
`

// TestShapeWitnessContainerSelection: a function of a program whose body builds a container of its type parameter, shows
// one as an interface or asks for one in an assertion takes the witness where a pointer instantiates it, so the container
// is Go's own type; under the proxy `list(&x).([]*T)` was false (issue 85), and errors.As(err, &e) panicked (issue 110). A
// body that uses T alone keeps the proxy. A sibling type parameter that holds E, `S ~[]E`, asks for the pointer itself too.
func TestShapeWitnessContainerSelection(t *testing.T) {
	selection := computeShapeWitnessSelection(loadShapeWitnessFixture(t, "containers", shapeWitnessContainerFixture))

	var got []string

	for object := range selection {
		got = append(got, object.Name())
	}

	sort.Strings(got)

	if want := "address asserts assertsOuter builds closes hands namedSibling selfBuilds selfSibling sibling siblings switches"; strings.Join(got, " ") != want {
		t.Fatalf("selected %s\nwant     %s", strings.Join(got, " "), want)
	}
}
