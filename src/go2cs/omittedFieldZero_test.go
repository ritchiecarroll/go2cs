// omittedFieldZero_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards omittedFieldZero.go: a keyed literal that leaves out a field whose zero a type argument decides names that zero,
// and no other literal changes. ZeroValueNeedyStructPaths runs the forms against Go.

package main

import (
	"strings"
	"testing"
)

func TestOmittedFieldZero(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "omittedfield", `package main

import "fmt"

type S struct {
	id [3]int
	n  int
}

type Pair[K, V any] struct {
	k K
	v V
}

type Num[T ~int | ~float64] struct {
	x T
	n int
}

type Sized[T any] struct {
	a [2]T
	s S
	p *T
	n int
}

type holder struct {
	b Pair[int, S]
	n int
}

type wrap Pair[int, S]

func half[K, V any](k K) Pair[K, V]     { return Pair[K, V]{k: k} }
func whole[K, V any](k K, v V) Pair[K, V] { return Pair[K, V]{k: k, v: v} }
func num[T ~int | ~float64]() Num[T]    { return Num[T]{n: 1} }
func sized[T any]() Sized[T]            { return Sized[T]{n: 2} }

func main() {
	fmt.Println(half[int, S](1), whole(1, S{}), num[int](), sized[S]())
	fmt.Println(Pair[int, S]{k: 3}, Pair[int, string]{k: 4}, Pair[S, S]{}, holder{n: 5}, wrap{k: 6})
	fmt.Println([]Pair[int, S]{{k: 7}}, []*Pair[int, S]{{k: 8}}, Pair[int, holder]{k: 9})
}
`)

	for _, want := range []string{
		"new Pair<K, V>(k: k, v: golib.GoTypeArgZero.Of<V>())", // the type argument decides
		"new Pair<K, V>(k: k, v: v)",                           // nothing left out
		"new Num<T>(n: 1)",                                     // no struct is a ~int | ~float64
		"new Sized<T>(n: 2)",                                   // its own constructor builds a and s, and p is nil
		"new Pair<nint, S>(k: 3, v: new())",
		"new Pair<nint, @string>(k: 4)",
		"new Pair<S, S>()",
		"new holder(n: 5, b: new())",
		"new wrap(new Pair<nint, S>(k: 6, v: new()))",
		"(k: 7, v: new())",
		"(k: 8, v: new())",
		"new Pair<nint, holder>(k: 9, v: new())",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(mainCs)
	}
}
