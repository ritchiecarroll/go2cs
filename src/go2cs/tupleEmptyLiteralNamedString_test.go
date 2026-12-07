// tupleEmptyLiteralNamedString_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the untyped empty string literal in a multi-value assignment whose target has a DEFINED string type.
// The literal pre-pass casts every non-empty literal (`(@string)"…"`) and leaves the empty one to render as
// `""u8`; a tuple turns u8 off (a span is no ValueTuple element), so the empty literal rendered as a bare C# `""`,
// which converts to @string but to no defined string type: google.golang.org/protobuf's protoregistry
// `name, *s = protoreflect.Name((*s)), ""` over `type nameSuffix string`, and protodesc's
// `scope, ref = "", ref[1:]` (CS0029, which keeps 33 protobuf packages from building).
//
// Controls: a target typed exactly `string` keeps the bare literal, a non-empty literal keeps its cast, a type
// parameter constrained ~string keeps builtin.StringToType, and a return and a single assignment are unchanged.

package main

import (
	"strings"
	"testing"
)

const tupleEmptyLiteralFixture = `package main

import "strings"

type suffix string

type label string

type A = string

type N A

type N2 N

func (s *suffix) Pop() (name label) {
	if i := strings.IndexByte(string(*s), '.'); i >= 0 {
		name, *s = label((*s)[:i]), (*s)[i+1:]
	} else {
		name, *s = label(*s), ""
	}
	return name
}

func Swap() (suffix, suffix) {
	a, b := suffix("x"), suffix("y")
	a, b = b, ""
	return a, b
}

func ForInit() int {
	n := 0
	var s suffix
	for s, n = "", 0; n < 2; n++ {
	}
	return n + len(s)
}

func Chain() (N, N2, int) {
	var n N = "n"
	var n2 N2 = "n2"
	var k int
	n, k = "", 1
	n2, k = "", k+1
	return n, n2, k
}

func Plain() (string, int) {
	var s string
	var k int
	s, k = "", 1
	return s, k
}

func NonEmpty() suffix {
	var a suffix
	var k int
	a, k = "x.y", 2
	_ = k
	return a
}

func Generic[T ~string](seed T) (T, int) {
	t, k := seed, 0
	t, k = "", 1
	return t, k
}

func Ret() (suffix, error) { return "", nil }

func Single() suffix {
	var a suffix = "q"
	a = ""
	return a
}

func main() {}
`

func TestTupleEmptyLiteralToDefinedStringTakesTheGoStringCast(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/tupleempty", "tupleempty", tupleEmptyLiteralFixture)

		for _, want := range []string{
			`(name, s) = ((label)(@string)(s), (@string)"");`, // protoregistry's Pop, through the pointer receiver
			`(a, b) = (b, (@string)"");`,
			`for ((s, n) = ((@string)"", 0); n < 2; n++)`,
			`(n, k) = ((@string)"", 1);`,      // a definition over an alias of string
			`(n2, k) = ((@string)"", k + 1);`, // a definition over that definition
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("missing %q:\n%s", want, mainCs)
			}
		}

		for _, bare := range []string{`(b, "")`, `(s), "")`, `(s, n) = ("", 0)`, `(n, k) = ("", 1)`, `(n2, k) = ("", k + 1)`} {
			if strings.Contains(mainCs, bare) {
				t.Errorf("a defined string target still takes the bare C# literal %q (CS0029):\n%s", bare, mainCs)
			}
		}

		// Controls.
		for _, want := range []string{
			`(s, k) = ("", 1);`,                                     // a target typed exactly string keeps the bare literal
			`(a, k) = ((@string)"x.y", 2);`,                         // a non-empty literal keeps its cast
			`(t, k) = (builtin.StringToType<T>((@string)""u8), 1);`, // a ~string type parameter
			`return ((@string)"", default);`,                        // a return
			`a = ""u8;`,                                             // a single assignment
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("control: missing %q:\n%s", want, mainCs)
			}
		}
	})
}
