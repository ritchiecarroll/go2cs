// parenPointerNames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizeParenPointerNamesInLoad: a program that writes a pointer variable in parentheses emits what the same
// program without them emits. Each «name» below converts once as `name`, once as `(name)` and once as `((name))`. The
// behavioral row ParenthesizedPointer compares the values with Go.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAParenthesizedPointerNameEmitsAsThePlainOne(t *testing.T) {
	const source = `package main

type box struct{ n int }

func (b *box) Name() string { return "" }

type namer interface{ Name() string }

type holder struct {
	b *box
	i namer
}

func show(n namer) string { return n.Name() }

func bump(b *box) { b.n++ }

func (b *box) grow() *box { x := «b»; x.n++; b.n++; return «b» }

func alias(p *box) int { x := «p»; x.n++; return p.n }

func first[T any](p *T) *T { return «p» }

func uses(p, q *box, ch chan namer) (namer, bool) {
	p.n++
	bump(«p»)
	show(«p»)
	h := holder{«p», «p»}
	m := map[*box]namer{«p»: «p»}
	h.i = m[«p»]
	ch <- «p»
	*«q» = *«p»
	defer func() { bump(«q») }()
	return namer(«p»), «p» == q && «p» != nil
}

func main() {
	b := &box{}
	b.grow()
	alias(b)
	uses(first(«b»), b, make(chan namer, 1))
}
`

	emission := func(open, close string) string {
		text := strings.NewReplacer("«", open, "»", close).Replace(source)

		return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "pointers", map[string]string{"main.go": text}), "main.cs"))
	}

	plain := emission("", "")

	if !strings.Contains(plain, "var x = Ꮡp;") {
		t.Fatalf("the plain program does not take the pointer itself:\n%s", plain)
	}

	for _, form := range [][2]string{{"(", ")"}, {"((", "))"}} {
		if parenthesized := emission(form[0], form[1]); parenthesized != plain {
			t.Errorf("pointers in %s%s emit\n%s\nwant, as without them,\n%s", form[0], form[1], parenthesized, plain)
		}
	}
}
