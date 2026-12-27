// shapeWitnessForeignEmbed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"slices"
	"strings"
	"testing"
)

// TestShapeWitnessInheritsAForeignEmbed: a constraint that embeds another package's interface hands its witness on to a
// function under that interface alone, so its witness interface inherits the one this package declares for it. It did so
// for the package's own interfaces only, and the call did not build (CS0314): row WitnessOfAForeignEmbed.
func TestShapeWitnessInheritsAForeignEmbed(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	info := convertRootAttributeFixture(t, t.TempDir(), `package main

import (
	"fmt"
	"net"
)

type Entity interface {
	ID() int
	fmt.Stringer
}

type user struct{ id int }

func (u *user) ID() int         { return u.id }
func (u *user) String() string  { return "u" }
func (u *user) Error() string   { return "e" }
func (u *user) Timeout() bool   { return false }
func (u *user) Temporary() bool { return false }

func texts[S fmt.Stringer](xs []S) string { return xs[0].String() }
func errs[E error](xs []E) string         { return xs[0].Error() }
func list[E Entity](xs []E) string        { return fmt.Sprint(xs[0].ID(), texts(xs)) }
func nets[N net.Error](xs []N) string     { return fmt.Sprint(xs[0].Timeout(), errs(xs)) }

func main() {
	us := []*user{{1}}
	fmt.Println(list(us), nets(us))
}
`)

	for _, want := range []string{
		"interface EntityΔshape<T> : fmtꓸStringerΔshape<T> { static abstract nint ID(T self); }",
		"interface netꓸErrorΔshape<T> : errorΔshape<T> { static abstract bool Temporary(T self); static abstract bool Timeout(T self); }",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs lacks %q:\n%s", want, info)
		}
	}
}

// TestShapeWitnessTestVariantOfAForeignEmbed: production declares the witness interface of its constraint, and only a test
// file has a function under the interface that constraint embeds. Production's assembly cannot inherit a base the tests
// declare, so a function of the tests takes a witness parameter for it. A constraint of the tests' own inherits both.
func TestShapeWitnessTestVariantOfAForeignEmbed(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, `package chk

import "fmt"

type Entity interface {
	ID() int
	fmt.Stringer
}

func IDs[E Entity](xs []E) int { return xs[0].ID() }
`, `package chk

import (
	"fmt"
	"testing"
)

type item struct{}

func (*item) ID() int        { return 1 }
func (*item) String() string { return "" }
func (*item) More() string   { return "" }

type wide interface {
	Entity
	More() string
}

func texts[S fmt.Stringer](xs []S) string { return xs[0].String() }
func both[E Entity](xs []E) string        { return fmt.Sprint(IDs(xs), texts(xs)) }
func every[W wide](xs []W) string         { return xs[0].More() + xs[0].String() + both(xs) + texts(xs) }

func TestBoth(t *testing.T) {
	_ = every([]*item{{}}) + both([]*item{{}})
}
`, "package chk_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")

	internalTest, section := files["chk_test.cs"], shapeWitnessSectionOf(files[internalTestPackageInfoFileName])

	for _, want := range []string{
		"both<E, EΔEntity, EΔStringer>(slice<E> xs)",
		"texts<E, EΔStringer>(xs)",
		"both<W, WΔwide, WΔwide>(xs)",
		"both<ж<item>, itemжEntityΔshape, itemжfmtꓸStringerΔshape>(",
	} {
		if !strings.Contains(internalTest, want) {
			t.Errorf("the test file lacks %q:\n%s", want, internalTest)
		}
	}

	if want := "interface wideΔshape<T> : EntityΔshape<T>, fmtꓸStringerΔshape<T> { static abstract @string More(T self); new static abstract @string String(T self); }"; !strings.Contains(section, want) {
		t.Errorf("the variant's section lacks %q:\n%s", want, section)
	}
}

// TestShapeWitnessGivesWayToAnAliasConstraint: no witness is written for an alias of an interface without a name, so a function
// that hands its []T to one under such a constraint, or takes one itself and hands it to a function under an ordinary one,
// keeps its C# constraint, and so do the functions joined to it by the hand-over. #80 selected them, and the package was
// refused (GO2CS2013), which 1.26.12.1 converted: row AliasConstraintHandedOn. A function beside them is selected as before.
func TestShapeWitnessGivesWayToAnAliasConstraint(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "aliased", `package aliased

type Messager = interface{ Message() string }
type Named interface{ Message() string }
type Wide = interface {
	Named
	ID() int
}
type Entity interface {
	Messager
	ID() int
}
type Spelled interface {
	Message() string
	ID() int
}

func Join[S Messager](xs []S) string { return xs[0].Message() }
func List[E Entity](xs []E) string   { return Join(xs) }
func Two[E Entity](xs []E) string    { return List(xs) }

func names[S Named](xs []S) string { return xs[0].Message() }
func Under[E Wide](xs []E) string  { return names(xs) }

// Written embeds nothing: its old form does not build (CS0314), so it stays selected, and is refused by name.
func Written[E Spelled](xs []E) string { return Join(xs) }

func Beside[E Entity](xs []E) string { return first(xs) }
func first[E Entity](xs []E) string  { return xs[0].Message() }

// Kept returns the slice's own type, which asks for a witness on another ground: it does not give way.
func Kept[E Entity](xs []E) map[int]E { return map[int]E{len(Join(xs)): xs[0]} }
`)

	var selected []string

	for object := range computeShapeWitnessSelection(pkg) {
		selected = append(selected, object.Name())
	}

	slices.Sort(selected)

	if want := []string{"Beside", "Kept", "Written", "first"}; !slices.Equal(selected, want) {
		t.Errorf("selected %v, want %v", selected, want)
	}
}
