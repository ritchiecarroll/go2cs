// definedOverAliasTargetRefusal_test.go - Gbtc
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

// TestDefinedOverAliasTargetRefused pins GO2CS2023 per kind: a defined type over an alias of a func or struct literal
// with a name that its package does not export is refused by name, and every shape that converts is not: the literals this
// package can write, and slice, array, map, chan, pointer and interface targets through any route.
func TestDefinedOverAliasTargetRefused(t *testing.T) {
	lib := "package lib\n\ntype FA = func(int) bool\ntype PA = *int\ntype STA = struct{ M int }\n" +
		"type SA = []int\ntype AR = [2]int\ntype MA = map[string]int\ntype CH = chan int\ntype IA = interface{ M() }\n" +
		"type G[T any] = func(T) bool\ntype hidden struct{}\ntype FH = func(hidden) bool\ntype STH = struct{ m int }\n" +
		"type STE = struct{ hidden }\ntype FN = func(struct{ m int })\ntype FI = func(interface{ m() })\ntype GH[T any] = func(T, *hidden)\n" +
		"type FE = func(interface{ M() }, struct{ M int })\n"

	cases := []struct {
		name    string
		body    string
		refused []string // the kind each refused site names, in order
	}{
		{"an unexported type", `type D lib.FH`, []string{"func"}},
		{"an unexported field", `type D lib.STH`, []string{"struct"}},
		{"an unexported embed", `type D lib.STE`, []string{"struct"}},
		{"an unexported field of a literal inside", `type D lib.FN`, []string{"func"}},
		{"an unexported method of a literal inside", `type D lib.FI`, []string{"func"}},
		{"a same-package alias of another package's alias", `type A = lib.FH; type D A`, []string{"func"}},
		{"an instantiated generic alias with an unexported type", `type D lib.GH[int]`, []string{"func"}},
		{"inside a function", `func f() { type D lib.STH; var d D; _ = d }`, []string{"struct"}},

		// Near misses: the same kinds with every name exported, through a same-package alias of the literal, the literal
		// itself, and the kinds an emitter declares from the alias's target.
		{"another package's func alias", `type D lib.FA`, nil},
		{"another package's struct alias", `type D lib.STA`, nil},
		{"another package's alias with literals inside", `type D lib.FE`, nil},
		{"a same-package alias of another package's func alias", `type A = lib.FA; type D A`, nil},
		{"an instantiated generic func alias", `type D lib.G[int]`, nil},
		{"a struct alias inside a function", `func f() { type D lib.STA; var d D; _ = d }`, nil},
		{"same-package func alias", `type A = func(int) bool; type D A`, nil},
		{"same-package struct alias", `type A = struct{ M int }; type D A`, nil},
		{"same-package pointer alias", `type A = *int; type D A`, nil},
		{"the literal", `type D func(int) bool`, nil},
		{"another package's slice alias", `type D lib.SA`, nil},
		{"another package's array alias", `type D lib.AR`, nil},
		{"another package's map alias", `type D lib.MA`, nil},
		{"another package's chan alias", `type D lib.CH`, nil},
		{"another package's interface alias", `type D lib.IA`, nil},
		{"another package's pointer alias", `type D lib.PA`, nil},
		{"another package's pointer alias inside a function", `func f() { type D lib.PA; var d D; _ = d }`, nil},
		{"an alias declaration", `type D = lib.FA`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\nimport \"example/aliasdef/lib\"\n\nvar _ lib.SA\n\n" + c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/aliasdef\n\ngo 1.24\n", "main.go": source, "lib/lib.go": lib})

			pkg := loadProductionForDir(t, dir)
			writeAliasTargetLiterals(pkg)
			refusal := refuseDefinedOverAliasTargets(pkg)
			var texts []string

			if refusal != nil {
				for _, site := range refusal.sites {
					texts = append(texts, site.position.String()+": "+site.text)
				}
			}

			if len(texts) != len(c.refused) {
				t.Fatalf("refused %d site(s), want %d\n%s", len(texts), len(c.refused), strings.Join(texts, "\n"))
			}

			for i, kind := range c.refused {
				if !strings.Contains(texts[i], "the "+kind+" type") || !strings.Contains(texts[i], "type D ") {
					t.Fatalf("site %d does not name type D and the %s kind: %s", i, kind, texts[i])
				}
			}

			if refusal != nil && !strings.Contains(refusal.Error(), diagnosticDefinedOverAliasTargetRefused) {
				t.Fatalf("the error names no %s: %s", diagnosticDefinedOverAliasTargetRefused, refusal.Error())
			}
		})
	}
}
