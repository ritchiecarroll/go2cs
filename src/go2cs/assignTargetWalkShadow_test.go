// assignTargetWalkShadow_test.go - Gbtc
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

// Every statement that assigns through a TARGET must give the target's idents their shadow renames: a regular `=`,
// a range statement with `=`, and a select receive with `=`. The variable analysis walked the target chain only for
// a regular `=`, and that walk stopped at any node kind it had no case for. So a select receive into `s[2]`, a range
// into `s[i]` or `s[:4][3]`, and a regular `=` whose chain held an address-of, a receive or a composite literal all
// kept the raw name of a shadowed variable and bound the ENCLOSING one, a silent wrong bind. One helper now walks the
// target for all three statements, and its default arm visits any other node whole. The controls are the range KEY
// into an index (lowered through a temporary, already renamed) and `++` through an address-of (IncDecStmt, its own
// walk).
func TestEveryAssignmentTargetShapeTakesTheShadowRename(t *testing.T) {
	isolateConverterPathGlobals(t)

	lines := convertWithoutComments(t, `package main

import "fmt"

type rec struct{ n int }

func main() {
	s := make([]int, 4)
	i := 0
	r := make([]rec, 4)
	ch := make(chan *rec, 1)
	p := &rec{}
	{
		s := make([]int, 4)
		i := 1
		c := make(chan int, 2)
		select {
		case s[2] = <-c:
		}
		select {
		case s[i] = <-c:
		}
		for _, s[i] = range []int{7, 8} {
		}
		for _, s[:4][3] = range []int{9} {
		}
		for s[0] = range []int{0, 0, 0} {
		}
		r := make([]rec, 4)
		(&r[0]).n = 1
		*(&r[:4][3]) = rec{5}
		(&r[1]).n++
		ch := make(chan *rec, 1)
		(<-ch).n = 2
		p := &rec{}
		[]*rec{p}[0].n = 3
		fmt.Println(s, i, r, len(ch), p.n)
	}
	fmt.Println(s, i, r, len(ch), p.n)
}
`)

	body := strings.Join(lines, "\n")
	t.Logf("%s", body)

	for _, want := range []string{
		"ꟷᐳ(out sΔ1[2])",                       // a select receive into an index
		"ꟷᐳ(out sΔ1[iΔ1])",                     // a select receive into an index that is itself shadowed
		"sΔ1[iΔ1] = vᴛ1;",                      // a range value into a shadowed index
		"sΔ1[..4][3] = vᴛ2;",                   // a range value through a slice
		"sΔ1[0] = iᴛ1;",                        // the control: a range key into an index
		"(Ꮡ(rΔ1, 0)).n = 1;",                   // an address-of in the chain
		"(Ꮡ(rΔ1[..4], 3)).Value = new rec(5);", // a dereference of an address-of through a slice
		"(Ꮡ(rΔ1, 1)).n++;",                     // the control: ++ through an address-of
		"(ᐸꟷ(chΔ1)).n = 2;",                    // a receive in the chain
		"slice<ж<rec>>([pΔ1])[0].n = 3;",       // a composite literal in the chain
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the emission does not hold %q", want)
		}
	}

	for _, unwanted := range []string{
		"(out s[2])", "(out s[i])", "(out sΔ1[i])", "sΔ1[i] = vᴛ1;", " s[..4][3] = vᴛ2;",
		"(Ꮡ(r, 0))", "(Ꮡ(r[..4], 3))", "(ᐸꟷ(ch)).n = 2;", "([p])[0].n = 3;",
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("the emission holds %q: the target binds an enclosing variable", strings.TrimSpace(unwanted))
		}
	}
}
