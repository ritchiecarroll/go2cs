// genericFuncLocalType_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

const genericFuncLocalTypeSource = `package main

type other[T any] struct{ v T }

func key[T any](v any) any {
	type key struct{}
	type num int
	type list []int
	type over other[int]
	type keys map[key]num
	type ptr *int
	type alias = key
	type tees = []T
	type plain = other[int]
	type seen interface{ Seen(key) bool }
	anon := struct{ k key }{}
	var t tees
	var p plain
	var i seen
	var q ptr
	_, ok := v.(key)
	return []any{key{}, num(1), list{2}, over{3}, keys{alias{}: 4}, anon, t, p, i == nil, q == nil, ok}
}

func (o *other[V]) mark() any {
	type mark struct{ n int }
	return func() any { return &mark{1} }()
}

func ordinary() any {
	type kept struct{}
	return kept{}
}

func main() { key[int](new(other[string]).mark()); ordinary() }
`

// TestAGenericFunctionsLocalTypesBindItsParameters pins that a defined type declared in a generic function binds the
// function's type parameters whether or not it names one, since Go gives each instantiation a type of its own. A struct
// that bound none was one C# type, so key[int]() equalled key[string](). What names such a type binds them too, and an
// alias of one is its target at every use, for its using directive would name a T that is out of scope.
func TestAGenericFunctionsLocalTypesBindItsParameters(t *testing.T) {
	isolateConverterPathGlobals(t)
	source := strings.Join(convertWithoutComments(t, genericFuncLocalTypeSource), "\n")

	for _, want := range []string{
		"partial struct key_key<T> ",
		"partial struct key_num<T> /*num:nint*/;",
		"partial struct key_list<T> /*[]nint*/;",
		"partial struct key_over<T> /*other<nint>*/;",
		"partial struct key_keys<T> /*map[key_key<T>, key_num<T>]*/;",
		"partial struct key_ptr<T> /*ж<nint>*/;",
		"partial interface key_seen<T> ",
		"partial struct key_anon<T> ",
		"partial struct mark_mark<V> ",
		"partial struct ordinary_kept ",
		"[new key_key<T>()] = 4",
		"slice<T> t = default;",
		"._<key_key<T>>(ᐧ)",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing\n  %s", want)
		}
	}

	if strings.Contains(source, "go.T") {
		t.Error("a using directive names the function's type parameter")
	}

	if t.Failed() {
		t.Log(source)
	}
}

const genericEmptyInterfaceSource = `package main

type E[T any] interface{}

type A[K comparable, V any] any

type holder[T any] struct {
	one E[T]
	all []E[T]
	by  map[string]A[string, T]
}

func wrap[T any](v T) E[T] { return v }

func is(x any) bool {
	switch x.(type) {
	case E[int]:
		return true
	}
	return false
}

func main() {
	h := holder[int]{one: E[int](1), all: []E[int]{wrap(2)}}
	println(h.one != nil, is(3), len(h.all), len(h.by))
}
`

// TestAGenericTypeOverTheEmptyInterfaceIsAny pins that a generic defined type over the empty interface is written as any
// at each use, as a generic alias is written as its target: nothing declared the E<T> its uses named (CS0246), and the
// form over the name any was refused (GO2CS2024).
func TestAGenericTypeOverTheEmptyInterfaceIsAny(t *testing.T) {
	isolateConverterPathGlobals(t)
	source := strings.Join(convertWithoutComments(t, genericEmptyInterfaceSource), "\n")

	for _, want := range []string{
		"internal any one;",
		"internal slice<any> all;",
		"internal map<@string, any> by;",
		"any wrap<T>(T v)",
		"slice<any>([wrap<nint>(2)])",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing\n  %s", want)
		}
	}

	for _, refused := range []string{"E<", "A<"} {
		if strings.Contains(source, refused) {
			t.Errorf("a use still names %s…>, which nothing declares", refused)
		}
	}

	if t.Failed() {
		t.Log(source)
	}
}
