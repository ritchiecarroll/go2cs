// shapeWitnessValuePair_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// TestShapeWitnessSelectsValueInstantiations: a generic whose method constraint an instantiation meets with a func type
// or another package's value type is witnessed, whatever its signature. One the package gives only its own types, or a
// pointer, keeps its nominal clause, so its text does not change.
func TestShapeWitnessSelectsValueInstantiations(t *testing.T) {
	const fixture = `package vps

import (
	"fmt"
	"time"
)

type Server interface{ Serve(int) int }

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

type own int

func (o own) String() string { return "own" }

type ptr struct{}

func (*ptr) String() string { return "ptr" }

func byFunc[S Server](s S) int { return s.Serve(1) }

func byForeign[S fmt.Stringer](s S) string { return s.String() }

func byInline[S interface{ String() string }](s S) string { return s.String() }

func forwards[S fmt.Stringer](s S) string { return byForward(s) }

func byForward[S fmt.Stringer](s S) string { return s.String() }

func byOwn[S fmt.Stringer](s S) string { return s.String() }

func byPointer[S fmt.Stringer](s S) string { return s.String() }

func unused[S fmt.Stringer](s S) S { return s }

func use() {
	byFunc(HandlerFunc(func(v int) int { return v }))
	byForeign(time.Second)
	byInline(time.Second)
	forwards(time.Second)
	byOwn(own(1))
	byPointer(&ptr{})
	unused(time.Second)
}
`

	if refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "vps", fixture)); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	selected := map[string]bool{}

	for object := range shapeWitnessDecls {
		selected[object.Name()] = true
	}

	for name, want := range map[string]bool{
		"byFunc": true, "byForeign": true, "byInline": true, "forwards": true, "byForward": true,
		"byOwn": false, "byPointer": false, "unused": false,
	} {
		if selected[name] != want {
			t.Errorf("%s takes a witness: %v, want %v", name, selected[name], want)
		}
	}
}

// TestShapeWitnessSelectsForeignTerms: a generic whose constraint has methods, and whose type set names a type of a package
// other than the interface's, takes a witness where the package calls it with such a type or exports it, however the
// constraint spells the methods. One whose terms the interface's own package declares, or that belong to no package, keeps
// its nominal clause.
func TestShapeWitnessSelectsForeignTerms(t *testing.T) {
	const fixture = `package terms

import (
	"io/fs"
	"time"
)

type own int64

func (o own) String() string { return "own" }

type types interface{ own | time.Duration }

type shower interface{ String() string }

type both interface {
	types
	String() string
}

type rounder[T types] interface{ Round(T) T }

func inPlace[T interface { time.Duration | ~int32; String() string }](v T) string { return v.String() }

func named[T both](v T) string { return v.String() }

func embedded[T interface { types; shower }](v T) string { return v.String() }

func self[T interface { time.Duration; rounder[T] }](v T) T { return v.Round(v) }

func theirs[T interface { fs.FileMode; IsDir() bool }](v T) bool { return v.IsDir() }

func ownTerm[T interface { own; String() string }](v T) string { return v.String() }

func tilde[T interface { ~int64; String() string }](v T) string { return v.String() }

func termsAlone[T types](v T) T { return v }

func onlyOwn[T both](v T) string { return v.String() }

func Exported[T both](v T) string { return v.String() }

func use() {
	inPlace(time.Second)
	named(time.Second)
	embedded(time.Second)
	self(time.Second)
	theirs(fs.ModeDir)
	ownTerm(own(1))
	tilde(own(1))
	termsAlone(time.Second)
	onlyOwn(own(1))
}
`

	if refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "terms", fixture)); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	selected := map[string]bool{}

	for object := range shapeWitnessDecls {
		selected[object.Name()] = true
	}

	for name, want := range map[string]bool{
		"inPlace": true, "named": true, "embedded": true, "self": true, "theirs": true, "Exported": true,
		"ownTerm": false, "tilde": false, "termsAlone": false, "onlyOwn": false,
	} {
		if selected[name] != want {
			t.Errorf("%s takes a witness: %v, want %v", name, selected[name], want)
		}
	}
}

