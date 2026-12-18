// selectReceiveConvertedTarget_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a select case that receives into an existing target whose type differs from the one it
// receives: a `chan np` (`type np *node`) into a `*node`, a `chan *myErr` into an `error`, the ok
// value into a defined bool. Go assigns the value, which is assignable to the target; the case
// bound the target in the `out` slot, and `out` takes no conversion, not even an implicit one
// (CS1503). The case now receives into a temp and stores it, converted as an assignment converts,
// as the clause body's first statement. That includes the empty interface, where a nil *T must stay
// a typed nil (a bare store made it Go's nil interface, silently), and a defined func type.

package main

import (
	"strings"
	"testing"
)

const selectReceiveConvertedTargetSource = `package main

import "fmt"

type node struct{ val int }

type np *node

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

type ints []int

type flag bool

type fn func() int

func param(p *node, ch chan np) int {
	select {
	case p = <-ch:
	}
	return p.val
}

func local(ch chan np) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func toError(ch chan *myErr) error {
	var e error
	select {
	case e = <-ch:
	}
	return e
}

func toAny(ch chan int) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toSlice(ch chan ints) []int {
	var s []int
	select {
	case s = <-ch:
	}
	return s
}

func namedOk(ch chan int) (int, flag) {
	var v int
	var ok flag
	select {
	case v, ok = <-ch:
	}
	return v, ok
}

func nilAny(ch chan *myErr) any {
	var b any
	select {
	case b = <-ch:
	}
	return b
}

func toFunc(ch chan fn) int {
	var f func() int
	select {
	case f = <-ch:
	}
	return f()
}

func same(ch chan *node) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func toMap(ch chan *node) int {
	m := map[string]*node{}
	select {
	case m["k"] = <-ch:
	}
	return m["k"].val
}

func main() {
	fmt.Println(param, local, toError, toAny, toSlice, namedOk, nilAny, toFunc, same, toMap)
}
`

func TestSelectReceiveConvertsIntoAnAssignableTarget(t *testing.T) {
	isolateConverterPathGlobals(t)
	lines := convertWithoutComments(t, selectReceiveConvertedTargetSource)
	emitted := strings.Join(lines, "\n")

	for _, c := range []struct {
		name, want, not string
	}{
		{"a defined pointer into a pointer parameter", "case 0 when chᴛ1.ꟷᐳ(out var pᴛ1): {\n        Ꮡp = pᴛ1; p = ref Ꮡp.DerefOrNull();", "ꟷᐳ(out Ꮡp)"},
		{"a defined pointer into a local", "case 0 when chᴛ1.ꟷᐳ(out var qᴛ1): {\n        q = qᴛ1;", "local(channel<np> ch) {\n    ж<node> q = default;\n    var chᴛ1 = ch;\n    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {\n    case 0 when chᴛ1.ꟷᐳ(out q)"},
		{"a pointer into a non-empty interface", "case 0 when chᴛ1.ꟷᐳ(out var eᴛ1): {\n        e = new myErrжerror(eᴛ1);", "ꟷᐳ(out e)"},
		{"a value into the empty interface", "case 0 when chᴛ1.ꟷᐳ(out var xᴛ1): {\n        x = xᴛ1;", "ꟷᐳ(out x)"},
		{"a defined slice into its literal", "case 0 when chᴛ1.ꟷᐳ(out var sᴛ1): {\n        s = sᴛ1;", "ꟷᐳ(out s)"},
		{"the ok value into a defined bool", "case 0 when chᴛ1.ꟷᐳ(out v, out var okᴛ1): {\n        ok = okᴛ1;", "ꟷᐳ(out v, out ok)"},
		// A nil *T keeps its type in the empty interface, as the plain assignment's `b = p.OrTypedNil()` does.
		{"a pointer into the empty interface", "case 0 when chᴛ1.ꟷᐳ(out var bᴛ1): {\n        b = bᴛ1.OrTypedNil();", "b = bᴛ1;"},
		{"a defined func into its literal", "case 0 when chᴛ1.ꟷᐳ(out var fᴛ1): {\n        f = (fᴛ1 is {} fnᴛ1 ? new Func<nint>(fnᴛ1) : null);", "f = fᴛ1;"},
	} {
		if !strings.Contains(emitted, c.want) {
			t.Errorf("%s: want %q", c.name, c.want)
		}

		if strings.Contains(emitted, c.not) {
			t.Errorf("%s: still %q, unconverted", c.name, c.not)
		}
	}

	// Controls: a target of the received type keeps the direct `out`, and a map element keeps its bare store.
	for _, want := range []string{"nint same(channel<ж<node>> ch) {\n    ж<node> q = default;\n    var chᴛ1 = ch;\n    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {\n    case 0 when chᴛ1.ꟷᐳ(out q): {", "case 0 when chᴛ1.ꟷᐳ(out var mᴛ1): {\n        m[\"k\"] = mᴛ1;"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("want %q", want)
		}
	}

	if t.Failed() {
		t.Logf("emitted:\n%s", emitted)
	}
}
