package main

import "fmt"

type H[T comparable] struct {
	m map[struct{ K T }]struct{ V T }
	b Box[struct{ Px, Py T }]
	c []Box[struct{ Z []T }]
	d map[struct{ D int }]struct{ E T }
	e Box[struct{ F int }]
}

func (g *H[T]) put(k, v T) {
	if g.m == nil {
		g.m = map[struct{ K T }]struct{ V T }{}
	}
	g.m[struct{ K T }{k}] = struct{ V T }{v}
	g.c = append(g.c, Box[struct{ Z []T }]{struct{ Z []T }{[]T{k, v}}})
	g.b.V.Py = v
}

func use[T comparable](v T) {
	g := H[T]{m: map[struct{ K T }]struct{ V T }{{v}: {v}}}
	g.put(v, v)
	fmt.Println(g)
	b := Box[struct{ W T }]{struct{ W T }{v}}
	fmt.Println(b.V.W)
	x := map[struct{ Ka T }]struct{ Vb T }{{v}: {v}}
	fmt.Println(x)
	var y struct {
		p map[struct{ P T }]Box[struct{ Q T }]
	}
	fmt.Println(y)
}

func pair[K comparable, V any](k K, v V) map[struct{ K K }]struct{ V V } {
	return map[struct{ K K }]struct{ V V }{{k}: {v}}
}

func structs() {
	use(1)
	use("s")
	fmt.Println(pair(1, "a"))
}

func same[T comparable](v T) bool {
	m := map[struct{ Ka T }]struct{ Vb T }{}
	k := struct{ Ka T }{v}
	m[k] = struct{ Vb T }{v}
	return len(m) == 1 && m[k].Vb == v
}

func structFields() {
	fmt.Println(same("q"), same(2))
	g := H[int]{}
	g.c = nil
	g.e.V.F = 3
	fmt.Println(g)
}

type embeds[T comparable] struct {
	*Two[struct{ L T }, struct{ R T }]
	n, m map[struct{ L T }]struct{ R T }
	_    map[struct{ P T }]struct{ Q T }
	Box[struct{ W T }]
}

func (e *embeds[T]) set(k, v T) {
	e.n = map[struct{ L T }]struct{ R T }{{k}: {v}}
	e.m = e.n
	e.Two = &Two[struct{ L T }, struct{ R T }]{struct{ L T }{k}, struct{ R T }{v}}
	e.Box.V.W = v
}

func embedded() {
	var e embeds[string]
	e.set("a", "b")
	fmt.Println(e.n, e.m, *e.Two, e.Box)
}
