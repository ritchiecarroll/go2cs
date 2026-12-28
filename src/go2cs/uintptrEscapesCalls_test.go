// uintptrEscapesCalls_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestUintptrEscapesDirectiveMarksTheNextFunction pins which declaration takes the directive: gc gives it to the one after
// it, across a blank line and other comments, and never to a later one or from inside a body.
func TestUintptrEscapesDirectiveMarksTheNextFunction(t *testing.T) {
	const source = `package marks

//go:uintptrescapes
func adjacent(a uintptr) {}

//go:uintptrescapes

// blank has a comment of its own.
func blank(a uintptr) {}

func after(a uintptr) {}

//go:uintptrescapes
//go:noinline
func two(a uintptr) {}

func inside(a uintptr) {
	//go:uintptrescapes
	_ = a
}

//go:uintptrescapes
var taken uintptr

func afterVar(a uintptr) {}

// The words go:uintptrescapes in a text are no directive.
func text(a uintptr) {}

type P struct{}

//go:uintptrescapes
func (P) Method(a uintptr) {}
`
	file, err := parser.ParseFile(token.NewFileSet(), "marks.go", source, parser.ParseComments)

	if err != nil {
		t.Fatal(err)
	}

	var names []string

	for _, decl := range uintptrEscapesDecls(file) {
		names = append(names, decl.Name.Name)
	}

	if want := []string{"adjacent", "blank", "two", "Method"}; !slices.Equal(names, want) {
		t.Errorf("marked functions: got %v, want %v", names, want)
	}
}

const uintptrEscapesFixture = `package main

import "unsafe"

type proc struct{}

//go:uintptrescapes
func (p *proc) Call(a ...uintptr) uintptr { return a[0] }

//go:uintptrescapes
func same[T any](kept T, a uintptr) T { return kept }

func plain(a uintptr) uintptr { return a }

func statement(p *proc, b []byte) { p.Call(uintptr(unsafe.Pointer(&b[0])), 1) }

func instance(b []byte) int { return same[int](1, uintptr(unsafe.Pointer(&b[0]))) }

func deferred(p *proc, b []byte) { defer p.Call(uintptr(unsafe.Pointer(&b[0]))) }

func spawned(p *proc, b []byte) { go p.Call(uintptr(unsafe.Pointer(&b[0]))) }

func condition(p *proc, b []byte) int {
	n := 0
	for i := 0; p.Call(uintptr(unsafe.Pointer(&b[i]))) == 0; i++ {
		n++
	}
	return n
}

var first = new(proc).Call(uintptr(unsafe.Pointer(new(byte))))

func label(p *proc, b []byte, n uintptr) int {
	switch {
	case n > 1 && p.Call(uintptr(unsafe.Pointer(&b[0]))) == n:
		return 1
	}
	return 0
}

func unmarked(b []byte) { plain(uintptr(unsafe.Pointer(&b[0]))) }

func funcValue(p *proc, b []byte) {
	call := p.Call
	call(uintptr(unsafe.Pointer(&b[0])))
}

func noPointer(p *proc, a uintptr) { p.Call(a, 1) }

func main() {}
`

// TestUintptrEscapesCallKeepsItsPointers pins where a call of a marked function keeps the box of a pointer argument: after
// the call, on the statement's own path or in the thunk that makes the call. The other forms keep nothing.
func TestUintptrEscapesCallKeepsItsPointers(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertFunnelFixture(t, "example.com/uintptrescapes", "uintptrescapes", uintptrEscapesFixture)

	for name, written := range map[string]string{"statement": "(uintptr)ᴋ", "instance": "(uintptr)ᴋ", "deferred": "Call(ᴛ1); ",
		"spawned": "Call(ᴛ1); ", "condition": "(uintptr)ᴋ"} {
		body := strings.Join(functionBody(t, mainCs, name), "\n")
		call := strings.Index(body, written)
		keep := strings.Index(body, "System.GC.KeepAlive(ᴋ")

		if call < 0 || keep < call {
			t.Errorf("%s: expected the box named for the call and kept after it (call %d, keep %d):\n%s", name, call, keep, body)
		}
	}

	const held = "GoHeldPointer.Until("
	const taken = "GoHeldPointer.Take("

	mainLines := strings.Split(mainCs, "\n")

	for name, body := range map[string]string{
		"label": strings.Join(functionBody(t, mainCs, "label"), "\n"),
		"first": mainLines[lineContaining(t, mainLines, " first = ")],
	} {
		if until, take := strings.Index(body, held), strings.Index(body, taken); until < 0 || take < until || !regexp.MustCompile(`out var ᴋ\d+\)\).*, ᴋ\d+\)`).MatchString(body) {
			t.Errorf("%s: expected the call's expression to keep the box until the call returns:\n%s", name, body)
		}
	}

	for _, name := range []string{"unmarked", "funcValue", "noPointer"} {
		if body := strings.Join(functionBody(t, mainCs, name), "\n"); strings.Contains(body, "KeepAlive") || strings.Contains(body, held) {
			t.Errorf("%s: expected no KeepAlive:\n%s", name, body)
		}
	}
}
