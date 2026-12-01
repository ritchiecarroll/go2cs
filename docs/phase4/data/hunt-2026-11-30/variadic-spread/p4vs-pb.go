package main

import "fmt"

var kept []int

func keep(xs ...int)  { kept = xs }
func write(xs ...int) { xs[0] = 400 }

// capacity seen by a callee that only reads
func capOf(xs ...int) int      { return cap(xs) }
func room(xs ...int) int       { return cap(xs) - len(xs) }
func extend(xs ...int) int     { ys := xs[:cap(xs)]; return len(ys) }
func extendRead(xs ...int) int { return xs[:3][2] }
func extendWrite(xs ...int)    { xs[:3][2] = 77 }
func appendLocal(xs ...int) int {
	ys := append(xs, 9)
	return len(ys)
}
func appendDiscard(xs ...int) { _ = append(xs, 8) }
func full(xs ...int) int      { return len(xs[0:1:2]) + cap(xs[0:1:2]) }
func sub(xs ...int) int       { return cap(xs[1:]) }

type IS []int

func (s IS) all(xs ...int) { copy(s, xs) }

type H struct {
	f  func(...int)
	xs []int
}

func (h *H) pw(xs ...int) { xs[0] = 1; h.xs = xs }

type E struct{ H }

func apply(f func(...int), s []int) { f(s...) }
func rec(n int, xs ...int) {
	if n > 0 {
		xs[n-1] = n * 10
		rec(n-1, xs...)
	}
}
func mk() []int { return kept }

func gen[S ~[]E, E any](v E, s S) { gw(v, s...) }
func gw[E any](v E, xs ...E)      { xs[0] = v }

type G[T any] struct{ last []T }

func (g *G[T]) put(xs ...T) { g.last = xs }

func anyw(xs ...any)         { xs[0] = "w" }
func strw(xs ...string)      { xs[1] = "w" }
func structw(xs ...H)        { xs[0].xs = []int{5} }
func twice(a int, xs ...int) { xs[0] += a }

func main() {
	s := make([]int, 2, 7)
	fmt.Println("cap", capOf(s...), capOf(s[:1:4]...), capOf(1, 2, 3), capOf())
	fmt.Println("room", room(s...), "extend", extend(s...))
	s[:3][2] = 6
	fmt.Println("extend read", extendRead(s...))
	extendWrite(s...)
	fmt.Println("extend write", s[:3])
	fmt.Println("append local", appendLocal(s...), s[:3])
	appendDiscard(s...)
	fmt.Println("append discard", s[:3])
	fmt.Println("full", full(s...), "sub", sub(s...))

	// call sites
	s = []int{1, 2, 3}
	func() {
		defer keep(s...)
	}()
	kept[0] = 10
	fmt.Println("defer keep", s)
	s = []int{1, 2, 3}
	done := make(chan bool)
	go func() { write(s...); done <- true }()
	<-done
	fmt.Println("go literal", s)
	is := IS{1, 2, 3}
	keep(is...)
	kept[0] = 11
	fmt.Println("named slice", is)
	write(is...)
	fmt.Println("named slice write", is)
	h := &H{f: write, xs: []int{1, 2, 3}}
	h.f(h.xs...)
	fmt.Println("field func, field slice", h.xs)
	m := map[string][]int{"k": {1, 2, 3}}
	keep(m["k"]...)
	kept[0] = 12
	fmt.Println("map element", m["k"])
	p := &[]int{1, 2, 3}
	keep((*p)...)
	kept[0] = 13
	fmt.Println("deref", *p)
	keep(mk()...)
	kept[1] = 14
	fmt.Println("call result", *p)
	s = []int{1, 2, 3}
	apply(write, s)
	fmt.Println("passed func", s)
	apply(keep, s)
	kept[1] = 15
	fmt.Println("passed keep", s)
	s = []int{1, 2, 3}
	rec(3, s...)
	fmt.Println("recursion", s)
	s = []int{1, 2, 3}
	gen(16, s)
	fmt.Println("type-param slice", s)
	g := &G[int]{}
	g.put(s...)
	g.last[1] = 17
	fmt.Println("generic type method", s)
	var e E
	s = []int{1, 2, 3}
	e.pw(s...)
	e.xs[1] = 18
	fmt.Println("promoted pointer method", s)
	s = []int{1, 2, 3}
	(*H).pw(&e.H, s...)
	e.xs[2] = 19
	fmt.Println("method expression", s)
	func(xs ...int) { xs[0] = 20; kept = xs }(s...)
	kept[1] = 21
	fmt.Println("literal", s)
	as := []any{1, 2}
	anyw(as...)
	fmt.Println("any", as)
	ss := []string{"a", "b"}
	strw(ss...)
	fmt.Println("string", ss)
	hs := []H{{}, {}}
	structw(hs...)
	fmt.Println("struct", hs[0].xs)
	s = []int{1, 2, 3}
	twice(s[0], s...)
	fmt.Println("fixed then spread", s)
	IS(s).all(4, 5)
	fmt.Println("receiver copy", s)
	var ns []int
	keep(ns...)
	fmt.Println("nil kept", kept == nil)
	keep(s[:0]...)
	fmt.Println("empty kept", kept == nil, cap(kept))
	keep()
	fmt.Println("none kept", kept == nil)
}
