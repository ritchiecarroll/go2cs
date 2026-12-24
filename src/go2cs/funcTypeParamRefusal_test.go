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
// declaration and the type parameter, where the constraint has a method beside the func term, a term that is no func type, or a
// func type over a struct or interface written in place. Every other one is admitted, as is a type parameter whose constraint
// names no func type.
func TestFuncTypeParamRefused(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		sites []string // the refused declaration and type parameter, "func f F", in source order; nil when admitted
	}{
		// Refused.
		{"func term beside a method", `func call[F interface{ ~func() int; M() }](f F) any { return any(f) }`, []string{"func call F"}},
		{"union of a func and another type", `func either[F int | func()](f F) any { return any(f) }`, []string{"func either F"}},
		{"struct written in place", `func fill[K comparable, F ~func(struct{ N int })](k K, f F) { f(struct{ N int }{1}) }`, []string{"func fill F"}},
		{"generic type", `type Box[F interface{ ~func() int; M() }] struct{ f F }`, []string{"type Box F"}},

		// Admitted.
		{"approximate func term", `func poll[F ~func() (bool, error)](f F) { f() }`, nil},
		{"exact func term", `func run[F interface{ func(int) }](f F) { f(1) }`, nil},
		{"union of func types", `func keep[F func() int | func(int) int](f F) any { return any(f) }`, nil},
		{"named func-cored constraint", `type seq interface{ ~func(func(int) bool) }; func each[S seq](s S) { for range s {} }`, nil},
		{"second type parameter", `func pair[K comparable, F ~func(K)](k K, f F) { f(k) }`, nil},
		{"generic func type", `type Box[F ~func() int] struct{ f F }; func (b Box[F]) call() int { return b.f() }`, nil},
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

// TestFuncTypeParamConversionPerSlot pins the second half of GO2CS2025: Go converts between a func-constrained type parameter and
// its func type where several values are assigned at once, and there is no expression to write the conversion on.
func TestFuncTypeParamConversionPerSlot(t *testing.T) {
	cases := []struct {
		name, body string
		refused    bool
	}{
		{"results to variables", `func set[F ~func()](f F) F { _, f = two(); return f }`, true},
		{"results returned", `func get[F ~func()]() (int, F) { return two() }`, true},
		{"range to a variable", `func last[F ~func()](fs []func()) (f F) { for _, f = range fs {}; return }`, true},
		{"variables of their own", `func set[F ~func()]() F { _, g := two(); var f F = g; return f }`, false},
		{"same types", `func pick[F ~func()](f F) (int, F) { n, _ := two(); return n, f }`, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/ftp\n\ngo 1.24\n",
				"main.go": "package main\n\nfunc two() (int, func()) { return 0, nil }\n\n" + c.body + "\n\nfunc main() {}\n"})

			if refusal := refuseFuncTypeParams(loadProductionForDir(t, dir)); (refusal != nil) != c.refused {
				t.Fatalf("refused = %v, want %v", refusal != nil, c.refused)
			}
		})
	}
}
