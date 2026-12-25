package main

import (
	"fmt"

	"P3WD/base"
	"P3WD/low"
)

type param struct {
	s string
	n int
}

func (p *param) Build(s string) error { p.s, p.n = s, p.n+1; return nil }

func (p *param) Name() string { return fmt.Sprint(p.s, p.n) }

func erased[T low.Buildable[N], N any](v *N) (T, bool) { var t T = v; return t, t == nil }

func fresh[T low.Buildable[N], N any]() T { return new(N) }

func store[T low.Buildable[N], N any](xs []T, i int, v T) []T {
	xs = xs[:cap(xs)]
	xs[i] = v
	return xs[:i+1]
}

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
	n   int
}

func NewHolder[T low.Buildable[N], N any]() *Holder[T, N] { return &Holder[T, N]{all: make([]T, 2)} }

func (h *Holder[T, N]) Put(v T) {
	h.v = v
	h.all[h.n] = v
	h.n++
}

func (h *Holder[T, N]) Get() T { return h.v }

func (h Holder[T, N]) Len() int { return h.n }

func extract[T low.Buildable[N], N any](label string) (T, error) {
	var n T = new(N)
	err := n.Build(label)
	return n, err
}

func named[T low.Buildable[N], N any](vs ...T) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Name())
	}
	return out
}

func methodValue[T low.Buildable[N], N any](v T) func() string { return v.Name }

func deferred[T low.Buildable[N], N any](v T) (err error) {
	defer func() { err = v.Build("deferred") }()
	defer v.Build("first")
	return nil
}

func inGo[T low.Buildable[N], N any](v T) string {
	done := make(chan string)
	go func() { done <- v.Name() }()
	return <-done
}

func outer[T low.Buildable[N], N any](label string) string {
	v, _ := extract[T](label)
	r, _ := low.Extract[T](label + "2")
	return v.Name() + " " + r.Value.Name()
}

func viaNamed[T low.Buildable[N], N any](v T) string {
	var i low.Named = v
	return i.Name()
}

func (h *Holder[T, N]) BuildAll(s string) error {
	for _, v := range h.all[:h.n] {
		if err := v.Build(s); err != nil {
			return err
		}
	}
	return nil
}

func (h Holder[T, N]) Names() []string { return named(h.all[:h.n]...) }

type Pair[T low.Buildable[N], N any, U low.Buildable[M], M any] struct {
	t T
	u U
}

func (p Pair[T, N, U, M]) Names() string { return p.t.Name() + "+" + p.u.Name() }

func main() {
	v := &param{s: "same"}
	w, isNil := erased[*param](v)
	w.s = "changed"
	z, zNil := erased[*base.Proxy](nil)
	fmt.Println(1, v.s, isNil, z == nil, zNil)

	f := fresh[*param]()
	f.s = "fresh"
	g := fresh[*base.Proxy]()
	fmt.Println(2, f.Name(), g.Name() == "", fmt.Sprintf("%T %T", f, g))

	xs := store(store(make([]*param, 2), 0, v), 1, f)
	fmt.Println(3, len(xs), xs[0] == v, xs[1].s)

	a := asAny(v)
	b := asAny[*base.Proxy](nil)
	fmt.Println(4, a.(low.Named).Name(), a == any(v), b == nil, b.(low.Named).Name(), fmt.Sprintf("%T", b))

	fmt.Println(5, same(v, v), same(v, f), same[*base.Proxy](nil, nil))

	d := deref(v)
	d.s = "copy"
	set(f, param{s: "set", n: 9})
	fmt.Println(6, d.s, v.s, f.Name())

	fmt.Println(7, keyed(v, f, v), keyed[*param]())

	h, hNil := handOn[*param](v)
	k, kSame := kept(v)
	fmt.Println(8, h == v, hNil, k, kSame)

	ho := NewHolder[*param]()
	ho.Put(v)
	ho.Put(f)
	hp := NewHolder[*base.Proxy]()
	hp.Put(&base.Proxy{S: "held"})
	fmt.Println(9, ho.Get().Name(), ho.Len(), hp.Get().S, hp.Len())

	e, _ := erased[*param](v)
	fmt.Println(10, e == v)

	x, err := extract[*param]("x")
	y, yerr := extract[*base.Proxy]("")
	fmt.Println(11, x.Name(), err, y.Name() == "", yerr)
	fmt.Println(12, named(v, f), named[*base.Proxy](nil, &base.Proxy{S: "p"}), methodValue(v)())
	fmt.Println(13, deferred(x), x.Name(), inGo(x), outer[*param]("o"), outer[*base.Proxy]("q"), viaNamed(x))
	fmt.Println(14, ho.BuildAll("all"), ho.Names(), hp.BuildAll(""), hp.Names())
	pr := Pair[*param, param, *base.Proxy, base.Proxy]{t: x, u: &base.Proxy{S: "u"}}
	fmt.Println(15, pr.Names())
	q, qerr := extract[*base.Proxy]("func")
	fmt.Println(16, q.S, qerr)
}
