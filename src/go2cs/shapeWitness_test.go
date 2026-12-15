// shapeWitness_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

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

func Sorted[T lesser[T]](xs []T) []T { xs[0].Less(xs[0]); return xs } // NOT self-referential

func ViaInline[T interface{ Text() string }](s T) []T { s.Text(); return nil } // NOT inline constraint

func ViaForeign[T fmt.Stringer](s T) []T { s.String(); return nil } // SELECTED exported, foreign constraint

func viaForeign[T fmt.Stringer](s T) []T { s.String(); return nil } // NOT foreign constraint, unexported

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

// One site per GO2CS2013 refusal of stage 1, each on its own marked line, and a witnessed site that must not be refused.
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
		out = append(out, x.Name) // REFUSED method-value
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
	_ = ext(x)      // REFUSED onward
	_ = stringer(x) // REFUSED other-witness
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
		"go.mod":       "module example/" + module + "\n\ngo 1.23\n",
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

// TestShapeWitnessSelection: the narrow selection takes exactly the SELECTED declarations -- an aliasing result, a
// generic named type, the closure's forwarder, an unexported declaration a pointer instantiates, a helper a selected body
// hands its T to (DOWNWARD), and an EXPORTED declaration selected from its own source whatever instantiates it
// (COORD's ruling (b)), a foreign constraint included -- and none of the NOT ones: a plain parameter, a self-referential
// or inline constraint (each EXPORTED, so the declaration-intrinsic keep holds it and only its own rule can exclude it),
// an unexported foreign constraint, an unexported declaration instantiated only nominally, a helper whose clause is
// elided (its T binds the box as it is). Each NOT line is a red arm of its own (safety floor 13): loosen its rule and its name joins the set.
func TestShapeWitnessSelection(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "sw", shapeWitnessSelectionFixture)
	selection := computeShapeWitnessSelection(pkg)

	var got []string

	for object, decl := range selection {
		got = append(got, fmt.Sprintf("%s carrier=%v", object.Name(), decl.carrier))
	}

	sort.Strings(got)

	want := []string{"ExportedNominal carrier=true", "GHolder carrier=false", "GIndex carrier=false", "Index carrier=true", "Outer carrier=true", "Span carrier=false", "Spans carrier=true",
		"ViaForeign carrier=true", "forward carrier=true", "helperText carrier=true", "keptByPointer carrier=true", "stringerHolder carrier=true"}

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("selected %v\nwant     %v", got, want)
	}
}

// TestShapeWitnessRefusalsFireBySite: each arm the witness does not serve refuses (GO2CS2013) on exactly its own line,
// with its reason, and a witnessed site it places is not refused: a witnessed value converted to an interface, at every
// position, takes the dynamic conversion.
func TestShapeWitnessRefusalsFireBySite(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swr", shapeWitnessRefusalFixture)
	refusal := prepareShapeWitness(pkg)

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds one site per stage-1 limit")
	}

	reasons := map[string]string{
		"REFUSED method-value":  "needs a witness delegate",
		"REFUSED onward":        "keeps its C# constraint",
		"REFUSED other-witness": "where Stringer is required",
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range reasons {
		line := shapeWitnessFixtureLine(t, shapeWitnessRefusalFixture, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
	}

	for _, marker := range []string{"// ALLOWED", "// FOREIGN-ALLOWED", "CONVERTS to-interface", "CONVERTS non-carrier", "CONVERTS funclit", "CONVERTS composite", "CONVERTS send"} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessRefusalFixture, marker); got[line] != "" {
			t.Errorf("the witnessed site at line %d was refused", line)
		}
	}
}