const foreignValueConstraintLib = `package lib

import "fmt"

func Describe[S fmt.Stringer](s S) string { return through(s) }

func through[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Join[S fmt.Stringer](ss []S) (r string) {
	for _, s := range ss {
		r += s.String()
	}
	return r
}

func Pick[S fmt.Stringer](a, b S) S { _ = a.String(); return b }

func Zero[S fmt.Stringer]() string { var s S; return s.String() }

func Deep[S fmt.Stringer](s S) string { return s.String() + Zero[S]() }

func Named[S fmt.Stringer](s S) (r S) { _ = s.String(); return s }

func Makes[S fmt.Stringer](s S) string { return append(make([]S, 0), s)[0].String() }

func Filled[S fmt.Stringer](s S) string { return []S{s}[0].String() }

func Hands[S fmt.Stringer](s S) string { return Filled(s) }

func Spelled[S fmt.Stringer](s S) string { f := through[S]; return f(s) + through[S](s) }

func literal[S fmt.Stringer](s S) string { return []S{s}[0].String() }

func Hides[S fmt.Stringer](s S) string { return literal(s) }

func Gives[S fmt.Stringer](f func() S) string { return f().String() }

func Keys[S interface {
	comparable
	fmt.Stringer
}](m map[S]int) (r string) {
	for s := range m {
		r += s.String()
	}
	return r
}

func Strings[S fmt.Stringer](ss ...S) []string {
	return each(ss, func(s S) string { return s.String() })
}

func each[A, B any](xs []A, f func(A) B) (r []B) {
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}

type Keyed interface {
	comparable
	String() string
}

func Count[K Keyed](ks ...K) int {
	seen, kept := map[K]bool{}, make([]K, 0, len(ks))
	for _, k := range ks {
		if !seen[k] && k.String() != "" {
			seen[k], kept = true, append(kept, k)
		}
	}
	return len(kept)
}

func Sized[S fmt.Stringer](s S) string { ss := make([]S, 2); ss[0] = s; return ss[1].String() }

func Valued[S fmt.Stringer](s S) string { return map[string]S{}[s.String()].String() }

func Asserted[S fmt.Stringer](s S) string { _, ok := any(s.String()).(S); return fmt.Sprint(ok) }

func Boxed[S fmt.Stringer](s S) string { ss := append(make([]S, 0), s); return fmt.Sprintf("%T", ss) + s.String() }

func wrap[T any](x T) []T { return []T{x} }

func Wraps[S fmt.Stringer](s S) string { return wrap(s)[0].String() }

func Shown[S fmt.Stringer](s S) string { p := &s; return fmt.Sprintf("%T", p) + s.String() }

func Local[S fmt.Stringer](s S) string { type one struct{ v S }; o := one{s}; return o.v.String() }

func Printed[K Keyed](k K) string { m := map[K]bool{k: true}; return k.String() + fmt.Sprint(m) }

func Capped[S fmt.Stringer](s S) string { ss := make([]S, 0, 2); return ss[:cap(ss)][1].String() + s.String() }

func Cleared[S fmt.Stringer](s S) string {
	ss := append(make([]S, 0), s)
	clear(ss)
	return ss[0].String()
}

func Unset[S fmt.Stringer](s S) string { return func(S) (r S) { return }(s).String() }

type Equaler[T any] interface{ Equal(T) bool }

func IndexEq[T Equaler[T]](ts []T, t T) int {
	for i := range ts {
		if ts[i].Equal(t) {
			return i
		}
	}
	return -1
}

type ID int

func (i ID) Equal(o ID) bool { return i == o }

type StringerInt interface {
	~int64
	String() string
}

func Tag[T StringerInt](t T) string { return t.String() }
`

