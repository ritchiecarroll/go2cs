// pointerParamDefine_test.go - Gbtc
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

const pointerParamDefineFixture = `package ppd

type node struct {
	v    int
	next *node
}

func param(a, a2 *int) int {
	a, ok := a2, true
	_ = ok
	return *a
}

func toNil(b *int) bool {
	b, ok := nil, true
	return ok && b == nil
}

func iface(c, c2 *any) any {
	c, ok := c2, true
	_ = ok
	return *c
}

func captured(d, d2 *int) func() int {
	f := func() int { return *d }
	d, ok := d2, true
	_ = ok
	return f
}

func inner(e, e2 *int) int {
	{
		e, ok := e2, true
		_, _ = e, ok
	}
	return *e
}

func value(g int) int {
	g, ok := 5, true
	_ = ok
	return g
}

func (h *node) second() int {
	h, ok := h.next, true
	_ = ok
	return h.v
}

func (i *node) shadow() int {
	{
		i, ok := i.next, true
		_, _ = i, ok
	}
	return i.v
}
`

// TestPointerParamDefineForms holds which element of a several-valued := points a pointer parameter elsewhere: the store
// goes to the box and the ref local follows it. A := of an inner scope declares a new variable.
func TestPointerParamDefineForms(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "ppd", map[string]string{"ppd.go": pointerParamDefineFixture}), "ppd.cs"))

	for _, want := range []string{
		"Ꮡa = a2; a = ref Ꮡa.DerefOrNull();",
		"Ꮡb = default; b = ref Ꮡb.DerefOrNull();",
		"Ꮡc = c2; c = ref Ꮡc.DerefOrNull();",
		"Ꮡd = d2; d = ref Ꮡd.DerefOrNull();",
		"inner(ref nint e, ж<nint> e2)",
		"\n    g = 5;",
		"Ꮡh = h.next; h = ref Ꮡh.DerefOrNull();",
		"(/*this*/ ref node i)",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
