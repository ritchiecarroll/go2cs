// shapeWitnessLayout_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

// shapeWitnessLayoutFixture holds pairs of generic declarations that do and do not place their shape witnesses alike.
const shapeWitnessLayoutFixture = `package swl

type Object interface {
	comparable
	GetName() string
}

// Item's methods call T's, so it carries the witness.
type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return i.Obj.GetName() }

// TypedInformer hands T to Item, so it carries the witness at position 0, as typedInformer does.
type TypedInformer[T Object] interface{ First() Item[T] }

type typedInformer[T Object] struct{ items []T }

func (s typedInformer[T]) First() Item[T] { return Item[T]{Obj: s.items[0]} }

// Plain and plainBox carry no witness.
type Plain[T any] interface{ Get() T }

type plainBox[T any] struct{ v T }

func (b *plainBox[T]) Get() T { return b.v }

// Left carries its witness at position 0, right at position 1.
type Left[A Object, B any] interface{ L() Item[A] }

type right[A any, B Object] struct{ b []B }

func (r right[A, B]) R() string { return r.b[0].GetName() }
`

// TestShapeWitnessSameLayout pins the predicate the definition records read (genericInterfaceRecordName): two
// declarations correspond position by position in C# only when both carry no witness, or both carry witnesses at the
// same positions for the same constraint. The false rows are its red arms: a predicate that compares Go arity alone
// admits them, and go2cs-gen would construct the interface over the wrong parameters.
func TestShapeWitnessSameLayout(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "swl", shapeWitnessLayoutFixture)
	shapeWitnessDecls = computeShapeWitnessSelection(pkg)

	lookup := func(name string) types.Object {
		object := pkg.Types.Scope().Lookup(name)

		if object == nil {
			t.Fatalf("fixture declares no %s", name)
		}

		return object
	}

	for _, row := range []struct {
		a, b string
		want bool
	}{
		{"typedInformer", "TypedInformer", true},
		{"plainBox", "Plain", true},
		{"typedInformer", "Plain", false},
		{"plainBox", "TypedInformer", false},
		{"right", "Left", false},
	} {
		if got := shapeWitnessSameLayout(lookup(row.a), lookup(row.b)); got != row.want {
			t.Errorf("shapeWitnessSameLayout(%s, %s) = %v, want %v", row.a, row.b, got, row.want)
		}
	}
}

// identityRecordFixture holds client-go's identity cast (a pointer to a local generic struct returned as a local generic
// interface over the struct's own type parameter) beside the near misses the definition record must not carry.
const identityRecordFixture = `package irf

type Object interface {
	comparable
	GetName() string
}

type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return i.Obj.GetName() }

type TypedInformer[T Object] interface{ First() Item[T] }

type typedInformer[T Object] struct{ items []T }

func (s typedInformer[T]) First() Item[T] { return Item[T]{Obj: s.items[0]} }

func Identity[T Object]() TypedInformer[T] { return &typedInformer[T]{} }

type Swapped[V any, K Object] interface{ Get() Item[K] }

type Single[K Object] interface{ Get() Item[K] }

type swapped[K Object, V any] struct{ k K }

func (s swapped[K, V]) Get() Item[K] { return Item[K]{Obj: s.k} }

func Permuted[K Object, V any]() Swapped[V, K] { return &swapped[K, V]{} }

func Subset[K Object, V any]() Single[K] { return &swapped[K, V]{} }

type Loose[T any] interface{ Count() int }

type tight[T Object] struct{ items []T }

func (s tight[T]) Count() int { return len(s.items[0].GetName()) }

func Mismatch[T Object]() Loose[T] { return &tight[T]{} }

type Plain[T Object] interface{ Count() int }

func Dropped[T Object]() Plain[T] { return &tight[T]{} }

type Second[V Object] interface{ Take(v V) }

type taker[K any, V Object] struct{ names []string }

func (t *taker[K, V]) Take(v V) { t.names = append(t.names, v.GetName()) }

func Chosen[K any, V Object]() Second[V] { return &taker[K, V]{} }

type MarkerPtr[T any] interface {
	*T
	Mark()
}

type Maker[P MarkerPtr[T], T any] interface{ Make() P }

type maker[P MarkerPtr[T], T any] struct{ v T }

func (m *maker[P, T]) Make() P {
	p := P(&m.v)
	p.Mark()
	return p
}

func Erased[P MarkerPtr[T], T any]() Maker[P, T] { return &maker[P, T]{} }
`