// TestForeignValueConstraintCallsNameTheInterface: a call that gives another package's constrained generic a value C#
// cannot make implement the constraint names the interface instead, where the callee's body cannot tell the two apart.
// The package's own type keeps the call the source spells.
func TestForeignValueConstraintCallsNameTheInterface(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvc", map[string]string{
		"lib/lib.go": foreignValueConstraintLib,
		"main.go": `package main

import (
	"time"

	"example.com/fvc/lib"
)

type own int

func (o own) String() string { return "own" }

func main() {
	println(lib.Describe(time.Second))
	println(lib.Describe(own(1)))
	println(lib.Join([]time.Month{1}))
	println(lib.Pick(time.Second, time.Hour) > 1)
	println(len(lib.Strings(time.Second)), lib.Count(time.Second), lib.Count(own(1)))
	println(lib.Makes(time.Second), lib.Spelled(time.Second))
}
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(time.Second))",
		"lib.Describe((own)1)",
		"lib.Join<fmt.Stringer>(builtin.widen<time.Month, fmt.Stringer>(slice<time.Month>([1]), elemᴛ0 => new time_MonthᴠStringer(elemᴛ0)))",
		"lib.Pick<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour))._<time.Duration>()",
		"lib.Strings<fmt.Stringer>(new time_DurationᴠStringer(time.Second))",
		"lib.Count<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Count<own, lib.KeyedΔshapeDyn<own>>((own)1)",
		"lib.Makes<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Spelled<fmt.Stringer>(new time_DurationᴠStringer(time.Second))",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s:\n%s", want, emitted)
		}
	}
}

// TestForeignValueConstraintTakesAHandedTypeParameter: a type parameter whose own constraint does not lead to the callee's
// in C# (a pointer term, or the method written out), and an interface that is not one of the constraint's C# bases, name
// the callee's interface. A type parameter under the callee's own constraint keeps the call the source spells.
func TestForeignValueConstraintTakesAHandedTypeParameter(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvh", map[string]string{
		"lib/lib.go": strings.ReplaceAll(foreignValueConstraintLib, "example.com/fvc", "example.com/fvh"),
		"named/named.go": `package named

import (
	"fmt"

	"example.com/fvh/lib"
)

type Stringish interface{ String() string }

func Name[S Stringish](s S) string { return s.String() }

func Show[T any, PT interface{ *T; fmt.Stringer }](v T) string { return lib.Describe(PT(&v)) }
`,
		"main.go": `package main

import (
	"fmt"

	"example.com/fvh/lib"
	"example.com/fvh/named"
)

type own int

func (o own) String() string { return "own" }

type text interface {
	String() string
	Extra() int
}

func Text[S interface{ String() string }](s S) string { return lib.Describe(s) }

func Same[S fmt.Stringer](s S) string { return lib.Describe(s) }

func plain(t text, s named.Stringish) string { return named.Name(t) + named.Name(s) }

type box struct{}

func (b *box) String() string { return "box" }

func main() {
	println(named.Show(box{}), Text(own(1)), Same(own(1)), plain(nil, nil))
}
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs")) + readGenerated(t, filepath.Join(dir, "named", "named.cs"))

	for _, want := range []string{
		"lib.Describe<fmt.Stringer>(((any)(Ꮡv).OrTypedNilOf())?._<fmt.Stringer>())",
		"lib.Describe<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>())",
		"{ return lib.Describe(s); }",
		"named.Name<named.Stringish>(textᴠStringish.ᐧFrom(t)) + named.Name(s)",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s:\n%s", want, emitted)
		}
	}
}

