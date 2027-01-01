// sstringViewLifetime_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards where `s := string(b)` may be a view of b's bytes, an sstring, and where it must be the copy Go makes
// (sstringViewLifetime.go). The behavioral row SStringElision runs the same shapes.

package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestALocalStringViewsItsBytesOnlyWhileNothingWritesThem(t *testing.T) {
	// Each body sees `b []byte`, `r *reader` whose next() writes, `n int` and `c chan int`, and has the local s.
	cases := []struct {
		name string
		view bool
		body string
	}{
		{"compared", true, `s := string(b); return s == "x"`},
		{"chainOfReturns", true, `s := string(b); if s == "a" { r.next(); return true } else if s == "b" { r.next(); return false }; return s == "c"`},
		{"writeAfterTheLastRead", true, `s := string(b); x := s == "a"; r.next(); return x`},
		{"argumentOfACall", true, `s := string(b); return check(s == "a", len(s))`},
		{"lengthAfterAWrite", true, `s := string(b); r.next(); return len(s) == 3`},
		{"loopWithoutAWrite", true, `s := string(b); for i := 0; i < len(s); i++ { if s[i] == 'x' { n++ } }; return s == "a"`},
		{"declaredInTheLoop", true, `for i := 0; i < 2; i++ { s := string(b); if s == "a" { n++ }; r.next() }; return n > 0`},
		{"storeIntoALocal", true, `s := string(b); var p struct{ a [3]int }; p.a[1] = 2; n = p.a[1]; n++; return s == "a" && n == 3`},
		{"storeIntoAMap", true, `s := string(b); m := map[string]int{}; m["x"] = 2; return s == "a" && m["x"] == 2`},
		{"panicEndsItsList", true, `s := string(b); if n > 9 { r.next(); panic("x") }; return s == "a"`},
		{"breakEndsItsList", true, `s := string(b); for { if n > 1 { break; r.next() }; n++ }; return s == "a"`},
		{"continueBeforeAWrite", true, `for i := 0; i < 2; i++ { s := string(b); if s == "a" { r.next(); continue }; if s == "b" { n++ } }; return n > 0`},
		{"defaultLast", true, `s := string(b); switch s { case "a": r.next(); return true; default: return s == "b" }`},
		{"declaredAndReadInALiteral", true, `f := func() bool { s := string(b); return s == "a" }; return f()`},

		{"callBetween", false, `s := string(b); r.next(); return s == "a"`},
		{"callInTheLoop", false, `s := string(b); for i := 0; i < 2; i++ { if s == "a" { n++ }; r.next() }; return n > 0`},
		{"callInAClause", false, `s := string(b); switch n { case 1: r.next(); case 2: }; return s == "a"`},
		{"clauseFallsThrough", false, `s := string(b); switch n { case 1: r.next(); fallthrough; case 2: return s == "a" }; return false`},
		{"gotoBack", false, `s := string(b); again: if s == "a" { n++; r.next(); goto again }; return n > 0`},
		{"laterTurnOfARange", false, `s := string(b); for range 2 { if s == "a" { n++ }; r.next() }; return n > 0`},
		{"callInABranch", false, `s := string(b); if n > 1 { r.next() }; return s == "a"`},
		{"callBesideTheRead", false, `s := string(b); return check(s == "a", r.next())`},
		{"callOfTheIndex", false, `s := string(b); return s[r.next()] == 'a'`},
		{"storeThroughASecondSlice", false, `d := b[:]; s := string(b); d[0] = 1; return s == "a"`},
		{"copyBetween", false, `d := b[:]; s := string(b); copy(d, "zz"); return s == "a"`},
		{"appendBetween", false, `d := b[:0]; s := string(b); d = append(d, 'z'); return s == "a" && len(d) == 1`},
		{"storeThroughAPointer", false, `p := (*[1]byte)(b); s := string(p[:]); *p = [1]byte{2}; return s == "a"`},
		{"storeIntoASlicedArray", false, `var a [3]byte; d := a[:]; s := string(d); a[0] = 1; return s == "a"`},
		{"storeIntoASlicedArrayOfAStruct", false, `var h struct{ a [3]byte }; d := h.a[:]; s := string(d); h.a = [3]byte{1}; return s == "a"`},
		{"storeThroughAPointerToALocal", false, `q := &n; s := string(b); n = 2; return s == "a" && *q == 2`},
		{"storeOfAWiderNumber", false, `d := b[:]; w := wide(d); s := string(b); w[0] = 7; return s == "a"`},
		{"storeIntoAPackageVariable", false, `s := string(b); total = 7; return s == "a"`},
		{"storeThroughAField", false, `s := string(b); r.size = 7; return s == "a"`},
		{"breakAfterAWrite", false, `s := string(b); for { if n > 1 { r.next(); break }; n++ }; return s == "a"`},
		{"caseLabelAfterAWrite", false, `s := string(b); switch { case r.next() == 1: case s == "a": return true }; return false`},
		{"storeIntoAVariableOfTheFunctionAround", false, `q := &n; return func() bool { s := string(b); n = 2; return s == "a" && *q == 2 }()`},
		{"breakThenAReturn", false, `s := string(b); for { if n > 1 { r.next(); if n > 2 { break }; return false }; n++ }; return s == "a"`},
		{"breakThenAPanic", false, `s := string(b); for { if n > 1 { r.next(); if n > 2 { break }; panic("x") }; n++ }; return s == "a"`},
		{"breakOfASwitchThenAReturn", false, `s := string(b); switch n { case 1: if r.next() == 0 { break }; return false; default: return false }; return s == "a"`},
		{"breakToALabel", false, `s := string(b); outer: for { switch { case n > 1: r.next(); if n > 2 { break outer }; return false; default: return false } }; return s == "a"`},
		{"continueThenAReturn", false, `s := string(b); for i := 0; i < 2; i++ { if s == "a" { n++ }; if n < 9 { r.next(); if n > 0 { continue }; return false } }; return n > 1`},
		{"continueToALabel", false, `s := string(b); outer: for range 2 { if s == "a" { n++ }; for n < 9 { if n > 0 { r.next(); if n > 1 { continue outer }; return false } } }; return n > 1`},
		{"storeBesideADeclaration", false, `a := [3]byte{1}; d := a[:]; s := string(d); a, k := [3]byte{2}, 1; return s == "a" && k == 1 && a[0] == 2`},
		{"closeBetween", false, `s := string(b); close(c); return s == "a"`},
		{"defaultBeforeALabel", false, `s := string(b); switch n { default: return s == "a"; case r.next(): }; return false`},
		{"labelWritesBeforeTheTagIsReadAgain", false, `s := string(b); switch s { case string(b[r.next():]): return false; case "a": return true }; return false`},
		{"valueOfALaterCase", false, `d := make(chan bool, 1); s := string(b); select { case c <- r.next(): case d <- s == "a": }; return <-d`},
		{"receiveBetween", false, `s := string(b); <-c; return s == "a"`},
		{"selectBetween", false, `s := string(b); select { case <-c: default: }; return s == "a"`},
	}

	source := &strings.Builder{}
	source.WriteString(`package main

import "unsafe"

type reader struct {
	buf  []byte
	size int
}

var total int

func wide(b []byte) []uint32 { return unsafe.Slice((*uint32)(unsafe.Pointer(&b[0])), len(b)/4) }

func (r *reader) next() int { r.buf[0]++; return 0 }

func check(x bool, _ int) bool { return x }

func words(yield func(string) bool) { _ = yield("a") && yield("b") }

func main() {}
`)

	for _, c := range cases {
		fmt.Fprintf(source, "\nfunc %s(r *reader, b []byte, n int, c chan int) bool {\n%s\n}\n", c.name, c.body)
	}

	mainCs := convertTypeParamArrayProbe(t, "viewlifetime", source.String())

	for _, c := range cases {
		body := liftFunctionBody(t, mainCs, " bool "+c.name+"(")

		if got := strings.Contains(body, "sstring s = "); got != c.view {
			t.Errorf("%s: s is a view: %t, want %t:\n%s", c.name, got, c.view, body)
		}
	}
}
