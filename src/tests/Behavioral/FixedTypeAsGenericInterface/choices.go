package main

// A generic type that implements a generic interface at several choices of its own type parameters: a couple[A, B] is a Titled[A],
// a Titled[B] and a Titled[bool], since no method of Titled mentions its parameter. One choice has the class that go2cs-gen
// writes, and the package did not build with two.

import (
	"fmt"

	"FixedTypeAsGenericInterface/lib"
)

type Titled[T any] interface{ Name() string }
type Key[K, E any] interface{ Key() K }
type Mid[X, Y any] interface{ Mid() X }

type couple[A, B any] struct{ s string }
type swap[K, E any] struct {
	k K
	e E
}
type three[A, B, C any] struct {
	a A
	b B
	c C
}

func (p *couple[A, B]) Name() string { return p.s }
func (s swap[K, E]) Key() K          { return s.k }
func (t three[A, B, C]) Mid() B      { return t.b }

func AsA[A, B any](s string) Titled[A]        { return &couple[A, B]{s} }
func AsB[A, B any](s string) Titled[B]        { return &couple[A, B]{s} }
func KE[K, E any](k K, e E) Key[K, E]         { return swap[K, E]{k, e} }
func KK[K, E any](k K, e E) Key[K, K]         { return swap[K, E]{k, e} }
func M1[A, B, C any](a A, b B, c C) Mid[B, A] { return three[A, B, C]{a, b, c} }
func M2[A, B, C any](a A, b B, c C) Mid[B, B] { return three[A, B, C]{a, b, c} }
func M3[A, B, C any](a A, b B, c C) Mid[B, C] { return three[A, B, C]{a, b, c} }
func LA[A, B any](a A, b B) Titled[A]         { return lib.Couple[A, B]{a, b} }
func LB[A, B any](a A, b B) Titled[B]         { return lib.Couple[A, B]{a, b} }
func PA[A, B any](s string) Titled[A]         { return &lib.PCouple[A, B]{s} }
func PB[A, B any](s string) Titled[B]         { return &lib.PCouple[A, B]{s} }
func same[A any](a A) (Titled[A], Key[A, A])  { return &couple[A, A]{"same"}, swap[A, A]{a, a} }

func choices() {
	a, b := AsA[int, string]("a"), AsB[int, string]("b")
	fmt.Println(a.Name(), b.Name(), KE(1, "x").Key(), KK(2, "y").Key())
	p, ok := b.(*couple[int, string])
	p.s = "changed"
	fmt.Println(ok, b.Name(), fmt.Sprintf("%T %T", a, b))
	fmt.Println(M1(1, "b", 2.5).Mid(), M2(1, "c", 2.5).Mid(), M3(1, "d", 2.5).Mid())
	fmt.Println(LA(1, "x").Name(), LB(1, "x").Name(), PA[int, bool]("pa").Name(), PB[int, bool]("pb").Name())
	n, k := same(9)
	fmt.Println(n.Name(), k.Key(), LB(1, "x") == Titled[string](lib.Couple[int, string]{1, "x"}), LA(1, 2) == LA(1, 2))
	var x Titled[int] = &couple[int, string]{"closed a"}
	var y Titled[string] = &couple[int, string]{"closed b"}
	var z Titled[bool] = &couple[int, string]{"closed c"}
	var u Titled[string] = lib.Couple[int, string]{}
	fmt.Println(x.Name(), y.Name(), z.Name(), u.Name())
}
