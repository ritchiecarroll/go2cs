// discardedDereference_test.go - Gbtc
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

func TestADiscardedDereferenceChecksItsPointer(t *testing.T) {
	const source = `package main

type inner struct{ v int }

type node struct {
	v    int
	w    int
	in   inner
	next *node
}

func (n *node) star()    { _ = *n }
func (n *node) field()   { _ = n.v }
func (n *node) nested()  { _ = n.in.v }
func (n *node) sum()     { _ = n.v + n.w }
func (n *node) either()  { _ = n == nil || n.v > 0 }
func (n *node) local()   { x := n.v; _ = x }
func (n *node) used() int { x := n.v; return x }
func (n *node) chain()   { _ = n.next.v }
func value(n node)       { _ = n.v }
func two(p, q *node)     { _ = p.v + q.v }
func shadow(p *node)     { _ = p.v; { p := &node{}; _ = p.v } }
func empty(p *node)      { switch p.v {}; switch p.v { default: println(1) }; if p.v > 0 {} }
func cases(p *node)      { switch p.v { case 1: } }
func decides(p *node)    { switch p.v { case 1: println(1) }; if p.v > 0 {} else { println(2) } }

func main() {
	n := &node{next: &node{}}
	n.star()
	n.field()
	n.nested()
	n.sum()
	n.either()
	n.local()
	n.chain()
	println(n.used())
	value(*n)
	two(n, n)
	shadow(n)
	empty(n)
	cases(n)
	decides(n)
}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "discarded", map[string]string{"main.go": source}), "main.cs"))

	body := func(name string) string {
		_, after, found := strings.Cut(text, " "+name+"(")

		if !found {
			t.Fatalf("no function %s:\n%s", name, text)
		}

		before, _, _ := strings.Cut(after, "\ninternal static ")
		return before
	}

	for name, want := range map[string]string{
		"star":   "_ = builtin.nonnil(ref n);",
		"field":  "_ = builtin.nonnil(ref n).v;",
		"nested": "_ = builtin.nonnil(ref n).@in.v;",
		"sum":    "_ = builtin.nonnil(ref n).v + n.w;",
		"either": "builtin.nonnil(ref n).v > 0;",
		"local":  "= builtin.nonnil(ref n).v;",
		"chain":  "builtin.nonnil(ref n).next",
		"two":    "_ = builtin.nonnil(ref p).v + builtin.nonnil(ref q).v;",
		"shadow": "_ = builtin.nonnil(ref p).v;",
		"empty":  "switch (builtin.nonnil(ref p).v) {",
		"cases":  "builtin.nonnil(ref p).v",
	} {
		if emitted := body(name); !strings.Contains(emitted, want) {
			t.Errorf("%s: want %q:\n%s", name, want, emitted)
		}
	}

	for name, count := range map[string]int{"used": 0, "value": 0, "sum": 1, "two": 2, "shadow": 1, "empty": 3, "cases": 1, "decides": 0} {
		if emitted := body(name); strings.Count(emitted, "nonnil") != count {
			t.Errorf("%s: want %d checks:\n%s", name, count, emitted)
		}
	}
}

func TestAnUnusedMethodValueChecksItsInterface(t *testing.T) {
	const source = `package main

type speaker interface{ speak() string }

func local(s speaker)            { f := s.speak; _ = f }
func typed(s speaker)            { var f func() string = s.speak; _ = f }
func assigned(s speaker)         { var f func() string; f = s.speak; _ = f }
func blank(s speaker)            { _ = s.speak }
func parens(s speaker)           { _ = (s.speak) }
func called(s speaker) string    { f := s.speak; return f() }
func compared(s speaker) bool    { f := s.speak; return f != nil }
func generic[T speaker](s T)     { f := s.speak; _ = f }

var global = func(s speaker) { f := s.speak; _ = f }

func main() {
	local(nil)
	typed(nil)
	assigned(nil)
	blank(nil)
	parens(nil)
	println(called(nil), compared(nil))
	generic[speaker](nil)
	global(nil)
}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "unusedvalue", map[string]string{"main.go": source}), "main.cs"))

	// compared has the check although it reads the variable: droppedMethodValues.go counts a call, a store, an argument and a
	// result as a read that keeps the delegate, and not a comparison with nil.
	for name, count := range map[string]int{
		"void local(": 1, "void typed(": 1, "void assigned(": 1, "void blank(": 1, "void parens(": 1, "string called(": 0,
		"bool compared(": 1, "void generic<": 0, "global = ": 1,
	} {
		_, after, found := strings.Cut(text, name)

		if !found {
			t.Fatalf("no %s:\n%s", name, text)
		}

		if body, _, _ := strings.Cut(after, "\ninternal static "); strings.Count(body, "builtin.nonnil(s).speak") != count {
			t.Errorf("%s: want the check %d times:\n%s", name, count, body)
		}
	}
}
