// genericDefinedInterfaceRefusal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

const genericDefinedInterfaceLib = "package lib\n\ntype TI[T any] interface{ When(item T) int }\n"

const genericDefinedInterfacePrelude = "package main\n\nimport \"example/gdi/lib\"\n\nvar _ lib.TI[int]\n\n" +
	"type Lookup[K comparable, V any] interface{ Get(k K) (V, bool) }\n\ntype S interface{ String() string }\n\n" +
	"type Box[V any] struct{ v V }\n\ntype Unused[T any] interface{ M() string }\n\n"

func loadGenericDefinedInterfaceCase(t *testing.T, body string) (*genericDefinedInterfaceRefusal, *ast.File, *types.Info) {
	t.Helper()

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/gdi\n\ngo 1.24\n",
		"main.go":    genericDefinedInterfacePrelude + body + "\n\nfunc main() {}\n",
		"lib/lib.go": genericDefinedInterfaceLib,
	})

	pkg := loadProductionForDir(t, dir)

	return refuseGenericDefinedInterfaces(pkg), pkg.Syntax[0], pkg.TypesInfo
}

// TestGenericDefinedInterfaceRefused pins GO2CS2024: a defined type over a NAMED interface whose `using` alias would
// need type parameters is refused by name, and every near miss converts.
func TestGenericDefinedInterfaceRefused(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		refused []string // the declared name each refused site names, in order
	}{
		{"a generic type over an instantiation", `type Gen[V any] Lookup[string, V]`, []string{"Gen"}},
		{"two type parameters", `type Pair[K comparable, V any] Lookup[K, V]`, []string{"Pair"}},
		{"another package's generic interface", `type Lim[T any] lib.TI[T]`, []string{"Lim"}},
		{"a generic type over a plain named interface", `type G[V any] S`, []string{"G"}},
		{"a closed instantiation, generic anyway", `type C[V any] Lookup[string, int]`, []string{"C"}},
		{"inside a generic function, over its type parameter", `func f[T any]() { type L Lookup[string, T]; var l L; _ = l }`, []string{"L"}},
		{"inside a generic function, over a type parameter no method names", `func f[T any]() { type L Unused[T]; var l L; _ = l }`, []string{"L"}},
		{"inside a generic function, over a type parameter in a composite argument", `func f[T any]() { type L Unused[[]T]; var l L; _ = l }`, []string{"L"}},
		{"inside a generic function, over a local alias that carries its type parameter", `func f[T any]() { type A = []T; type L Unused[A]; var l L; _ = l }`, []string{"L"}},
		{"inside a generic function, over a local type that carries its type parameter", `func f[T any]() { type E struct{ v T }; type L Unused[E]; var l L; _ = l }`, []string{"L"}},
		{"inside a generic function, over a local type, which carries its type parameter unnamed", `func f[T any]() { type E struct{ v int }; type L Unused[E]; var l L; _ = l }`, []string{"L"}},

		// Near misses: a closed instantiation (the `global using` alias), and every generic declaration that is not a
		// defined type over a named interface.
		{"a closed instantiation", `type N Lookup[string, int]`, nil},
		{"another package's closed instantiation", `type R lib.TI[any]`, nil},
		{"a plain named interface", `type P S`, nil},
		{"inside a generic function, closed", `func f[T any]() { type L Lookup[string, int]; var l L; _ = l }`, nil},
		{"inside a generic function, closed over an unused parameter", `func f[T any]() { type L Unused[int]; var l L; _ = l }`, nil},
		{"inside a generic function, plain", `func f[T any]() { type L S; var l L; _ = l }`, nil},
		{"a generic type over the empty interface", `type GE[V any] any`, nil},
		{"a generic type over a named empty interface", `type NE interface{}; type GN[V any] NE`, nil},
		{"a selector named like a type parameter", `func f[TI any]() { type L Unused[lib.TI[int]]; var l L; _ = l }`, nil},
		{"a field named like a type parameter", `func f[T any]() { type L Unused[struct{ T int }]; var l L; _ = l }`, nil},
		{"a parameter named like a type parameter", `func f[T any]() { type L Unused[func(T int)]; var l L; _ = l }`, nil},
		{"a generic interface literal", `type GI[V any] interface{ M(V) }`, nil},
		{"a generic alias", `type GA[V any] = Lookup[string, V]`, nil},
		{"a generic type over a struct instantiation", `type GB[V any] Box[V]`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refusal, _, _ := loadGenericDefinedInterfaceCase(t, c.body)
			var texts []string

			if refusal != nil {
				for _, site := range refusal.sites {
					texts = append(texts, site.position.String()+": "+site.text)
				}
			}

			if len(texts) != len(c.refused) {
				t.Fatalf("refused %d site(s), want %d\n%s", len(texts), len(c.refused), strings.Join(texts, "\n"))
			}

			for i, name := range c.refused {
				if !strings.Contains(texts[i], "type "+name+" ") || !strings.Contains(texts[i], "generic-defined-interface-refused") {
					t.Fatalf("site %d does not name type %s and the known issue: %s", i, name, texts[i])
				}
			}

			if refusal != nil && !strings.Contains(refusal.Error(), diagnosticGenericDefinedInterfaceRefused) {
				t.Fatalf("the error names no %s: %s", diagnosticGenericDefinedInterfaceRefused, refusal.Error())
			}
		})
	}
}

// TestInterfaceAliasRHSClosedInstantiation pins interfaceAliasRHS's index arms: a CLOSED instantiation of a named
// interface is a `global using` alias, a generic declaration is not, and neither is a type declared in a generic
// function over its type parameter, the one declaration the "mentions no type parameter" clause decides. The last two
// are refused before emission (TestGenericDefinedInterfaceRefused); this keeps the predicate false for them anyway.
func TestInterfaceAliasRHSClosedInstantiation(t *testing.T) {
	body := "type N Lookup[string, int]\n\ntype R lib.TI[any]\n\ntype Gen[V any] Lookup[string, V]\n\n" +
		"func f[T any]() { type L Lookup[string, T]; type M Lookup[string, int]; type U Unused[T]; var l L; var m M; var u U; _, _, _ = l, m, u }"

	_, file, info := loadGenericDefinedInterfaceCase(t, body)
	want := map[string]bool{"N": true, "R": true, "Gen": false, "L": false, "M": true, "U": false}
	got := map[string]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		if spec, ok := node.(*ast.TypeSpec); ok {
			if _, tracked := want[spec.Name.Name]; tracked {
				got[spec.Name.Name] = interfaceAliasRHS(spec.Type, info.Defs[spec.Name].Type())
			}
		}

		return true
	})

	for name, expected := range want {
		answer, found := got[name]

		if !found {
			t.Fatalf("type %s not found", name)
		}

		if answer != expected {
			t.Errorf("interfaceAliasRHS(type %s) = %v, want %v", name, answer, expected)
		}
	}
}
