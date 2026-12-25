package main

import "fmt"

type F func(int) int

func (f *F) Set(g F) { *f = g }

func (f *F) Len() int { return 3 }

func (f F) Call(a int) int { return f(a) }

type G[E any] func(E) E

func (g *G[E]) Wrap(h func(E) E) {
	old := *g
	*g = func(e E) E { return h(old(e)) }
}

type setter interface{ Set(F) }

type S struct{ F }

func main() {
	var f F = func(a int) int { return a + 1 }
	f.Set(func(a int) int { return a * 2 })
	fmt.Println(f(4), f.Len(), f.Call(5))
	p := &f
	p.Set(func(a int) int { return a * 3 })
	fmt.Println(f(4), (*p)(5), p.Call(1))
	var s setter = &f
	s.Set(func(a int) int { return -a })
	fmt.Println(f(4))
	g := G[int](func(a int) int { return a })
	g.Wrap(func(a int) int { return a + 10 })
	g.Wrap(func(a int) int { return a * 2 })
	fmt.Println(g(1))
	x := S{f}
	x.Set(func(a int) int { return 100 })
	fmt.Println(x.Call(1), x.F(2), x.Len())
	h := f.Set
	h(func(a int) int { return 7 })
	fmt.Println(f(1))
}
