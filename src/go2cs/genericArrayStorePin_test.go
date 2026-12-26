// genericArrayStorePin_test.go - Gbtc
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

const genericArrayStoreFixture = `package gas

type Box[T any] struct{ V T }

func set[T any](p *T, v T) { *p = v }

func fill[T any](s []T, v T) { s[0] = v }

func field[T any](b *Box[T], v T) { b.V = v }

func whole[T any](b *Box[T], c Box[T]) { *b = c }

func setArray[T ~[2]int](p *T, v T) { *p = v }

func exchange[T any](s []T, i, j int) { s[i], s[j] = s[j], s[i] }

func old[T any](p *T, v T) T { was := *p; *p = v; return was }

func addressed[T any](v, w T, f func(*T)) T { x := v; f(&x); x = w; return x }

func local[T any](v, w T) T { x := v; x = w; return x }

func entry[T any](m map[int]T, v T) { m[1] = v }

func number[T ~int | ~string](p *T, v T) { *p = v }

func mixed[T any](s []T, v T) T { x := v; x, s[0] = s[0], x; return x }
`

// TestGenericArrayStoreWritesInPlace pins the stores of a generic body whose type argument may own array storage. One that
// can write storage reached from outside the body (a pointer, a slice element, a field behind a pointer, an addressed
// local) copies INTO it, so that a slice of the array taken before the call sees the new values, as in Go. A store into the
// body's own local, and one into a map, keep the replacement: nothing names the inside of what they replace. A read that
// lives across such a store keeps its copy.
func TestGenericArrayStoreWritesInPlace(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "gas", map[string]string{"gas.go": genericArrayStoreFixture}), "gas.cs"))

	const into, swap = "assign", "swap"

	for _, want := range []string{
		"set<T>(ref T p, T v) { " + into + "(ref p, v); }",
		"fill<T>(slice<T> s, T v) { " + into + "(ref s[0], v); }",
		"field<T>(ref Box<T> b, T v) { " + into + "(ref b.V, v); }",
		"whole<T>(ref Box<T> b, Box<T> c) { b.AssignFrom(c); }",
		"{ " + into + "(ref p, v); }",
		"exchange<T>(slice<T> s, nint i, nint j) { " + swap + "(ref s[i], ref s[j]); }",
		"var was = p.ΔCopy();",
		into + "(ref x, w);",
		"x = w;",
		"m[1] = v.ΔCopy();",
		"number<T>(ref T p, T v)",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %s", want)
		}
	}

	if number := emitted[strings.Index(emitted, " number<T>"):]; strings.Contains(number[:strings.Index(number, "}")], "assign(") {
		t.Errorf("a type parameter with no array in its type set needs no in-place store")
	}

	if t.Failed() {
		t.Log(emitted)
	}
}

const genericArrayStoreNamesFixture = `package main

type heap[T any] struct{ s []T }

func (h *heap[T]) swap(i, j int) { h.s[i], h.s[j] = h.s[j], h.s[i] }

func set[T any](p *T, assign T) { *p = assign }

func put[T any](p *T, v T) { *p = v }

func main() {
	h := heap[[2]int]{s: make([][2]int, 2)}
	h.swap(0, 1)
	set(&h.s[0], h.s[1])
	put(&h.s[1], h.s[0])
}
`

// TestGenericArrayStoreCallsGolibBesideGosNames holds golib's swap and assign apart from the program's own. A parameter of
// the name binds first, so the call is qualified there (golibCall). A method of the name would too, as a member of the
// package class of main; its body takes the suffix form instead, since both names are golib's (golibBuiltinMembers).
func TestGenericArrayStoreCallsGolibBesideGosNames(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "gasn", map[string]string{"main.go": genericArrayStoreNamesFixture}), "main.cs"))

	for _, want := range []string{
		"void swap⁔<T>(/*this*/ ref heap<T> h, nint i, nint j) { swap(ref h.s[i], ref h.s[j]); }",
		"builtin.assign(ref p, assign);",
		"put<T>(ref T p, T v) { assign(ref p, v); }",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
