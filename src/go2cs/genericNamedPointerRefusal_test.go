// genericNamedPointerRefusal_test.go - Gbtc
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

// TestGenericNamedPointerRefused pins the refusal of a generic named pointer type, of a defined type over an
// instantiation of one and of a pointer type a generic function's body declares over its type parameters, each
// refused declaration named, and the admission of every non-generic named pointer
// shape the converter emits as a pointer struct: a named pointer, a defined type over one at depth 1 and 2, and a
// generic type whose underlying is not a pointer.
func TestGenericNamedPointerRefused(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		names []string // the refused declarations, in source order; nil when the package is admitted
	}{
		// Refused.
		{"generic named pointer", `type G[T any] *T`, []string{"G"}},
		{"defined over an instantiation", `type G[T any] *T; type G2 G[pair]`, []string{"G", "G2"}},
		{"generic named pointer in a function body", `func f() { type L[T any] *T; var _ L[int] }`, []string{"L"}},
		{"pointer over a generic function's type parameter", `func f[T any]() { type pt *T; var _ pt }`, []string{"pt"}},
		{"pointer over a receiver's type parameter", `type W[T any] struct{ v T }; func (w *W[T]) m() { type pt *[]T; var _ pt }`, []string{"pt"}},
		{"pointer over a local type over the type parameter", `func f[T any]() { type node struct{ v T }; type np *node; var _ np }`, []string{"np"}},
		{"pointer over a function literal's type", `func f[T any]() { _ = func() { type pt *map[int]T; var _ pt } }`, []string{"pt"}},
		{"pointer over the type parameter nested nine deep", `func f[T any]() { type deep *[][][][][][][][][]T; var _ deep }`, []string{"deep"}},
		{"pointer over a local type that names itself", `func f[T any]() { type node struct{ next *node; v T }; type np *node; var _ np }`, []string{"np"}},

		// Admitted.
		{"named pointer", `type P *pair`, nil},
		{"defined over a named pointer", `type P *pair; type P2 P; type P3 P2`, nil},
		{"an alias of a named pointer declares no type of its own", `type P *pair; type A = P`, nil},
		{"generic struct, not a pointer", `type W[T any] struct{ v T }; type W2 W[int]`, nil},
		{"pointer in a generic function over no type parameter", `func f[T any]() { type pt *pair; var _ pt }`, nil},
		{"pointer over an erased type parameter that names nothing", `func f[P *pair](p P) { type pp *P; var _ pp }`, nil},
		{"local slice over the type parameter, not a pointer", `func f[T any]() { type ts []T; var _ ts }`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\ntype pair struct{ A int }\n\n" + c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/gnp\n\ngo 1.24\n", "main.go": source})

			refusal := refuseGenericNamedPointers(loadProductionForDir(t, dir))

			if c.names == nil {
				if refusal != nil {
					t.Fatalf("admitted shape refused: %v; %s", refusal, refusal.sites[0].text)
				}

				return
			}

			if refusal == nil {
				t.Fatalf("shape not refused; want a %s naming %v", diagnosticGenericNamedPointerRefused, c.names)
			}

			if len(refusal.sites) != len(c.names) {
				t.Fatalf("got %d refused declarations, want %d: %v", len(refusal.sites), len(c.names), refusal.sites)
			}

			for i, name := range c.names {
				text := refusal.sites[i].text

				if !strings.HasPrefix(text, "type "+name+" ") {
					t.Errorf("diagnostic %d does not name %q: %s", i, name, text)
				}

				if !strings.Contains(text, "docs/KnownIssues.md#generic-named-pointer-refused") {
					t.Errorf("diagnostic %d does not point at its known issue: %s", i, text)
				}
			}
		})
	}
}
