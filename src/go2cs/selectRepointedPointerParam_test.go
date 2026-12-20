// selectRepointedPointerParam_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a select case that receives INTO a deref-aliased pointer: `case p = <-ch:` on a `*T`
// parameter, or on a pointer receiver the method repoints. The parameter is the box `Ꮡp`, aliased
// by `ref var p = ref Ꮡp.DerefOrNull()`, and the case bound the ALIAS: `chᴛ1.ꟷᐳ(out p)` handed a
// `ref point` slot to an `out ж<point>` (CS1503), and had it compiled it would have written the
// received pointer over the caller's pointee. The case now receives into the box and re-aliases
// first in the clause body, the form a plain `p = <-ch` already takes.

package main

import (
	"strings"
	"testing"
)

const selectRepointedPointerParamSource = `package main

import "fmt"

type point struct{ x int }

type ring struct {
	v    int
	next *ring
}

func recvInto(p *point, ch chan *point) *point {
	select {
	case p = <-ch:
	}
	return p
}

func recvOk(p *point, ch chan *point) (*point, bool) {
	var ok bool
	select {
	case p, ok = <-ch:
	}
	return p, ok
}

func (r *ring) advance(ch chan *ring) int {
	select {
	case r = <-ch:
	}
	return r.v
}

func inClosure(p *point, ch chan *point) *point {
	f := func() {
		select {
		case p = <-ch:
		}
	}
	f()
	return p
}

func defined(ch chan *point) *point {
	var p *point
	select {
	case p = <-ch:
	}
	return p
}

func main() {
	ch := make(chan *point, 1)
	ch <- &point{2}
	fmt.Println(recvInto(&point{1}, ch).x)
	ch <- &point{2}
	q, ok := recvOk(&point{1}, ch)
	fmt.Println(q.x, ok)
	rc := make(chan *ring, 1)
	rc <- &ring{v: 2}
	fmt.Println((&ring{v: 1}).advance(rc))
	ch <- &point{2}
	fmt.Println(inClosure(&point{1}, ch).x)
	ch <- &point{2}
	fmt.Println(defined(ch).x)
}
`

func TestSelectReceiveRepointsADerefAliasedPointer(t *testing.T) {
	isolateConverterPathGlobals(t)
	lines := convertWithoutComments(t, selectRepointedPointerParamSource)
	emitted := strings.Join(lines, "\n")

	for _, c := range []struct {
		name, want, not string
	}{
		{"a pointer parameter", "case 0 when chᴛ1.ꟷᐳ(out Ꮡp): {\n        p = ref Ꮡp.DerefOrNull();", "ref Ꮡp.DerefOrNull();\n\n    var chᴛ1 = ch;\n    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {\n    case 0 when chᴛ1.ꟷᐳ(out p):"},
		{"a pointer parameter with ok", "case 0 when chᴛ1.ꟷᐳ(out Ꮡp, out ok): {\n        p = ref Ꮡp.DerefOrNull();", "ꟷᐳ(out p, out ok)"},
		{"a repointed pointer receiver", "case 0 when chᴛ1.ꟷᐳ(out Ꮡr): {\n        r = ref Ꮡr.DerefOrNull();", "ꟷᐳ(out r)"},
	} {
		if !strings.Contains(emitted, c.want) {
			t.Errorf("%s: want %q", c.name, c.want)
		}

		if strings.Contains(emitted, c.not) {
			t.Errorf("%s: still %q, the value alias", c.name, c.not)
		}
	}

	// Controls: a parameter a func literal repoints has no alias (its box is the parameter), and a pointer
	// local is its own box; both keep the direct `out`, with no re-alias.
	for _, want := range []string{"inClosure(ж<point> p, channel<ж<point>> ch)", "case 0 when chᴛ1.ꟷᐳ(out p): {\n            break;", "case 0 when chᴛ1.ꟷᐳ(out p): {\n        break;"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("want %q", want)
		}
	}

	// Three entry aliases and three clause re-aliases; the closure and the local add none.
	if got := strings.Count(emitted, "= ref Ꮡ"); got != 6 {
		t.Errorf("want 6 alias binds, got %d", got)
	}

	if t.Failed() {
		t.Logf("emitted:\n%s", emitted)
	}
}
