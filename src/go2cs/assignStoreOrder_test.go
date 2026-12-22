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

type point struct{ x, y int }

func call() int { return 1 }

func pair() (int, int) { return 1, 2 }

func stores(s []int, m map[string]int, p, q *point, i int, a *[4]int) (r int) {
	// One statement per target.
	s[0], s[1] = 1, 2
	r, s[2] = 3, 4
	p.x, q.y = 5, 6

	// The later store cannot panic, or nothing can read the earlier one.
	s[9], s[8] = 7, 8
	m["a"], m["b"] = 9, 10
	p.x, p.y = 11, 12
	a[0], a[1] = 13, 14
	local := 0
	local, s[3] = 15, 16

	// Storing one by one would change what a later part reads.
	s[4], s[5] = s[5], s[4]
	i, s[i] = 17, 18

	// docs/KnownIssues.md: the earlier store is lost when the later one panics.
	s[0], s[6] = call(), 19
	s[0], s[7] = p.x, 20
	s[0], s[i] = pair()

	return local + i
}

func defines(x int) int {
	read := func() int { return x }
	x, y := 21, read()
	n := 1
	n, z := 22, call()
	return x + y + n + z
}
`

// TestAssignStoreOrderForms holds which form each multiple assignment takes. The kept forms at the end are the ones the
// Known issues entry "A multiple assignment that panics can lose the stores before the panic" names: when one of them
// changes, compare the shape with go run and update the entry.
func TestAssignStoreOrderForms(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "aso", map[string]string{"aso.go": assignStoreOrderFixture}), "aso.cs"))
	var lines []string

	for line := range strings.Lines(emitted) {
		lines = append(lines, strings.TrimSpace(line))
	}

	flat := strings.Join(lines, "\n")

	for _, want := range []string{
		"s[0] = 1;\ns[1] = 2;",
		"r = 3;\ns[2] = 4;",
		"p.x = 5;\nq.y = 6;",
		"(s[9], s[8]) = (7, 8);",
		"(p.x, p.y) = (11, 12);",
		"(a[0], a[1]) = (13, 14);",
		"(local, s[3]) = (15, 16);",
		"(s[4], s[5]) = (s[5], s[4]);",
		"(i, s[i]) = (17, 18);",
		"(s[0], s[6]) = (call(), 19);",
		"(s[0], s[7]) = (p.x, 20);",
		"(s[0], s[i]) = pair();",
		"(x, nint y) = (21, read());",
		"n = 22;\nnint z = call();",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("missing %q", want)
		}
	}

	if strings.Count(flat, "] = 9;") != 0 {
		t.Error("two stores to one map were split, though the second cannot panic")
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