// TestForeignValueConstraintKeepsACallItsBasesSatisfy: an interface argument, or a type parameter's constraint, that
// leads to the callee's interface through its C# bases keeps the call the source spells, wherever its declaration stands.
// A constraint with the methods of two such interfaces has one of them as a base, and converts to the other.
func TestForeignValueConstraintKeepsACallItsBasesSatisfy(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvb", map[string]string{
		"lib/lib.go": strings.ReplaceAll(foreignValueConstraintLib, "example.com/fvc", "example.com/fvb"),
		"named/named.go": `package named

import "io"

type Namer interface{ String() string }

func Own[S Namer](s S) string { return s.String() }

func Read[S io.Reader](s S) int { n, _ := s.Read(nil); return n }
`,
		"main.go": `package main

import (
	"fmt"
	"io"
	"io/fs"

	"example.com/fvb/lib"
	"example.com/fvb/named"
)

type renamed fmt.Stringer

type nested interface{ renamed }

type big interface {
	String() string
	Extra() int
}

func Renamed[S renamed](r S) string { return lib.Describe(r) }

func Nested[S nested](n S) string { return lib.Describe(n) }

func Big[S big](b S) string { return lib.Describe(b) + named.Own(b) }

func reads(f fs.File, l later, c io.ReadCloser) int { return named.Read(f) + named.Read(l) + named.Read(c) }

type later interface {
	Read([]byte) (int, error)
	Close() error
}

func main() { _ = reads }
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"{ return lib.Describe(r); }",
		"{ return lib.Describe(n); }",
		"named.Read(f) + named.Read(l) + named.Read(c)",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s:\n%s", want, emitted)
		}
	}

	if bare := strings.Contains(emitted, "lib.Describe(b)"); bare == strings.Contains(emitted, "named.Own(b)") {
		t.Errorf("Big must keep the call to the one interface its constraint is in C#, and convert for the other:\n%s", emitted)
	}
}

// foreignValueOpenBodies holds the bodies the Known issues entry names: the interface would not answer as the value does
// there, and the function takes no witness.
const foreignValueOpenBodies = `package lib

import (
	"slices"

	"example.com/fvo/util"
)

func Has[K Keyed](ks []K, k K) bool { return slices.Contains(ks, k) && k.String() != "" }

func At[K Keyed](ks []K, k K) int { _ = k.String(); return slices.Index(ks, k) }

func Expr[K Keyed](k K) string { f := K.String; return f(k) }

func Is[K Keyed](k K, v any) string {
	switch v.(type) {
	case K:
		return k.String()
	}
	return "other"
}

func Blank[K Keyed](k K) bool { return k == util.Zero[K]() || k.String() == "" }
`

// TestForeignValueConstraintOpenShapes pins docs/KnownIssues.md, "A few calls that give another package's generic a
// value type do not build". The callee's signature puts its type parameter inside a func type, or its body is one of
// foreignValueOpenBodies, so the interface would not answer as the value does: the call keeps the source's type argument,
// which C# rejects (CS0315). A type term admits no interface. When one of these changes, retire its line there. A callee that observes a zero value of its type parameter
// or asserts to it takes a shape witness, and so does one whose signature puts it inside a map, whose constraint names it,
// or whose body makes a slice, a map or a channel of it or shows a type that holds it, itself or through another generic
// (shapeWitness.go): the call names that package's dynamic witness, which builds. A func type has no method set for that
// one, so a call gives it a pair of its own package. The generic as a value makes the call the interface takes.
func TestForeignValueConstraintOpenShapes(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvo", map[string]string{
		"lib/lib.go":   strings.ReplaceAll(foreignValueConstraintLib, "example.com/fvc", "example.com/fvo"),
		"lib/open.go":  foreignValueOpenBodies,
		"util/util.go": "package util\n\nfunc Zero[T any]() T { var z T; return z }\n",
		"main.go": `package main

import (
	"time"

	"example.com/fvo/lib"
)

type name func() string

func (n name) String() string { return n() }

func main() {
	println(lib.Zero[time.Duration]())
	println(lib.Deep(time.Second))
	println(lib.Named(time.Second) > 1)
	println(lib.Keys(map[time.Duration]int{}))
	println(lib.Makes(time.Second))
	println(lib.Filled(time.Second), lib.Hands(time.Second))
	println(lib.Hides(time.Second))
	println(lib.Wraps(time.Second), lib.Shown(time.Second), lib.Local(time.Second))
	println(lib.Hides(name(func() string { return "n" })))
	println(lib.Gives(func() time.Duration { return 1 }))
	println(lib.Sized(time.Second), lib.Valued(time.Second), lib.Asserted(time.Second), lib.Boxed(time.Second))
	println(lib.Printed(time.Second), lib.Capped(time.Second), lib.Cleared(time.Second), lib.Unset(time.Second))
	println(lib.IndexEq([]lib.ID{1, 2}, 2), lib.Tag(time.Duration(3)))
	f := lib.Describe[time.Duration]
	println(f(1))
	println(lib.Has([]time.Duration{1}, time.Second), lib.At([]time.Duration{1}, time.Second))
	println(lib.Expr(time.Second), lib.Is(time.Second, 1), lib.Blank(time.Second))
}
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"lib.Zero<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>()",
		"lib.Deep<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second) > 1",
		"lib.Keys<time.Duration, lib.Keys_SΔshapeDyn<time.Duration>>(new map<time.Duration, nint>",
		"lib.Makes<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Filled<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Hands<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Hides<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Wraps<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Shown<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Local<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Sized<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Valued<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Asserted<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Boxed<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Cleared<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Capped<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Unset<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Hides<name, nameᴠlibꓸfmtꓸStringerΔshape>(",
		"lib.Gives(",
		"lib.Has(slice<time.Duration>([1]), time.Second)", "lib.At(slice<time.Duration>([1]), time.Second)",
		"lib.Expr(time.Second)", "lib.Is(time.Second, (nint)1)", "lib.Blank(time.Second)",
		"lib.Printed<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.IndexEq<lib.ID, lib.EqualerΔshapeOf<lib.ID, lib.ID>>(slice<lib.ID>([1, 2]), (lib.ID)2)", "lib.Tag((time.Duration)3)",
		"(time.Duration ᴛ0) => lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s; if this call now converts, retire its line in docs/KnownIssues.md:\n%s", want, emitted)
		}
	}
}

