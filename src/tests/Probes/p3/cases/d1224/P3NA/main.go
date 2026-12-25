package main

import (
	"fmt"

	"P3NA/lib"
)

type Counter func() int

func (c Counter) Or(n int) int {
	if c == nil {
		return n
	}
	return c()
}

func (c Counter) Sum(ns ...int) (int, bool) {
	t := 0
	for _, n := range ns {
		t += n
	}
	if c == nil {
		return t, false
	}
	return t + c(), true
}

type Named Counter

func (c Named) Or(n int) int {
	if c == nil {
		return -n
	}
	return c()
}

type G[T any] func(T) T

func (g G[T]) Apply(x T) T {
	if g == nil {
		return x
	}
	return g(x)
}

type Alias = Counter

type Holder struct {
	C  Counter
	Cs [2]Counter
}

type Outer struct{ Counter }

type S struct{ v int }

func (s S) Get(n int) int { return s.v + n }

func p(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func try(n int, f func()) {
	defer func() { p(n, "recovered:", recover()) }()
	f()
}

func main() {
	var none Counter
	seven := Counter(func() int { return 7 })
	or := (*Counter).Or
	p(1, or(&none, 1), or(&seven, 1), (*Counter).Or(new(Counter), 2))
	sum := (*Counter).Sum
	a, b := sum(&none, 1, 2, 3)
	c, d := sum(&seven, 1, 2, 3)
	p(2, a, b, c, d)
	p(3, (*Named).Or(new(Named), 4), (*Alias).Or(&none, 5))
	apply := (*G[int]).Apply
	var gn G[int]
	gd := G[int](func(x int) int { return x * 2 })
	p(4, apply(&gn, 6), apply(&gd, 6), (*G[string]).Apply(new(G[string]), "s"))
	h := &Holder{}
	p(5, or(&h.C, 8), or(&h.Cs[1], 9))
	h.C = seven
	h.Cs[1] = seven
	p(6, or(&h.C, 8), or(&h.Cs[1], 9))
	cs := make([]Counter, 2)
	cs[1] = seven
	p(7, or(&cs[0], 10), or(&cs[1], 10))
	serve := (*lib.Handler).Serve
	var hn lib.Handler
	hd := lib.Handler(func(s string) string { return "did:" + s })
	p(8, serve(&hn, "a"), serve(&hd, "b"), (*lib.Handler).IsNil(&hn), (*lib.Handler).IsNil(&hd))
	o := &Outer{}
	p(9, (*Outer).Or(o, 11))
	o.Counter = seven
	p(10, (*Outer).Or(o, 11), Outer.Or(*o, 12))
	get := (*S).Get
	p(11, get(&S{3}, 4))
	try(12, func() { or(nil, 1) })
	try(13, func() { get(nil, 1) })
	try(14, func() { serve(nil, "x") })
	try(15, func() { apply(nil, 1) })
	pp := &none
	ppp := &pp
	p(16, or(*ppp, 13))
	m := map[string]func(*Counter, int) int{"or": (*Counter).Or}
	p(17, m["or"](&none, 14))
	func() {
		defer func() { p(18, "deferred") }()
		defer (*Counter).Or(&none, 15)
	}()
	var iface interface{ Or(int) int } = &none
	p(19, iface.Or(16))
	p(20, none.Or(17), (&none).Or(18), Counter.Or(nil, 19), Counter(nil).Or(20))
}
