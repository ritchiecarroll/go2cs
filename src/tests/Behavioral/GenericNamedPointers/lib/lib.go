// Package lib declares generic named pointer types that another package uses.
package lib

type Ref[T any] *T

type Num interface{ ~int | ~float64 }

type Sum[N Num] *N

type Pair[A, B any] struct {
	First  A
	Second B
}

type PairRef[A, B any] *Pair[A, B]

type Holder[T any] struct {
	Ref Ref[T]
	All []Ref[T]
}

func New[T any](v T) Ref[T] { return &v }

func Swap[A, B any](p PairRef[A, B]) PairRef[B, A] {
	return &Pair[B, A]{p.Second, p.First}
}

func Core[P ~*E, E any](p P) E { return *p }

func Store[P ~*E, E any](p P, e E) { *p = e }
