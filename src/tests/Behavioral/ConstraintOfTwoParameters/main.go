// ConstraintOfTwoParameters constrains a type parameter by a generic interface that takes it beside another one,
// [T Pairing[T, K], K any], and instantiates it with a pointer and with a value.
package main

import (
	"fmt"

	"ConstraintOfTwoParameters/lib"
)

type Pairing[T, K any] interface {
	With(K) T
	Get() K
}

// Chained constrains its own first parameter.
type Chained[T Chained[T, K], K any] interface {
	With(K) T
	Get() K
}

type P struct{ s string }

func (p *P) With(s string) *P { return &P{p.s + s} }
func (p *P) Get() string      { return p.s }

type V struct{ n int }

func (v V) With(n int) V { return V{v.n + n} }
func (v V) Get() int     { return v.n }

func twice[T Pairing[T, K], K any](x T, k K) T { return x.With(k).With(k) }

func chain[K any, T Chained[T, K]](x T, ks ...K) T {
	for _, k := range ks {
		x = x.With(k)
	}
	return x
}

type cell[T Pairing[T, K], K any] struct {
	v    T
	past []T
}

func (c *cell[T, K]) add(k K) T {
	c.past = append(c.past, c.v)
	c.v = c.v.With(k)
	return c.v
}

func main() {
	fmt.Println(twice(&P{"z"}, "y").s, twice(V{1}, 2).n)
	fmt.Println(chain(&P{"a"}, "b", "c").s, chain(V{1}, 2, 3))

	start := &P{"q"}
	c := cell[*P, string]{v: start}
	last := c.add("r")
	fmt.Println(last == c.v, c.past[0] == start, c.add("s").Get(), len(c.past))

	var p Pairing[*P, string] = start
	fmt.Println(p.Get(), p.With("b").Get(), p.With("c").s)
	var w Chained[*P, string] = start
	fmt.Println(w.Get(), w.With("b").Get(), w.With("c").s, w == Chained[*P, string](start))
	var v Chained[V, int] = V{4}
	fmt.Println(v.With(3).Get())
	var a any = start
	_, ok := a.(Chained[*P, string])
	_, no := a.(Chained[V, int])
	fmt.Println(ok, no)

	var log lib.Log[*P, string]
	x := log.Add(start, "x")
	fmt.Println(x == log.Last, log.Seen["qx"] == x, lib.Twice(x, "!").s, lib.Twice(V{5}, 1).n)
	var l lib.Pairing[*P, string] = x
	fmt.Println(l.With("?").s)
	fmt.Printf("%T %T\n", c, log)
}