// TestShapeWitnessPointerToWitnessedGeneric pins the witness of a pointer to a generic type that takes shape witnesses itself:
// the constraint's dynamic witness, except under a constraint with an unexported method, which stays refused.
func TestShapeWitnessPointerToWitnessedGeneric(t *testing.T) {
	const fixture = `package pwg

type item[T any] interface {
	Hash() int
	Equals(T) bool
}

type comparator[T any] interface{ Compare(a, b T) %s }

type equal[T item[T]] struct{ calls int }

func (e *equal[T]) Compare(a, b T) bool { return a.Equals(b) }
%s
type store[T any, C comparator[T]] struct {
	cmp C
	vs  []T
}

func (s *store[T, C]) has(v T) bool {
	for _, have := range s.vs {
		if s.cmp.Compare(have, v) {
			return true
		}
	}
	return false
}

type word struct{ s string }

func (w *word) Hash() int           { return len(w.s) }
func (w *word) Equals(o *word) bool { return w.s == o.s }

func use() bool {
	s := &store[*word, *equal[*word]]{cmp: &equal[*word]{}}
	return s.has(&word{"a"})
}
`

	if refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "pwg", fmt.Sprintf(fixture, "bool", ""))); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	selected := map[string]bool{}

	for object := range shapeWitnessDecls {
		selected[object.Name()] = true
	}

	if !selected["store"] || !selected["equal"] {
		t.Errorf("store and equal both take a shape witness, selected: %v", selected)
	}

	refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "pwgu", fmt.Sprintf(fixture, "bool; mark()", "\nfunc (e *equal[T]) mark() {}\n")))

	if refusal == nil || !strings.Contains(refusal.sites[0].text, "takes shape witnesses itself") {
		t.Errorf("a constraint with an unexported method is refused, got %v", refusal)
	}
}

// TestShapeWitnessSelectsStructuralInterfaces: a generic instantiated at an interface that has the constraint's methods without
// embedding it is witnessed. One instantiated at the constraint itself, or at an interface that embeds it, keeps its clause.
func TestShapeWitnessSelectsStructuralInterfaces(t *testing.T) {
	const fixture = `package sif

type Lener interface{ Len() int }

type embeds interface {
	Lener
	At(int) string
}

type nested interface{ embeds }

type list interface {
	Len() int
	At(int) string
}

func byMethods[T Lener](x T) int { return x.Len() }

func byInline[T interface{ Len() int }](x T) int { return x.Len() }

func double[T interface{ Len() int }](x T) int { return byForward(x) }

func byForward[T Lener](x T) int { return x.Len() }

func byItself[T Lener](x T) int { return x.Len() }

func byEmbedding[T Lener](x T) int { return x.Len() }

func anyList[T any](x T) T { return x }

func byFuncResult[T Lener](f func() T) int { return f().Len() }

func use(l Lener, e embeds, n nested, x list) {
	byMethods(x)
	byInline(x)
	double(x)
	byItself(l)
	byEmbedding(e)
	byEmbedding(n)
	anyList(x)
	byFuncResult(func() list { return x })
}
`

	if refusal := prepareShapeWitness(loadShapeWitnessFixture(t, "sif", fixture)); refusal != nil {
		t.Fatalf("refused %d site(s):\n%s", len(refusal.sites), refusal.Error())
	}

	selected := map[string]bool{}

	for object := range shapeWitnessDecls {
		selected[object.Name()] = true
	}

	for name, want := range map[string]bool{"byMethods": true, "byInline": true, "double": true, "byForward": true, "byItself": false, "byEmbedding": false, "anyList": false, "byFuncResult": false} {
		if selected[name] != want {
			t.Errorf("%s selected = %v, want %v", name, selected[name], want)
		}
	}

	for _, name := range shapeWitnessPredictedLifts {
		if strings.HasPrefix(name, "@") {
			t.Errorf("the lift of an in-place constraint is predicted as %s, which is part of longer names", name)
		}
	}
}
