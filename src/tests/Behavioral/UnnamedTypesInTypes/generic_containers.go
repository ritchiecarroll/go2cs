package main

import "fmt"

type G[T any] map[string]struct{ V T }

type GS[T any] []map[string]struct{ V T }

type GL[T any] []struct{ V T }

type GA[T any] [2]struct{ W T }

type GP[T any] map[string]*struct{ V T }

type GC[T any] chan struct{ V T }

type GK[K comparable, V any] map[struct{ K K }]struct{ V V }

type GB[T any] map[string]Box[struct{ N T }]

func (g G[T]) add(k string, v T) { g[k] = struct{ V T }{v} }

func (g GK[A, B]) add(k A, v B) { g[struct{ K A }{k}] = struct{ V B }{v} }

func fill[T any](v T) {
	g := G[T]{"a": {V: v}}
	g.add("b", v)
	x := g["b"]
	fmt.Println(len(g), x.V, g)
	fmt.Println(GS[T]{{"q": {v}}}, GL[T]{{v}, {V: v}})
	var a GA[T]
	a[1].W = v
	fmt.Println(a)
	p := GP[T]{"p": {v}}
	p["p"].V = v
	fmt.Println(p["p"].V)
	c := make(GC[T], 1)
	c <- struct{ V T }{v}
	fmt.Println(<-c)
	b := GB[T]{"b": {struct{ N T }{v}}}
	fmt.Println(b)
}

func containers() {
	fill(1)
	fill("s")
	g := G[int]{"a": {V: 7}}
	fmt.Println(g["a"].V)
	k := GK[string, int]{{"k"}: {5}}
	k.add("l", 6)
	for a, b := range k {
		if a.K == "l" {
			fmt.Println(a, b, b.V)
		}
	}
}

func locals[T any](v T) {
	type A [2]struct{ V T }
	var a A
	a[0].V = v
	type S []struct{ V T }
	s := S{{v}}
	s = append(s, struct{ V T }{v})
	type M map[string][]struct{ V T }
	m := M{"a": {{v}}}
	type C chan struct{ V T }
	c := make(C, 1)
	c <- struct{ V T }{v}
	type F func(struct{ V T }) struct{ R T }
	f := F(func(x struct{ V T }) struct{ R T } { return struct{ R T }{x.V} })
	fmt.Println(a, s, m, <-c, f(struct{ V T }{v}))
}

func localTypes() { locals(3); locals("l") }
