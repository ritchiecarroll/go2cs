// caseAndPackageOrder_test.go - Gbtc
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

// The calls of a case expression and of a package-level initializer run ahead of the variables beside them (operandOrder.go,
// beginPrefixSpreadOrder and beginPackageSpreadOrder), a literal that a package variable takes is stored one element at a
// time, a division or an index that panics does so after the calls, and each comparison of a case evaluates its own operand
// (canUsePatternMatch). The behavioral project CaseAndPackageOperandOrder runs the same shapes beside go.
func TestCaseAndPackageOperandsFollowTheCalls(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, `package main

import "fmt"

var g = 1

func bump() int         { g++; return 10 }
func pick(a, b int) int { return a*100 + b }
func two() (int, int)   { g++; return g, 1 }

type pair struct{ a, b int }

var list = []int{g, bump(), g}
var pairs = []pair{{g, bump()}, {a: g, b: pick(g, bump())}}
var later = pick(dep, bump())
var dep = bump()
var spread = g + bump() + pick(two())

func quotient(x, y int) int           { return x/y + bump() }
func shifted(x, n int) int            { return x<<n + bump() }
func element(a [3]int, i int) int     { return a[i] + bump() }
func constant(x int, y float64) int   { return x/2 + x<<3 + int(y/y) + bump() }
func unsignedShift(x int, n uint) int { return x<<n + bump() }
func maskedShift(x, n int) int        { return x<<(n&15) + bump() }

func main() {
	switch {
	case bump() > 30, bump() < 5:
		fmt.Println("two calls")
	case g+1 > 30, g+1 < 5:
		fmt.Println("no call")
	}
	switch g {
	case 7, pick(g, bump()):
		fmt.Println("second label")
	}
	if g > 0 && pick(g, bump()) > 5 {
		fmt.Println("condition")
	}
	fmt.Println(list, pairs, later, quotient(1, 2), shifted(1, 2), element([3]int{}, 1), constant(1, 2), unsignedShift(1, 2), maskedShift(1, 2), spread)
}
`)

	for _, want := range []string{
		"internal static slice<nint> list = slice<nint>([g, bump(), g]);",
		"internal static nint evalᴛ1ʗ = g;\ninternal static nint evalᴛ2ʗ = bump();\ninternal static nint evalᴛ3ʗ = g;\n" +
			"internal static nint evalᴛ4ʗ = bump();\ninternal static slice<pair> pairs = slice<pair>([new(evalᴛ1ʗ, evalᴛ2ʗ), new(a: evalᴛ3ʗ, b: pick(g, evalᴛ4ʗ))]);",
		"internal static void initᴛlater() {\nvar evalᴛ1 = bump();\nlater = pick(dep, evalᴛ1);\n}",
		"var evalᴛ2 = bump();\nvar (ᴛ1, ᴛ2) = two();\nspread = g + evalᴛ2 + pick(ᴛ1, ᴛ2);",
		"return quo(x, y) + evalᴛ1;",
		"return x.Lsh((int64)(n)) + evalᴛ1;",
		"return a[i] + evalᴛ1;",
		"case {} when (bump() > 30) || (bump() < 5): {",
		"case {} when g + 1 is > 30 or < 5: {",
		"case var ᴛ when ᴛ == 7 || ((bump()) is var evalᴛ1 && ᴛ == pick(g, evalᴛ1)): {",
		"if (g > 0 && ((bump()) is var evalᴛ2 && pick(g, evalᴛ2) > 5)) {",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("missing\n%s\nin:\n%s", want, cs)
		}
	}

	if n := strings.Count(cs, " + bump();"); n != 3 {
		t.Errorf("a constant divisor or shift, a float division, an unsigned shift and a masked one cannot panic, so their call stays in place: %d of 3 such lines in\n%s", n, cs)
	}
}

// The first operand of an && or || always runs, so its calls run ahead of the variables beside them too: in the statement's
// prelude where the && is all the statement has (leftmostOrderHoists), and in the operand where it is a part of more
// (convShortCircuitLeft). An operand that reads nothing a call can write stays as it is.
func TestTheFirstOperandOfALogicalFollowsItsCalls(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, `package main

import "fmt"

var g = 1

func bump() int       { g++; return g }
func two() (int, int) { return 1, 2 }
func f(a, b int) bool { return a < b }

type holder struct{ ok bool }

var atPackage = g == bump() && g > 0

func plain(x int, h *holder) string {
	if g == bump() && x > 0 {
		fmt.Println("if")
	} else if !(g == bump() || h.ok) && x > 1 {
		fmt.Println("else if")
	}
	for g == bump() && x > 2 {
		x--
	}
	same := (g == bump() || x > 3) && h.ok
	h.ok = g == bump() && x > 4
	if x == bump() && x > 5 || h.ok && g == bump() && x > 6 {
		fmt.Println("kept, then in place")
	}
	if g == bump() && f(two()) {
		fmt.Println("spread")
	}
	return fmt.Sprint(same, g == bump() && x > 7)
}

func main() { fmt.Println(plain(1, &holder{}), atPackage) }
`)

	for _, want := range []string{
		"internal static bool atPackage = ((bump()) is var evalᴛ1 && g == evalᴛ1) && g > 0;",
		"var evalᴛ1 = bump();\nif (g == evalᴛ1 && x > 0) {",
		"var evalᴛ2 = bump();\nif (!(g == evalᴛ2 || h.ok) && x > 1) {",
		"var evalᴛ3 = bump();\nif (!(g == evalᴛ3 && x > 2)) break;",
		"var evalᴛ4 = bump();\nvar same = (g == evalᴛ4 || x > 3) && h.ok;",
		"if (x == bump() && x > 5 || h.ok && ((bump()) is var evalᴛ",
		" && f(ᴛ1, ᴛ2))) {",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("missing\n%s\nin:\n%s", want, cs)
		}
	}
}
