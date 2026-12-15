// funcTypeParamRefusal_test.go - Gbtc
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

// TestFuncTypeParamRefused pins GO2CS2025: a type parameter whose constraint names a func type is refused, naming the
// declaration and the type parameter, for each spelling of such a constraint (an approximation, an exact func term, a
// func term beside a method, a union of func types, a union mixing a func with another type, a named constraint, and a
// generic type), and every type parameter whose constraint names no func type is admitted, including a named func type
// as an ordinary parameter, a method-only constraint, and a range over an iter.Seq argument.
func TestFuncTypeParamRefused(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		sites []string // the refused declaration and type parameter, "func f F", in source order; nil when admitted
	}{
		// Refused.
		{"approximate func term", `func poll[F ~func() (bool, error)](f F) { f() }`, []string{"func poll F"}},
		{"exact func term", `func run[F interface{ func(int) }](f F) { f(1) }`, []string{"func run F"}},
		{"func term beside a method", `func call[F interface{ ~func() int; M() }](f F) int { return f() }`, []string{"func call F"}},
		{"union of func types", `func keep[F func() int | func(int) int](f F) any { return any(f) }`, []string{"func keep F"}},
		{"union of a func and another type", `func either[F int | func()](f F) any { return any(f) }`, []string{"func either F"}},
		{"named func-cored constraint", `type seq interface{ ~func(func(int) bool) }; func each[S seq](s S) { for range s {} }`, []string{"func each S"}},
		{"second type parameter", `func pair[K comparable, F ~func(K)](k K, f F) { f(k) }`, []string{"func pair F"}},
		{"generic type", `type Box[F ~func() int] struct{ f F }; func (b Box[F]) call() int { return b.f() }`, []string{"type Box F"}},

		// Admitted.
		{"named func type parameter", `type cond func() (bool, error); func poll(f cond) { f() }`, nil},
		{"method-only constraint", `type stringer interface{ String() string }; func show[S stringer](s S) string { return s.String() }`, nil},
		{"non-func core", `func sum[S ~[]int](s S) int { n := 0; for _, v := range s { n += v }; return n }`, nil},
		{"any admits funcs but names none", `func box[T any](v T) any { return v }`, nil},
		{"func-typed value of a type parameter", `func apply[T any](f func(T) T, v T) T { return f(v) }`, nil},
		{"range over an iter.Seq argument", `func each[E any](s iter.Seq[E]) int { n := 0; for range s { n++ }; return n }`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\nimport \"iter\"\n\nvar _ iter.Seq[int]\n\n" + c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/ftp\n\ngo 1.24\n", "main.go": source})

			refusal := refuseFuncTypeParams(loadProductionForDir(t, dir))

			if c.sites == nil {
				if refusal != nil {
					t.Fatalf("admitted shape refused: %v; %s", refusal, refusal.sites[0].text)
				}

				return
			}

			if refusal == nil {
				t.Fatalf("shape not refused; want a %s naming %v", diagnosticFuncTypeParamRefused, c.sites)
			}

			if len(refusal.sites) != len(c.sites) {
				t.Fatalf("got %d refused type parameters, want %d: %v", len(refusal.sites), len(c.sites), refusal.sites)
			}

			for i, site := range c.sites {
				fields := strings.Fields(site)
				text := refusal.sites[i].text

				if !strings.HasPrefix(text, fields[0]+" "+fields[1]+" declares the type parameter "+fields[2]+" ") {
					t.Errorf("diagnostic %d does not name %s %s and its type parameter %s: %s", i, fields[0], fields[1], fields[2], text)
				}

				if !strings.Contains(text, "docs/KnownIssues.md#func-type-parameter-refused") {
					t.Errorf("diagnostic %d does not point at its known issue: %s", i, text)
				}
			}
		})
	}
}
