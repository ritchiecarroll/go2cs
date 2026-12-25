package main

import "fmt"

type Plain[T any, P *T] struct{ t T }

func (b *Plain[T, P]) ptr() P { return P(&b.t) }

type Box[T any, P interface {
	*T
	comparable
}] struct{ t T }

func (b *Box[T, P]) ptr() P { return P(&b.t) }

type Pair[T any, P interface {
	*T
	any
}] struct{ a, b P }

func (p Pair[T, P]) same() bool { return p.a == p.b }
func (p Pair[T, P]) first() T   { return *p.a }

func main() {
	pl := &Plain[int, *int]{}
	*pl.ptr() = 4
	b := &Box[int, *int]{}
	*b.ptr() = 5
	fmt.Println(pl.t, b.t)
	x, y := "x", "y"
	fmt.Println(Pair[string, *string]{&x, &x}.same(), Pair[string, *string]{&x, &y}.same(), Pair[string, *string]{&y, &x}.first())
}
