// sstringCapture_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards that no lambda of the emitted C# reads an sstring declared outside it, which C# refuses (CS8175): neither a local
// `s := string(b)` nor the temporary that repeated conversions share (emitsLambda). The behavioral row SStringElision
// runs the same shapes.

package main

import (
	"strings"
	"testing"
)

func TestALocalStringThatALambdaReadsIsNoView(t *testing.T) {
	cases := []struct {
		name string
		view bool
		body string
	}{
		{"readInALiteral", false, `s := string(b); return func() bool { return s == "a" }()`},
		{"readInALiteralOfALiteral", false, `s := string(b); f := func() func() int { return func() int { return len(s) } }; return f()() > 0`},
		{"readInTheBodyOfARangeOverAFunc", false, `s := string(b); n := 0; for range words { n += len(s) }; return n > 0`},
		{"declaredAndReadInALiteral", true, `f := func() bool { s := string(b); return s == "a" }; return f()`},
		{"declaredAndReadInTheBodyOfARangeOverAFunc", true, `n := 0; for range words { s := string(b); n += len(s) }; return n > 0`},
		{"besideALiteral", true, `s := string(b); f := func() int { return 1 }; return s == "a" && f != nil`},
	}

	source := &strings.Builder{}
	source.WriteString("package main\n\nfunc words(yield func(string) bool) { _ = yield(\"a\") && yield(\"b\") }\n\nfunc main() {}\n")

	for _, c := range cases {
		source.WriteString("\nfunc " + c.name + "(b []byte) bool {\n" + c.body + "\n}\n")
	}

	mainCs := convertTypeParamArrayProbe(t, "viewcapture", source.String())

	for _, c := range cases {
		body := liftFunctionBody(t, mainCs, " bool "+c.name+"(")

		if got := strings.Contains(body, "sstring s = "); got != c.view {
			t.Errorf("%s: s is a view: %t, want %t:\n%s", c.name, got, c.view, body)
		}
	}
}

// Repeated conversions in place share one temporary, a view, which the body of a range over a func cannot hold.
func TestASharedStringViewStaysOutOfARangeOverAFunc(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "viewshared", `package main

func words(yield func(string) bool) { _ = yield("a") && yield("b") }

func overFunc(b []byte) (n int) {
	for w := range words {
		if string(b) == w || string(b) == "c" {
			n++
		}
	}
	return
}

func overSlice(b []byte, list []string) (n int) {
	for _, w := range list {
		if string(b) == w || string(b) == "c" {
			n++
		}
	}
	return
}

func main() {}
`)

	if body := liftFunctionBody(t, mainCs, " overFunc("); strings.Contains(body, "sstring b") {
		t.Errorf("the body of a range over a func reads a shared view:\n%s", body)
	}

	if body := liftFunctionBody(t, mainCs, " overSlice("); !strings.Contains(body, "sstring b") {
		t.Errorf("control: a loop over a slice shares one view:\n%s", body)
	}
}
