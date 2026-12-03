// tupleSpreadIface_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the interface boundary of a multi-value spread (spreadResultForParam, typedNilInterfaceBoxing.go): each result
// of `use(pair())` converts into its parameter as the same value written as a direct argument does. A pointer into
// `any` takes the typed-nil accessor, a pointer into fmt.Stringer its adapter, a type-parameter result OrTypedNilOf and
// an erased pointer-core result the pointer's accessor; a go or defer thunk's components convert the same way. The
// spread passed its temps bare, so a nil *T reached `any` as Go's nil interface and a *T reached fmt.Stringer as the
// box itself (CS1503). The behavioral project TupleSpreadIntoCall runs the same shapes against go.

package main

import (
	"regexp"
	"testing"
)

const tupleSpreadIfaceFixture = `package main

import "fmt"

type tn struct{ n int }

func (p *tn) String() string { return "tn" }

func twoNil() (*tn, *tn) { return nil, &tn{n: 2} }

func twoAny() (any, any) { return nil, 1 }

func two() (int, int) { return 1, 2 }

func nTwo(a, b any) string { return fmt.Sprint(a, b) }

func sTwo(a, b fmt.Stringer) string { return a.String() + b.String() }

func add(a, b int) int { return a + b }

func pairU[U any](u U) (U, U) { return u, u }

func spreadU[U any](u U) string { return nTwo(pairU(u)) }

func pairP[T any, P interface{ *T }](p P) (P, P) { return p, nil }

func spreadP[T any, P interface{ *T }](p P) string { return nTwo(pairP(p)) }

func show(a any, b fmt.Stringer) { fmt.Println(a, b) }

func deferred() {
	defer show(twoNil())
}

func main() {
	fmt.Println(nTwo(twoNil()))
	fmt.Println(fmt.Sprint(twoNil()))
	fmt.Println(sTwo(twoNil()))
	fmt.Println(nTwo(twoAny()))
	fmt.Println(add(two()))
	fmt.Println(spreadU[*tn](nil), spreadP(&tn{}))
	deferred()
}
`

func TestTupleSpreadIntoInterfaceConvertsEachResult(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, tupleSpreadIfaceFixture)

	for name, want := range map[string]string{
		// A pointer result into an `any` parameter and into the variadic ...any: the typed-nil accessor.
		"anyParam": `nTwo\(ᴛ\d+\.OrTypedNil\(\), ᴛ\d+\.OrTypedNil\(\)\)`,
		"variadic": `fmt\.Sprint\(ᴛ\d+\.OrTypedNil\(\), ᴛ\d+\.OrTypedNil\(\)\)`,
		// A pointer result into a non-empty interface: the pointer's adapter.
		"stringer": `sTwo\(new tnжStringer\(ᴛ\d+\), new tnжStringer\(ᴛ\d+\)\)`,
		// Through a generic body: a type-parameter result decides per type argument, an erased P is the pointer's box.
		"typeParam": `return nTwo\(\(ᴛ\d+\)\.OrTypedNilOf\(\), \(ᴛ\d+\)\.OrTypedNilOf\(\)\);`,
		"erasedP":   `return nTwo\(ᴛ\d+\.OrTypedNil\(\), ᴛ\d+\.OrTypedNil\(\)\);`,
		// A deferred spread: the thunk converts each component at invoke time.
		"deferred": `defer\(ᴛ1 => show\(ᴛ1\.Item1\.OrTypedNil\(\), new tnжStringer\(ᴛ1\.Item2\)\), twoNil\(\), ref ᒐ\);`,
		// Controls: results already `any`, and int results into int parameters, pass bare.
		"anyIdentical": `nTwo\(ᴛ\d+, ᴛ\d+\)`,
		"nonInterface": `add\(ᴛ\d+, ᴛ\d+\)`,
	} {
		if !regexp.MustCompile(want).MatchString(cs) {
			t.Errorf("%s: want %s in:\n%s", name, want, cs)
		}
	}

	// Exactly the six interface spreads carry a conversion; the two controls are the only bare nTwo/add spreads.
	if bare := len(regexp.MustCompile(`(nTwo|add|sTwo|fmt\.Sprint)\(ᴛ\d+, ᴛ\d+\)`).FindAllString(cs, -1)); bare != 2 {
		t.Errorf("want 2 bare spreads (the controls), got %d:\n%s", bare, cs)
	}
}
