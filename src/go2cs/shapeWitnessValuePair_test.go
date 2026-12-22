// shapeWitnessValuePair_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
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

func Hands[S fmt.Stringer](s S) string { return Makes(s) }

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
}
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(time.Second))",
		"lib.Describe((own)1)",
		"lib.Join<fmt.Stringer>(builtin.widen<time.Month, fmt.Stringer>(slice<time.Month>([1]), elemᴛ0 => new time_MonthᴠStringer(elemᴛ0)))",
		"lib.Pick<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour))._<time.Duration>()",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s:\n%s", want, emitted)
		}
	}
}

// TestForeignValueConstraintOpenShapes pins docs/KnownIssues.md, "A few calls that give another package's generic a
// value type do not build". The callee's signature puts its type parameter inside a func type, so the interface would not
// answer as the value does: the call keeps the source's type argument, which C# rejects (CS0315). When it changes, retire
// its line there. A callee that observes a zero value of its type parameter takes a shape witness, and so does one whose
// signature puts it inside a map, or whose body makes a slice of it, itself or through a function that no other package
// can name (shapeWitness.go): the call names that package's dynamic witness, which builds. A func type has no method set
// for that one, so a call gives it a pair of its own package. The generic as a value makes the call the interface takes.
func TestForeignValueConstraintOpenShapes(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvo", map[string]string{
		"lib/lib.go": strings.ReplaceAll(foreignValueConstraintLib, "example.com/fvc", "example.com/fvo"),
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
	println(lib.Hands(time.Second))
	println(lib.Hides(time.Second))
	println(lib.Hides(name(func() string { return "n" })))
	println(lib.Gives(func() time.Duration { return 1 }))
	f := lib.Describe[time.Duration]
	println(f(1))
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
		"lib.Hands<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Hides<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Hides<name, nameᴠlibꓸfmtꓸStringerΔshape>(",
		"lib.Gives(",
		"(time.Duration ᴛ0) => lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s; if this call now converts, retire its line in docs/KnownIssues.md:\n%s", want, emitted)
		}
	}
}