// TestGenericInterfaceRecordNameWitnessCarrier pins which casts of a shape-witness carrier take a definition record.
// The identity cast takes typeof(TypedInformer<,>), its witness parameter counted (client-go tools/cache, L4b). A
// permutation (Swapped[V, K] from swapped[K, V]) and a subset (Single[K] from swapped[K, V]) of a carrier interface take
// none: go2cs-gen lands each witness parameter by the struct's position, so a record there would name an adapter over
// the wrong parameters. An interface that carries no witness names the struct's Go parameters by position, whatever the
// struct carries: Loose[T any] or Plain[T Object] from tight[T Object], Second[V] from taker[K, V], and
// Maker[T, P], whose pointer-method P drops, from maker[T, P].
func TestGenericInterfaceRecordNameWitnessCarrier(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "irf", identityRecordFixture)
	shapeWitnessDecls = computeShapeWitnessSelection(pkg)

	for _, row := range []struct {
		fn, iface, want string
		positions       []int
	}{
		{"Identity", "TypedInformer<T, TΔObject>", "typeof(TypedInformer<,>)", nil},
		{"Permuted", "Swapped<V, K, KΔObject>", "", nil},
		{"Subset", "Single<K, KΔObject>", "", nil},
		{"Mismatch", "Loose<T>", "typeof(Loose<>)", []int{0}},
		{"Dropped", "Plain<T>", "typeof(Plain<>)", []int{0}},
		{"Chosen", "Second<V>", "typeof(Second<>)", []int{1}},
		{"Erased", "Maker<T>", "typeof(Maker<>)", []int{0}},
	} {
		fn, ok := pkg.Types.Scope().Lookup(row.fn).(*types.Func)

		if !ok {
			t.Fatalf("fixture declares no func %s", row.fn)
		}

		signature := fn.Type().(*types.Signature)
		target := identityRecordFixtureTarget(t, pkg.TypesInfo, fn)

		got, positions, _, _ := genericInterfaceRecordName(target, signature.Results().At(0).Type(), row.iface, nil, nil)

		if got != row.want {
			t.Errorf("genericInterfaceRecordName(%s) = %q, want %q", row.fn, got, row.want)
		}

		if !slices.Equal(positions, row.positions) {
			t.Errorf("genericInterfaceRecordName(%s) takes positions %v, want %v", row.fn, positions, row.positions)
		}
	}
}

// identityRecordFixtureTarget is the type of fn's single returned expression, the cast's source.
func identityRecordFixtureTarget(t *testing.T, info *types.Info, fn *types.Func) types.Type {
	t.Helper()

	for ident, object := range info.Defs {
		if object != fn {
			continue
		}

		for expr, tv := range info.Types {
			if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Pos() > ident.Pos() && tv.Type != nil {
				if declEnd := identityRecordFixtureNextFunc(info, ident.Pos()); declEnd == token.NoPos || unary.Pos() < declEnd {
					return tv.Type
				}
			}
		}
	}

	t.Fatalf("fixture func %s returns no address-of expression", fn.Name())
	return nil
}

// identityRecordFixtureNextFunc is the position of the first func declared after pos, or NoPos.
func identityRecordFixtureNextFunc(info *types.Info, pos token.Pos) token.Pos {
	next := token.NoPos

	for ident, object := range info.Defs {
		if _, ok := object.(*types.Func); ok && ident.Pos() > pos && (next == token.NoPos || ident.Pos() < next) {
			next = ident.Pos()
		}
	}

	return next
}
