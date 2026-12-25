package main

import (
	"fmt"

	"P3WE/base"
	"P3WE/low"
)

type param struct {
	s string
	n int
}

func (p *param) Build(s string) error { p.s, p.n = s, p.n+1; return nil }

func (p *param) Name() string { return fmt.Sprint(p.s, p.n) }

func erased[T low.Buildable[N], N any](v *N) (T, bool) { var t T = v; return t, t == nil }

func fresh[T low.Buildable[N], N any]() T { return new(N) }

func store[T low.Buildable[N], N any](xs []T, v T) []T { return append(xs, v) }

func asAny[T low.Buildable[N], N any](v T) any { return v }

func same[T low.Buildable[N], N any](a, b T) bool { return a == b }

func deref[T low.Buildable[N], N any](v T) N { return *v }

func set[T low.Buildable[N], N any](v T, n N) { *v = n }

func keyed[T low.Buildable[N], N any](vs ...T) int {
	m := map[T]int{}
	ch := make(chan T, len(vs))
	for _, v := range vs {
		m[v]++
		ch <- v
	}
	close(ch)
	n := 0
	for v := range ch {
		n += m[v]
	}
	return n*10 + len(m)
}

func handOn[T low.Buildable[N], N any](v *N) (T, bool) { return erased[T](v) }

func kept[T low.Buildable[N], N any](v T) (string, bool) {
	r := low.Keep(v)
	return r.Key, r.Value == v
}

type Holder[T low.Buildable[N], N any] struct {
	v   T
	all []T
}

func (h *Holder[T, N]) Put(v T) {
	h.v = v
	h.all = append(h.all, v)
}

func (h *Holder[T, N]) Get() T { return h.v }

func (h Holder[T, N]) Len() int { return len(h.all) }

func main() {
	v := &param{s: "same"}
	_ = v.Build("built")
	var n low.Named = &base.Proxy{S: "proxy"}
	fmt.Println(1, v.Name(), n.Name())
}
