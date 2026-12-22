// assignStoreOrder_test.go - Gbtc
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

const assignStoreOrderFixture = `package aso

import "unsafe"

type tally struct{ n int }

func (t *tally) inc() int { t.n++; return t.n }

func call() int { return 1 }

func total(s []int) int { return len(s) }

func reached(x int, c chan int, p *int) {
	read := func() int { return x }
	x, a := 10, read()
	x, b := 11, <-c
	x, g := 16, x+1
	x, h := 17, unsafe.Pointer(uintptr(call()))
	u := 1
	set(&u)
	u, d := 12, call()
	t := tally{}
	inc := t.inc
	t, e := tally{13}, inc()
	arr := [2]int{1, 2}
	view := arr[:]
	arr, f := [2]int{3, 4}, total(view)
	use(a, b, d, e, f, g, int(uintptr(h)), x, u, t.n, arr[0])
}

func set(p *int) { *p = 2 }

func use(...int) {}

func named(n int) (res int) {
	res, a := 14, call()
	return a
}

var global int

func blanks() { global, _ = 15, call() }

func notReached(s []int, z int32) {
	n := 1
	n, a := 20, call()
	x := 1
	read := func() int { return x }
	x, f := 21, func() int { return call() }
	x, b := 22, int64(z)
	x, l := 23, len(s)
	func() {
		own := 1
		own, g := 24, call()
		use(own, g)
	}()
	use(n, a, x, f(), int(b), l, read())
}

func plainStores(s []int, p, q *tally) {
	s[0], s[1] = 30, 31
	p.n, q.n = 32, 33
}

func variadic(xs ...int) int {
	read := func() int { return xs[0] }
	xs, a := []int{1}, read()
	return a + len(xs)
}
`

// TestAssignStoreOrderForms holds which form each multiple assignment takes. One C# deconstruction is needed where a
// later right-hand side can reach a reused variable (each guard of defineStoresEarly has a line in reached, named or
// blanks), and a := in notReached keeps one statement per target.
func TestAssignStoreOrderForms(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "aso", map[string]string{"aso.go": assignStoreOrderFixture}), "aso.cs"))
	var lines []string

	for line := range strings.Lines(emitted) {
		lines = append(lines, strings.TrimSpace(line))
	}

	flat := strings.Join(lines, "\n")

	for _, want := range []string{
		"(x, nint a) = (10, read());",
		"(x, nint b) = (11, ᐸꟷ(c));",
		"(x, nint g) = (16, x + 1);",
		"(x, @unsafe.Pointer h) = (17, ",
		"(u, nint d) = (12, call());",
		"(t, nint e) = (new tally(13), inc());",
		"(var arrᴛ1, nint f) = (array<nint>([3, 4]), total(view));\narr.Assign(arrᴛ1);",
		"(res, nint a) = (14, call());",
		"(global, _) = (15, call());",
		"n = 20;\nnint a = call();",
		"x = 21;\nvar f = ",
		"x = 22;\nvar b = (int64)z;",
		"x = 23;\nnint l = len(s);",
		"own = 24;\nnint g = call();",
		"(s[0], s[1]) = (30, 31);",
		"(p.n, q.n) = (32, 33);",
		"var xs = xsʗp.slice();\n\n[GoFunc(\"variadic.func1\")] nint read() => xs[0];\n(xs, nint a) = (slice<nint>([1]), read());",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
