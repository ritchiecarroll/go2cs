// tupleTargetOverlap_test.go - Gbtc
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

func TestTargetsThatOverlapAreStoredInOrder(t *testing.T) {
	const source = `package main

type holder struct {
	n int
	a [3]int
	b [3]int
}

var idx int

func f() ([3]int, int) { idx = 1; return [3]int{7, 8, 9}, 10 }

func apart(h *holder, d [3]int, rows [2][3]int, k int) {
	h.a, h.n = d, 10
	h.a, h.b[0] = d, 11
	rows[0], rows[1][0] = d, 12
	var s string
	h.a, s = d, "s"
	_ = s
}

func within(h *holder, d [3]int, rows [2][3]int, k int) {
	h.a, h.a[0] = d, 13
	h.a, h.n, h.a[k] = d, 14, 15
	rows[k], rows[1][0] = d, 16
	h.a[0], h.a = 17, d
	rows[idx], k = f()
	var m, n map[string]int
	m, m["a"], n["b"] = n, 18, 19
	m["c"], m = 20, n
	s := d[:]
	d, s[0] = h.b, 21
}

func generic[T any](s []T, v T, ok bool) bool {
	s[0], ok = v, true
	return ok
}

func main() {
	var h holder
	apart(&h, [3]int{}, [2][3]int{}, 1)
	within(&h, [3]int{}, [2][3]int{}, 1)
	println(h.a[0], h.n)
}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "overlap", map[string]string{"main.go": source}), "main.cs"))
	apart, within, found := strings.Cut(text, "static void within(")

	if !found {
		t.Fatalf("no function within:\n%s", text)
	}

	for _, want := range []string{
		", h.n) = (d.Clone(), 10);",
		", h.b[0]) = (d.Clone(), 11);",
		", rows[1][0]) = (d.Clone(), 12);",
		", s) = (d.Clone(), ",
	} {
		if !strings.Contains(apart, want) {
			t.Errorf("want %q, a target apart from the array in the tuple itself:\n%s", want, apart)
		}
	}

	for _, want := range [][]string{
		{"= (d.Clone(), 13);", ".Assign(", "h.a[0] = "},
		{", h.n, ", "= (d.Clone(), 14, 15);", ".Assign(", "h.a[k] = "},
		{"= (d.Clone(), 16);", ".Assign(", "rows[1][0] = "},
		{"(h.a[0], ", "= (17, d.Clone());", ".Assign("},
		{"= f();", "ref rows[idx];", ".Assign("},
		{"var mᴛ1 = m;", "(m, mᴛ1[\"a\"], n[\"b\"]) = "},
		{"(m[\"c\"], m) = (20, "},
		{", nint sᴛ2) = (h.b.Clone(), 21);", "d.Assign(", " = sᴛ2;"},
		{"static bool generic<", ", ok) = (", "assign(ref "},
	} {
		rest := within

		for _, part := range want {
			_, after, inOrder := strings.Cut(rest, part)

			if !inOrder {
				t.Errorf("want %q in this order:\n%s", want, within)
				break
			}

			rest = after
		}
	}
}
