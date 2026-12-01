// complexConstantComparisonRefusal_test.go - Gbtc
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

// TestComplexConstantComparisonRefused pins GO2CS2018: an untyped constant compared with a type parameter whose set
// admits a complex type is refused by name, at each site, and the shapes that convert right are not.
func TestComplexConstantComparisonRefused(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		refused int
	}{
		{"equals a constant", `func f[T Cplx](v T) bool { return v == 1 }`, 1},
		{"not equal, constant on the left", `func f[T Cplx](v T) bool { return 1i != v }`, 1},
		{"through a named term", `type Mixed interface{ Number | Cplx }; func f[T Mixed](v T) bool { return v == 0 }`, 1},
		{"tagged switch labels", `func f[T Cplx](v T) int { switch v { case 1: return 1; case 2i: return 2 }; return 0 }`, 2},
		{"declared variable", `func f[T Cplx](v T) bool { var o T = 1; return v == o }`, 1},
		{"declared variable, named constant", `const one = 1; func f[T Cplx](v T) bool { var o T = one; return v == o }`, 1},
		{"declared variables, two constants", `func f[T Cplx]() (T, T) { var a, b T = 1, 2i; return a, b }`, 2},

		// Near misses: two values of T, a set with no complex term, a concrete complex type, arithmetic with a
		// constant (a compile error, already loud), and a tagless switch over a non-constant comparison.
		{"two values of T", `func f[T Cplx](a, b T) bool { return a == b }`, 0},
		{"no complex term", `func f[T Number](v T) bool { return v == 1 }`, 0},
		{"concrete complex", `func f(v complex128) bool { return v == 1 }`, 0},
		{"arithmetic", `func f[T Cplx](v T) T { return v*2 + 1 }`, 0},
		{"switch on a value of T", `func f[T Cplx](v, w T) int { switch v { case w: return 1 }; return 0 }`, 0},
		{"declared variable from a value", `func f[T Cplx](v, w T) bool { var o T = w; return v == o }`, 0},
		{"declared variable, no complex term", `func f[T Number](v T) bool { var o T = 1; return v == o }`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\ntype Cplx interface{ ~complex64 | ~complex128 }\n\ntype Number interface{ ~int | ~float64 }\n\n" +
				c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/cplx\n\ngo 1.24\n", "main.go": source})

			refusal := refuseComplexConstantComparisons(loadProductionForDir(t, dir))
			got := 0

			if refusal != nil {
				got = len(refusal.sites)
			}

			if got != c.refused {
				var texts []string

				if refusal != nil {
					for _, site := range refusal.sites {
						texts = append(texts, site.position.String()+": "+site.text)
					}
				}

				t.Fatalf("refused %d site(s), want %d\n%s", got, c.refused, strings.Join(texts, "\n"))
			}

			if refusal != nil && !strings.Contains(refusal.Error(), diagnosticComplexConstantComparisonRefused) {
				t.Fatalf("the error names no %s: %s", diagnosticComplexConstantComparisonRefused, refusal.Error())
			}
		})
	}
}
