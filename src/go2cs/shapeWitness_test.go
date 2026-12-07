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

func ViaForeign[T fmt.Stringer](s T) []T { s.String(); return nil } // NOT foreign constraint

func onlyValue[T Script](s T) []T { s.Text(); return nil } // NOT only a nominal instantiation

var _ = onlyValue(mem{})

func ExportedNominal[T Script](s T) []T { s.Text(); return nil } // SELECTED exported (stage 2, ii-all), used only nominally

var _ = ExportedNominal(mem{})

func keptByPointer[T Script](s T) []T { s.Text(); helperText(s); idOf(s); return nil } // SELECTED pointer instantiation

func helperText[T Script](s T) string { return s.Text() } // SELECTED downward

func idOf[T Script](s T) T { return s } // NOT elided clause

var _ = keptByPointer(&file{})
`

// One site per GO2CS2013 refusal of stage 1, each on its own marked line, and a witnessed site that must not be refused.
const shapeWitnessRefusalFixture = `package swr

import (
	"fmt"
	"strings"
)

type writer interface{ WriteString(string) (int, error) }

func collect[T writer](x T) []T { x.WriteString("x"); return []T{x} }

func foreignPair() []*strings.Builder { return collect(&strings.Builder{}) } // WITNESSED dynamic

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
	var n Named = x // REFUSED to-interface
	return []T{x}, n
}

var _, _ = boxed(&item{})

func allowed[T Named](x T) []T { x.Name(); return []T{x} }

var _ = allowed(&item{}) // ALLOWED

type stringish interface{ String() string }

type tag struct{ s string }

func (t *tag) String() string { return t.s }

func ext[U fmt.Stringer](u U) string { return u.String() }

func labels[T stringish](x T) []T {
	_ = x.String()
	_ = ext(x) // REFUSED onward
	return []T{x}
}

var _ = labels(&tag{})

type Box[T Named] struct{ v T }

func (b Box[T]) Get() Named { return b.v } // REFUSED non-carrier

var _ Box[*item]

func closure[T Named](x T) []T {
	x.Name()
	go func() {
		var n Named = x // REFUSED funclit
		_ = n
	}()
	return []T{x}
}

var _ = closure(&item{})

func positions[T Named](x T, ch chan Named) []T {
	x.Name()
	_ = []Named{x} // REFUSED composite
	ch <- x // REFUSED send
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
// hands its T to (DOWNWARD), and (stage 2, ruling ii-all) an EXPORTED declaration instantiated only nominally, since an
// importer may instantiate it with a pointer -- and none of the NOT
// ones: a plain parameter, a self-referential, inline or foreign constraint (each EXPORTED, so P3's predicate keeps it
// and only its own rule can exclude it), an UNEXPORTED declaration instantiated only nominally, a helper whose clause is
// elided (its T binds the box as it is). Each NOT line is a red arm of its own (safety floor 13): loosen its rule and its name joins the set.
func TestShapeWitnessSelection(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "sw", shapeWitnessSelectionFixture)
	selection := computeShapeWitnessSelection(pkg)

	var got []string

	for object, decl := range selection {
		got = append(got, fmt.Sprintf("%s carrier=%v", object.Name(), decl.carrier))
	}

	sort.Strings(got)

	want := []string{"ExportedNominal carrier=true", "GHolder carrier=false", "GIndex carrier=false", "Index carrier=true", "Span carrier=false", "Spans carrier=true", "forward carrier=true", "helperText carrier=true", "keptByPointer carrier=true"}

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("selected %v\nwant     %v", got, want)
	}
}

// TestShapeWitnessRefusalsFireBySite: each stage-1 limit refuses (GO2CS2013) on exactly its own line, with its reason,
// and a witnessed site stage 1 places is not refused.
func TestShapeWitnessRefusalsFireBySite(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swr", shapeWitnessRefusalFixture)
	refusal := prepareShapeWitness(pkg)

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds one site per stage-1 limit")
	}

	reasons := map[string]string{
		"REFUSED method-value": "needs a witness delegate",
		"REFUSED to-interface": "converts to the interface",
		"REFUSED onward":       "keeps its C# constraint",
		"REFUSED non-carrier":  "converts to the interface",
		"REFUSED funclit":      "converts to the interface",
		"REFUSED composite":    "converts to the interface",
		"REFUSED send":         "converts to the interface",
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

	// Stage 2: a pointer to another package's type takes the dynamic witness and is no longer refused.
	for _, marker := range []string{"// ALLOWED", "// WITNESSED dynamic"} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessRefusalFixture, marker); got[line] != "" {
			t.Errorf("the witnessed site at line %d (%s) was refused", line, marker)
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

// Package a witnesses Set (its own pointer instantiation). Stage 2: the importing package instantiates a.Set with its own
// pointer through a's dynamic witness and takes a carrier value whose witness a owns; it still refuses, by name, a written
// instantiation whose argument has no witness form and a carrier value whose witness cannot be placed (findings 7, 9).
const shapeWitnessForeignA = `package a

type Elem interface{ Name() string }

type Item struct{ n string }

func (i *Item) Name() string { return i.n }

type Set[T Elem] struct{ all []T }

func (s *Set[T]) First() string { return s.all[0].Name() }

var _ Set[*Item]

func Default() Set[*Item] { return Set[*Item]{} }

type Other interface{ Name() string }

func Others() Set[Other] { return Set[Other]{} }
`

const shapeWitnessForeignRoot = `package swf

import "example/swf/a"

type mine struct{}

func (*mine) Name() string { return "" }

type local interface{ Name() string }

var _ a.Set[*mine] // WITNESSED foreign-dynamic

var d = a.Default() // WITNESSED foreign-owned

var _ a.Set[local] // REFUSED foreign-decl

var o = a.Others() // REFUSED foreign-flow
`

// TestShapeWitnessForeignRefusals: another package's witness declaration is witnessed where its argument has a witness
// form (dynamic for this package's pointer, the owner's pair for the owner's), and refused by name where it is instantiated
// with an argument that has none, or where a carrier value arrives whose witness cannot be placed.
func TestShapeWitnessForeignRefusals(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/swf\n\ngo 1.23\n",
		"swf.go": shapeWitnessForeignRoot,
		"a/a.go": shapeWitnessForeignA,
	})

	t.Cleanup(resetShapeWitnessState)
	t.Cleanup(func() { shapeWitnessForeign = map[string]map[types.Object]*shapeWitnessDecl{} })

	pkg := loadProductionForDir(t, dir)
	refusal := prepareShapeWitness(pkg)

	if refusal == nil {
		t.Fatal("no site was refused; the fixture instantiates a foreign witness declaration and takes a foreign carrier's value")
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range map[string]string{
		"REFUSED foreign-decl": "is declared outside the constraint's package example/swf/a",
		"REFUSED foreign-flow": "a shape-witness carrier of another package, reaches this package and its witness cannot be placed",
	} {
		line := shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for _, marker := range []string{"WITNESSED foreign-dynamic", "WITNESSED foreign-owned"} {
		if line := shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker); got[line] != "" {
			t.Errorf("line %d (%s) was refused: %s", line, marker, got[line])
		}

		delete(got, shapeWitnessFixtureLine(t, shapeWitnessForeignRoot, marker))
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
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
