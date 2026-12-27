// shapeWitnessForeignEmbed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestShapeWitnessInheritsAForeignEmbed: a generic type whose constraint embeds another package's interface hands its witness
// on to a function under that interface alone, so its witness interface inherits the one this package declares for it. It did
// so for the package's own interfaces only, and the call did not build (CS0314): row WitnessOfAForeignEmbed.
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

type store[E Entity] struct{ xs []E }
type nets[N net.Error] struct{ xs []N }

func (s *store[E]) list() string { return fmt.Sprint(s.xs[0].ID(), texts(s.xs)) }
func (n *nets[N]) list() string  { return fmt.Sprint(n.xs[0].Timeout(), errs(n.xs)) }

func main() {
	us := []*user{{1}}
	fmt.Println((&store[*user]{us}).list(), (&nets[*user]{us}).list())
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
// declare, so a generic type of the tests takes a witness parameter for it. A constraint of the tests' own inherits both.
func TestShapeWitnessTestVariantOfAForeignEmbed(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, `package chk

import "fmt"

type Entity interface {
	ID() int
	fmt.Stringer
}

type Box[E Entity] struct{ XS []E }

func (b *Box[E]) ID() int { return b.XS[0].ID() }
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

type pair[E Entity] struct{ xs []E }
type wides[W wide] struct{ xs []W }

func (p *pair[E]) both() string   { return fmt.Sprint((&Box[E]{p.xs}).ID(), texts(p.xs)) }
func (w *wides[W]) every() string { return w.xs[0].More() + w.xs[0].String() + texts(w.xs) }

func TestBoth(t *testing.T) {
	_ = (&wides[*item]{[]*item{{}}}).every() + (&pair[*item]{[]*item{{}}}).both()
}
`, "package chk_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")

	internalTest, section := files["chk_test.cs"], shapeWitnessSectionOf(files[internalTestPackageInfoFileName])

	for _, want := range []string{
		"partial struct pair<E, EΔEntity, EΔStringer>",
		"texts<E, EΔStringer>(p.xs)",
		"texts<W, WΔwide>(w.xs)",
		"new pair<ж<item>, itemжEntityΔshape, itemжfmtꓸStringerΔshape>(",
	} {
		if !strings.Contains(internalTest, want) {
			t.Errorf("the test file lacks %q:\n%s", want, internalTest)
		}
	}

	if want := "interface wideΔshape<T> : EntityΔshape<T>, fmtꓸStringerΔshape<T> { static abstract @string More(T self); new static abstract @string String(T self); }"; !strings.Contains(section, want) {
		t.Errorf("the variant's section lacks %q:\n%s", want, section)
	}
}
