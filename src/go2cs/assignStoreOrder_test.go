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

type part struct {
	t   tally
	arr [2]byte
}

func throughPart(next func() part) {
	n := part{}
	p, q, view, inc := &n.t.n, &n.arr[0], n.arr[:], n.t.inc
	n, a := part{arr: [2]byte{51}}, *p
	n, b := part{arr: [2]byte{52}}, *q
	n, c := part{arr: [2]byte{53}}, view[0]
	n, d := part{arr: [2]byte{54}}, inc()
	m := next()
	s := m.arr[:]
	m, e := part{arr: [2]byte{55}}, s[0]
	r := &tally{}
	out := &r.n
	r, f := &tally{56}, *out
	use(a, int(b), int(c), d, int(e), f, m.t.n, r.n)
}

func throughBuiltin(to []byte) {
	arr := [2]byte{1, 2}
	view := arr[:]
	arr, a := [2]byte{61}, append([]byte(nil), view...)
	arr, b := [2]byte{62}, append(view[:1], 9)
	arr, c := [2]byte{63}, copy(to, view)
	arr, d := [2]byte{64}, len(view)
	arr, e := [2]byte{65}, append(view)
	use(int(arr[0]), len(a), len(b), c, d, len(e))
}

func throughCore[S ~[]byte, P ~*[2]byte, B []byte | string, A ~[2]byte](cast func([]byte) (S, B), at func(*[2]byte) P, a, next A) {
	arr := [2]byte{1, 2}
	view, text := cast(arr[:])
	whole := at(&arr)
	arr, b := [2]byte{71}, view[1]
	arr, c := [2]byte{72}, whole[1]
	arr, d := [2]byte{73}, string(view)
	arr, e := [2]byte{74}, string(text)
	arr, f := [2]byte{75}, []byte(view)
	own := a[:]
	a, g := next, own[1]
	use(int(b), int(c), len(d), len(e), len(f), int(g), int(arr[0]), int(a[0]))
}

type holder struct{ tally }

type raw []byte

func throughPointer(m map[string]int) {
	x := 1
	p := &x
	x, a := 40, *p
	t := holder{}
	q := &t
	t, b := holder{tally{41}}, q.n
	arr := [2]byte{1, 2}
	view, whole := arr[:], &arr
	arr, c := [2]byte{42}, view[1]
	arr, d := [2]byte{43}, whole[1]
	arr, e := [2]byte{44}, string(view)
	x, f := 45, m["a"]
	x, g := 46, func() int { return *p }
	x, h := 47, view
	x, i := 48, (*int)(nil)
	x, k := 50, raw(view)
	n := 1
	n, j := 49, *p
	use(x, a, t.n, b, int(c), int(d), len(e), f, g(), len(h), len(k), n, j)
	_ = i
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
		"(x, nint a) = (40, p.Value);",
		"(t, nint b) = (new holder(new tally(41)), ",
		"(var arrᴛ1, var c) = (array<byte>(2, [42]), view[1]);",
		"(var arrᴛ2, var d) = (array<byte>(2, [43]), whole.Value[1]);",
		"(var arrᴛ3, @string e) = (array<byte>(2, [44]), (@string)view);",
		"x = 45;\nnint f = m[",
		"x = 46;",
		"x = 47;",
		"x = 48;",
		"x = 50;",
		"n = 49;\nnint j = p.Value;",
		"n = 20;\nnint a = call();",
		"(var nᴛ1, nint a) = (new part(arr: array<byte>(2, [51])), p.Value);",
		"(var nᴛ2, var b) = (new part(arr: array<byte>(2, [52])), q.Value);",
		"(var nᴛ3, var c) = (new part(arr: array<byte>(2, [53])), view[0]);",
		"(var nᴛ4, nint d) = (new part(arr: array<byte>(2, [54])), inc());",
		"(var mᴛ1, var e) = (new part(arr: array<byte>(2, [55])), s[0]);",
		"nint f = @out.Value;",
		"(var arrᴛ1, var a) = (array<byte>(2, [61]), append",
		"(var arrᴛ2, var b) = (array<byte>(2, [62]), append(view[..1], (byte)9));",
		"(var arrᴛ3, nint c) = (array<byte>(2, [63]), copy(to, view));",
		"nint d = len(view);",
		"var e = append(view);",
		"(var arrᴛ1, var b) = (array<byte>(2, [71]), view[1]);",
		"(var arrᴛ2, var c) = (array<byte>(2, [72]), whole.Value[1]);",
		"(var arrᴛ3, @string d) = (array<byte>(2, [73]), ",
		"(var arrᴛ4, @string e) = (array<byte>(2, [74]), ",
		"(var aᴛ1, var g) = (next.ΔCopy(), own[1]);",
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
