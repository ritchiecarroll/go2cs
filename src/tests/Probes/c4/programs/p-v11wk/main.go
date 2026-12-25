package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base[T any] struct{ inner; t T }
type G[T any] base[T]
type GI base[int]

type T struct{ v int }

var kept *T

func (p *T) Set(v int)  { p.v = v }
func (p *T) Keep(v int) { kept = p; p.v = v }
func (p *T) M()         { f := p.Set; f(3); p.Keep(p.v + 1); g := func(v int) { (*p).Set(v) }; g(p.v * 2); (*p).Set(p.v + 1) }

func main() {
	var g G[int]
	g.Set(1)
	f := g.inner.Set
	f(3)
	h := func(v int) { g.Set(g.v + v) }
	h(4)
	var gi GI
	k := gi.Set
	k(5)
	fmt.Println(g.v, gi.v)
	var t T
	t.M()
	q := &t
	s := (*q).Set
	s(q.v + 1)
	(*q).Keep(q.v + 1)
	fmt.Println(t.v, kept == &t)
}
