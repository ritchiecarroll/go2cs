// typeLiteralConstraint_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards exprIsTypeConstraint for a type literal that stands alone in a constraint: each is a term, an array too (issue 154), as
// the behavioral rows TypeLiteralConstraint and TypeParamArrayConstraint run them. A zero of a type parameter over an array takes
// its length from the constraint (arrayCoreZero), and one whose constraint states no array keeps golib's refusal by name.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestATypeLiteralAloneInAConstraintIsATerm(t *testing.T) {
	const source = `package main

type Bytes interface{ []byte }
type Quad interface{ [4]byte }
type Holder interface{ struct{ A [2]int } }
type Point interface{ struct{ X, Y int } }

func main() {}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "literals", map[string]string{"main.go": source}), "main.cs"))

	for _, name := range []string{"Bytes", "Point", "Quad", "Holder"} {
		declaration := text[strings.Index(text, "partial interface "+name):]
		declaration = declaration[:strings.Index(declaration, "{")]

		if strings.Contains(declaration, " :") {
			t.Errorf("%s: the term is written as a base interface:\n%s", name, declaration)
		}
	}
}

func TestAZeroTakesItsArrayLengthFromTheConstraint(t *testing.T) {
	const source = `package main

type pair[A interface{ [2]int }, B any] struct {
	a A
	b B
}

type one[A interface{ ~[2]int }] struct{ v A }

func Sized[A interface{ ~[2]int }]() (one[A], A) {
	var o one[A]
	var v A
	return o, v
}

func Mixed[A interface{ [2]int }, B any]() pair[A, B] {
	var p pair[A, B]
	return p
}

func Local[A interface{ [2]int }, B any]() any {
	type loc struct {
		a A
		b B
	}
	var l loc
	return l
}

func main() {
	var c one[[2]int]
	_ = c
}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "corezero", map[string]string{"main.go": source}), "main.cs"))

	for _, want := range []string{
		"internal A v = builtin.ArrayZero<A, nint>(2);",
		"one<A> o = new();",
		"A v = builtin.ArrayZero<A, nint>(2);",
		// B can be an array whose length nothing states: the zero stays refused by name, whole or field by field.
		"pair<A, B> p = builtin.GoZero<pair<A, B>, B>();",
		"Local_loc<A, B> l = new Local_loc<A, B>(a: builtin.ArrayZero<A, nint>(2), b: builtin.GoZero<B>());",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing: %s", want)
		}
	}

	if t.Failed() {
		t.Log(text)
	}
}
