package main

import (
	"fmt"

	"go2cs/probe/lib"
)

type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[A, B]) Key() A   { return p.K }
func (p *Pair[A, B]) Set(k A) { p.K = k }

type Outer struct {
	Pair[string, int]
	n int
}

type Opt[T any] struct{ v T }

func (o Opt[T]) T() T { return o.v }

func mk[K comparable, V any](k K, v V) any {
	s := struct {
		K K
		V V
	}{k, v}
	return s
}

func main() {
	p := Pair[string, int]{K: "a", V: 1}
	p.Set("b")
	o := Outer{Pair: Pair[string, int]{K: "x", V: 2}, n: 1}
	o.K = "y"
	q := lib.Pair[string, int]{K: "l", V: 3}
	q.V++
	pp := &q
	fmt.Println(p.K, p.V, p.Key(), o.K, o.V, o.Pair.K, q.K, q.V, pp.K, q.Key())
	fmt.Println(Opt[int]{3}.T(), mk("k", 1))
	type L[K any] struct{ K K }
	l := L[int]{K: 4}
	fmt.Println(l.K)
	f := func(x Pair[int, int]) int { return x.K + x.V }
	fmt.Println(f(Pair[int, int]{1, 2}))
	fmt.Printf("%+v %v\n", p, o)
}
