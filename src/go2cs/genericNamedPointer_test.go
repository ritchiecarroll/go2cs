// genericNamedPointer_test.go - Gbtc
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

// TestGenericNamedPointersDeclareTheirTypeParameters holds the declarations of the pointer types that GO2CS2022 refused:
// a named pointer type with type parameters, a type defined over one, and a pointer type that a generic function or
// method declares. The behavioral row GenericNamedPointers runs them.
func TestGenericNamedPointersDeclareTheirTypeParameters(t *testing.T) {
	const source = `package main

type pair struct{ A int }

type G[T any] *T
type G2 G[pair]
type G3[T any] G[T]
type C[K comparable, V any] *map[K]V
type P *pair

type W[T any] struct{ v T }

func (w *W[T]) m() { type pt *[]T; var _ pt }

func own() { type L[T any] *T; var _ L[int] }

func over[T any]() { type pt *T; var _ pt }

func plain[T any]() any { type pt *pair; return pt(nil) }

func node[T any]() { type node struct{ next *node; v T }; type np *node; var _ np }

func literal[T any]() { _ = func() { type pt *map[int]T; var _ pt } }

func deep[T any]() { type d *[][][][][][][][][]T; var _ d }

func use(x *int, p G[pair]) (G[int], G3[pair], C[int, string]) {
	return G[int](x), G3[pair](p), C[int, string](nil)
}

func main() {}
`

	output, emitted, err := convertGenericInstantiationFixture(t, source)

	if err != nil {
		t.Fatalf("the conversion failed: %v\n%s", err, output)
	}

	for _, want := range []string{
		"partial struct G<T> /*ж<T>*/;",
		"partial struct G2 /*ж<pair>*/;",
		"partial struct G3<T> /*ж<T>*/;",
		"partial struct C<K, V> /*ж<map<K, V>>*/;",
		"partial struct P /*ж<pair>*/;",
		"partial struct m_pt<T> /*ж<slice<T>>*/;",
		"partial struct own_L<T> /*ж<T>*/;",
		"partial struct over_pt<T> /*ж<T>*/;",
		// It names no type parameter of the function, and is a type of its own for each instantiation all the same.
		"partial struct plain_pt<T> /*ж<pair>*/;",
		"partial struct node_np<T> /*ж<node_node<T>>*/;",
		"partial struct literal_pt<T> /*ж<map<nint, T>>*/;",
		"partial struct deep_d<T> /*ж<slice<slice<slice<slice<slice<slice<slice<slice<slice<T>>>>>>>>>>*/;",
		"new G<nint>(",
		"new G3<pair>((ж<pair>)",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %q", want)
		}
	}

	if t.Failed() {
		t.Log(output, emitted)
	}
}

// TestGenericPointersOverAnUnnamedStruct holds a named pointer type whose pointee is an unnamed struct that names the
// type's parameters: the struct lifts with the parameters, one lift serves two declarations of one shape, and the struct
// written out at a type argument the package gives such a type names the lift. The row GenericNamedPointers runs them.
func TestGenericPointersOverAnUnnamedStruct(t *testing.T) {
	const source = `package main

type Pair[K comparable, V any] *struct { Key K; Val V }
type Cell[T any] *struct{ Val T }
type Other[U any] *struct{ Val U }
type Rows[T any] *[]struct{ A T }
type Plain[T any] *struct{ N int }
type First[T any] *struct{ V T }
type Second[V any] *struct{ V V }
type chain[T any] *struct{ Next *chain[T] }

func makePair[A comparable, B any](a A, b B) Pair[A, B] {
	return &struct{ Key A; Val B }{a, b}
}

func use() {
	_ = makePair("a", 1)
	_ = Pair[int, string](&struct{ Key int; Val string }{3, "x"})
	_ = Rows[bool](&[]struct{ A bool }{{true}})
	_ = Plain[string](&struct{ N int }{7})
	_ = &struct{ Key, Val int }{1, 2}
	_ = First[int](Second[int](nil)).V
}

func main() {}
`

	output, emitted, err := convertGenericInstantiationFixture(t, source)

	if err != nil {
		t.Fatalf("the conversion failed: %v\n%s", err, output)
	}

	for _, want := range []string{
		"partial struct Pair<K, V> /*ж<Δtype<K, V>>*/;",
		"partial struct Cell<T> /*ж<Δtypeᴛ1<T>>*/;",
		"partial struct Other<U> /*ж<Δtypeᴛ1<U>>*/;",
		"partial struct Rows<T> /*ж<slice<Δtypeᴛ2<T>>>*/;",
		"partial struct Plain<T> /*ж<Δtypeᴛ3>*/;",
		"new Δtype<A, B>(",
		"new Δtype<nint, @string>(",
		"slice<Δtypeᴛ2<bool>>",
		"new Δtypeᴛ3(7)",
		"new use_type(", // no pointer type of the package has it
		"public T ΔV;",  // one name of the field, though only Second's parameter is its name
		").Value.ΔV;",
		"partial struct Second<V> /*ж<Δtypeᴛ4<V>>*/;",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %q", want)
		}
	}

	if t.Failed() {
		t.Log(output, emitted)
	}
}
