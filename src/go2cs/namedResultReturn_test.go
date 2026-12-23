// namedResultReturn_test.go - Gbtc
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

const namedResultReturnFixture = `package nrr

var keep func()

func use(...any) {}

func two() (int, error) { return 1, nil }

func literal() (a int) {
	keep = func() { use(a) }
	return 11
}

func pointer() (b int) {
	p := &b
	keep = func() { use(*p) }
	return 12
}

func pair() (c int, err error) {
	keep = func() { use(c) }
	return 13, nil
}

func pairCall(n int) (d int, err error) {
	keep = func() { use(d) }
	return 14, use2(n)
}

func use2(n int) error { return nil }

func readsOther() (e, f int) {
	keep = func() { use(e) }
	return 15, e
}

func oneCall() (g int, err error) {
	keep = func() { use(g) }
	return two()
}

func array() (h [2]int) {
	keep = func() { use(h) }
	return [2]int{16, 16}
}

func started() (i int) {
	go func() { use(i) }()
	return 17
}

func lastingHelper() (j int) {
	help := func() { use(j) }
	keep = func() { help() }
	return 18
}

func startedHelper() (k int) {
	help := func() { use(k) }
	go help()
	return 19
}

func itself() (l int) {
	keep = func() { use(l) }
	return (l)
}

func helper() (m int) {
	help := func() { use(m) }
	help()
	return 21
}

func written() (n int) {
	keep = func() { n = 5 }
	return 22
}

func calledHere() (o int) {
	func() { use(o) }()
	return 23
}

func recursive() (q int) {
	var _ = 0
	help := func(int) { use(q) }
	more := func(x int) { help(x) }
	more(1)
	return 24
}

func deferred() (r int) {
	keep = func() { use(r) }
	defer use(1)
	return 25
}

func arrayLocal() (w [2]int) {
	x := [2]int{27, 27}
	keep = func() { use(w) }
	return x
}

func outer() (s int) {
	keep = func() { use(s) }
	use(func() (t int) { return 26 })
	return
}
`

// TestNamedResultReturnForms holds which explicit returns store a named result, and which return the value alone. A
// literal that can run after the function, or a pointer that is out, reads what the return stored; no other form changes.
func TestNamedResultReturnForms(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "nrr", map[string]string{"nrr.go": namedResultReturnFixture}), "nrr.cs"))

	for _, want := range []string{
		"return a = 11;",
		"return b = 12;",
		"return (c = 13, default);",
		") = (14, use2(n)); return (d, ",
		") = (15, e); return (e, ",
		") = two(); return (g, ",
		"h.Assign(array<nint>([16, 16])); return h.Clone();",
		"return i = 17;",
		"return j = 18;",
		"return k = 19;",
		"return (l);",
		"return 21;",
		"return 22;",
		"return 23;",
		"return 24;",
		"r = 25;",
		"return 26;",
		"w.Assign(x); return w.Clone();",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %s", want)
		}
	}

	if strings.Contains(emitted, "r = r = 25") {
		t.Error("a function that defers stores its results already")
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
