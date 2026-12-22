// variadicParamAddress_test.go - Gbtc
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

const variadicParamAddressFixture = `package vpa

func keep(p *[]int) { kept = p }

var kept *[]int

func stored(a ...int) { keep(&a) }

func redefined(b ...int) int {
	add := func() int { p := &b; *p = append(*p, 1); return len(b) }
	b, n := b[1:], add()
	return n + len(b)
}

type T struct{}

func (T) method(c ...string) *[]string { return &c }

func generic[E any](d ...E) *[]E { return &d }

var literal = func(e ...int) *[]int { return &e }

func inBody() {
	named := func(f ...int) { keep(&f) }
	named()
	func(g ...int) { keep(&g) }(1)
	func(n ...int) {
		size := func() int { return len(n) }
		keep(&n)
		size()
	}(1)
}

func written(h ...int) { h[0] = 1; h = append(h, 2) }

func element(i ...int) *int { return &i[0] }

func captured(j ...int) func() { return func() { j = append(j, 1) } }

func onlyRead(k ...int) int { return len(k) }

func lent(l ...int) int { return size(&l) }

func size(p *[]int) int { return len(*p) }

func inner() any { return func(m ...int) { m[0] = 1 } }
`

// TestVariadicParamAddress holds how a variadic parameter is declared: in a heap box when the function takes its
// address, and as the plain local of the pack's slice in every other function.
func TestVariadicParamAddress(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "vpa", map[string]string{"vpa.go": variadicParamAddressFixture}), "vpa.cs"))

	for _, name := range strings.Split("abcdefgn", "") {
		if want := "ref var " + name + " = ref heap(" + name + "ʗp.slice(), out var Ꮡ" + name + ");"; strings.Count(emitted, want) != 1 {
			t.Errorf("want one %q", want)
		}

		if plain := "var " + name + " = " + name + "ʗp"; strings.Contains(emitted, plain) {
			t.Errorf("%q declares the name a second time", plain)
		}
	}

	for _, want := range []string{
		"nint size() => len(Ꮡn.ValueSlot);",
		"var h = hʗp.slice();", "var i = iʗp.slice();", "var j = jʗp.slice();", "var k = kʗp.sslice();", "var l = lʗp.slice();",
		"var m = mʗp.slice();",
	} {
		if strings.Count(emitted, want) != 1 {
			t.Errorf("want one %q", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