// TestShapeWitnessLiftsNonSelfRefusals: through the pipeline (the selection installed first, as processConversion does),
// the GO2CS2005 shapes the witness carries -- a generic NAMED type over a pointer, a map[string]O parameter, a []O
// result -- are no longer refused, and every shape it does not select still is. Remove the shapeWitnessed check in
// refuseNonSelfConstraintProxies and the first three come back.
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

	for _, marker := range []string{"REFUSED named", "REFUSED aliasing", "REFUSED aliasing-result"} {
		if line := nonSelfFixtureLine(t, marker); refused[line] {
			t.Errorf("line %d (%s) is still refused; the shape witness carries it", line, marker)
		}
	}

	for _, marker := range []string{"REFUSED union", "REFUSED sibling", "REFUSED zero-call", "REFUSED zero-any", "REFUSED onward", "REFUSED onward-any"} {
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
`

const shapeWitnessForeignRoot = `package swf

import "example/swf/a"

type mine struct{}

func (*mine) Name() string { return "" }

type val struct{}

func (val) Name() string { return "" }

var _ a.Set[*mine] // ALLOWED foreign-dyn

var d = a.Default() // ALLOWED foreign-pair

var _ a.Set[val] // REFUSED foreign-value

// Cache holds a's carrier over its own T: it carries a witness of its own, kept with a's carrier.
type Cache[T a.Elem] struct{ s a.Set[T] } // ALLOWED open-t

func (c *Cache[T]) First() string { return c.s.First() }

var _ Cache[val] // REFUSED open-t-value
`

// TestShapeWitnessForeignInstantiations: another package's kept declaration is instantiated with the witness that
// package's own source names for the pair (COORD's ruling (b)): its pair witness where its instantiations emit one, its
// dynamic witness otherwise, and a declaration of this package forwarding its own T into it carries a witness of its
// own. Only what no witness can serve stays refused: a value argument, which no assembly witnesses across packages.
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
		"REFUSED foreign-value": "is not a pointer",
		"REFUSED open-t-value":  "is not a pointer",
	} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker); !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}
	}

	for _, marker := range []string{"ALLOWED foreign-dyn", "ALLOWED foreign-pair", "ALLOWED open-t"} {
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

var _ = collect(&dep2.Meta{}) // REFUSED pair-clash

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

// TestShapeWitnessForeignPointerHome: a pointer to an exported type of an imported package is witnessed in this package,
// under a pair name that carries the element's package; an unexported element and a pair-name clash are refused on their
// own lines; and a generic type holding a kept carrier over its own T is selected rather than refused for having no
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
		t.Fatal("no site was refused; the fixture holds an unexported foreign element and a pair-name clash")
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range map[string]string{
		"REFUSED foreign-unexported": "is not to a non-generic named type this package can name",
		"REFUSED pair-clash":         "would share its pair witness with *example/fph/dep.Meta",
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

	for key, owner := range shapeWitnessPairOwners {
		if key.elem != "depꓸMeta" || owner.Pkg().Path() != "example/fph/dep" {
			t.Errorf("pair %q is owned by %s.%s; want only depꓸMeta, owned by example/fph/dep", key.elem, owner.Pkg().Path(), owner.Name())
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

// TestShapeWitnessUnnamedConstraintForward: a type whose T has an UNNAMED constraint and forwards T into another
// package's carrier has no witness interface to forward, so the site is refused by name; a carrier of the same package
// whose constraint is named (Own, which makes lib declare witnesses for api.Object) does not change that. Before the
// refusal covered it, Own's presence let the site through and the conversion panicked emitting Narrow's witness slot.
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
	comparable
}] struct{ S check.Store[T] }
` + tc.own,
				"api/api.go":     shapeWitnessCrossFamilyAPI,
				"check/check.go": shapeWitnessCrossFamilyCheck,
			})

			t.Cleanup(resetShapeWitnessState)
			t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

			pkg := loadProductionForDir(t, dir)
			refusal := prepareShapeWitness(pkg)

			if refusal == nil || len(refusal.sites) != 1 {
				t.Fatalf("want exactly one refused site at Narrow's check.Store[T], got %+v", refusal)
			}

			if site := refusal.sites[0]; site.position.Line != 11 || !strings.Contains(site.text, "the type parameter T forwards a witness for") {
				t.Errorf("refused %s: %s; want line 11, the type parameter T forwards a witness for its unnamed constraint", site.position, site.text)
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

// TestShapeWitnessPairUsingsSitInsideTheNamespace: the using a pair's element methods need goes below package_info.cs's
// file-scoped namespace declaration, never with the compilation-unit directives, where the [assembly:] records name
// package classes bare and a holder namespace holding a package named like a standard one made them ambiguous (CS0104;
// the WitnessForeignConstraintAppend row's fmt sibling). The forwarder pass's directives there stay beside it; a
// whole-package write drops a using no pair needs any more, and the file reads as it did before; a merging write
// keeps the one it read before the forwarder pass took the directives out.
func TestShapeWitnessPairUsingsSitInsideTheNamespace(t *testing.T) {
	t.Cleanup(resetShapeWitnessState)

	join := func(lines []string) string { return strings.Join(lines, "\n") }

	before := []string{
		"using go;",
		"[assembly: GoImplement<named, fmt_package.Stringer>]",
		"namespace go;",
		"",
		"[GoPackage(\"main\")]",
	}

	shapeWitnessPairNamespaces["go.app"] = true
	with := applyShapeWitnessPairUsings(append([]string(nil), before...), nil)
	want := []string{"using go;", "[assembly: GoImplement<named, fmt_package.Stringer>]", "namespace go;", "", "using go.app;", "", "[GoPackage(\"main\")]"}

	if join(with) != join(want) {
		t.Fatalf("pair using written as:\n%s\nwant:\n%s", join(with), join(want))
	}

	if again := applyShapeWitnessPairUsings(append([]string(nil), with...), nil); join(again) != join(with) {
		t.Errorf("a second whole-package write moved the block:\n%s", join(again))
	}

	forwarded := []string{"namespace go.archive;", "", "using static go.archive.tar_package;", "using io = go.io_package;", "", "[GoPackage(\"tar\")]"}
	wantForwarded := []string{"namespace go.archive;", "", "using go.app;", "using static go.archive.tar_package;", "using io = go.io_package;", "", "[GoPackage(\"tar\")]"}

	if got := applyShapeWitnessPairUsings(append([]string(nil), forwarded...), nil); join(got) != join(wantForwarded) {
		t.Errorf("the forwarder pass's directives did not stay beside the pair using:\n%s", join(got))
	}

	resetShapeWitnessState()

	if unchanged := applyShapeWitnessPairUsings(append([]string(nil), forwarded...), nil); join(unchanged) != join(forwarded) {
		t.Errorf("a file with no pair using changed:\n%s", join(unchanged))
	}

	prior := shapeWitnessPairUsingLines(with)

	if merged := applyShapeWitnessPairUsings(append([]string(nil), before...), prior); join(merged) != join(with) {
		t.Errorf("a merging write with no pair of its own dropped the using it read (%v):\n%s", prior, join(merged))
	}

	if rebuilt := applyShapeWitnessPairUsings(append([]string(nil), with...), nil); join(rebuilt) != join(before) {
		t.Errorf("a whole-package write with no pair left kept the using, want the file as it was:\n%s", join(rebuilt))
	}
}
