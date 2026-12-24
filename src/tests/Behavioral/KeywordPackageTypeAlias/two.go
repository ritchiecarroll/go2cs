package main

import "KeywordPackageTypeAlias/in"

type hold struct {
	any in.Any
	f   in.Fn
	m   in.M
	k   in.Kind
	e   in.Err
	i   in.I
}

func mk() (h hold, k in.Kind) {
	h = hold{any: in.Lo, f: func(i int) int { return i * 2 }, m: in.M{"a": in.A{X: 5}}, k: in.Lo, e: &in.E{N: 1}, i: in.E{}}
	_, ok := h.any.(in.Kind)
	if ok {
		k = in.Kind(h.f(3))
	}
	return
}

func gen[T any](v T) []T { return []T{v} }

func use(ch chan in.A, p *in.B, fn func(in.A) in.I) (in.I, int) {
	return fn(<-ch), p.Y + len(gen[in.A](in.A{})) + len(gen(in.B{}))
}
