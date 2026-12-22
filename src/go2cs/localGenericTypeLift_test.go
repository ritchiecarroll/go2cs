// localGenericTypeLift_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"regexp"
	"strings"
	"testing"
)

const localGenericTypeSource = `package main

type stringer interface{ String() string }

type named string

func (n named) String() string { return string(n) }

func main() {
	type LN[T any] int
	type LS[T any] []T
	type LA[T any] [2]T
	type LC[T any] chan T
	type LM[K comparable, V any] map[K]V
	type LF[T any] func(T) T
	type LP[T any] struct {
		X    T
		next *LP[T]
	}
	type LW[T any] LP[T]
	type LSI LS[int]
	type LI[T any] interface{ String() T }

	n := LN[bool](5)
	s := append(LS[int]{1}, 2)
	a := LA[string]{"p", "q"}
	c := make(LC[int], 1)
	m := LM[string, int]{"k": 1}
	f := LF[int](func(i int) int { return i * 2 })
	p := &LP[string]{X: "a"}
	p.next = &LP[string]{X: "b"}
	w := LW[int]{X: 6}
	ps := []LP[int]{{X: 1}}
	mp := map[string]*LP[int]{"z": {X: 3}}
	total := func(q LS[int]) int { return len(q) }
	var i LI[string] = named("n")
	var e any = LP[int]{X: 7}
	_, ok := e.(LP[int])
	var z LP[bool]
	c <- 4
	println(int(n), len(s), a[1], <-c, m["k"], f(21), p.next.X, w.X, ps[0].X, mp["z"].X, total(s), i.String(), ok, z.X, LSI{8}[0], *new(LN[int]))
}

func other() {
	type LI[V, K any] interface{ String() K }
	var i LI[int, string] = named("o")
	println(i.String())
}
`

// TestLocalGenericTypeNamesItsLift pins a GENERIC type declared in a function. It is lifted to member level as every
// other local type is, `main_LS<T>`, and each use names the lift at the instantiation's arguments, `main_LS<nint>`: the
// lift is registered under the declaration, and an instantiation is another types.Type, so every use kept the Go name
// (CS0246). A local generic INTERFACE declares its own parameters too, and is never reused by its signature's text: the
// `String() K` of two declarations names two different parameters.
func TestLocalGenericTypeNamesItsLift(t *testing.T) {
	isolateConverterPathGlobals(t)
	source := strings.Join(convertWithoutComments(t, localGenericTypeSource), "\n")

	for _, want := range []string{
		"partial struct main_LS<T> /*[]T*/;",
		"partial interface main_LI<T> ",
		"partial interface other_LI<V, K> ",
		"public T X;\n    internal ж<main_LP<T>> next;",
		"partial struct main_LW<T> /*main_LP<T>*/;",
		"partial struct main_LSI /*main_LS<nint>*/;",
		"(main_LN<bool>)5",
		"new main_LA<@string>(",
		"new main_LC<nint>(1)",
		"new main_LM<@string, nint>(",
		"new main_LF<nint>(",
		"Ꮡ(new main_LP<@string>(",
		"new main_LW<nint>(new main_LP<nint>(",
		"slice<main_LP<nint>>(",
		"map<@string, ж<main_LP<nint>>>",
		"(main_LS<nint> q)",
		"main_LI<@string> i = ",
		"other_LI<nint, @string> i = ",
		"._<main_LP<nint>>(ᐧ)",
		"main_LP<bool> z = default;",
		"@new<main_LN<nint>>()",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing\n  %s", want)
		}
	}

	if bare := regexp.MustCompile(`(^|[^_\w])L[A-Z]+<[^>]*>`).FindAllString(source, -1); len(bare) > 0 {
		t.Errorf("%d uses keep the Go name, which declares nothing: %q", len(bare), bare)
	}

	if t.Failed() {
		t.Log(source)
	}
}
