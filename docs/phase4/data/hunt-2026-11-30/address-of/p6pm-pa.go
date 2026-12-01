package main

import (
	"fmt"
	"strings"
)

type C struct{ n int }

func (c *C) Inc()     { c.n++ }
func (c C) Get() int  { return c.n }
func (c *C) Self() *C { return c }

type H struct {
	c   C
	p   *C
	arr [2]C
	m   map[string]int
}

type G[T any] struct{ v T }

func (g *G[T]) Set(v T) { g.v = v }
func (g G[T]) Val() T   { return g.v }

type Arr [3]int

func (a *Arr) Put(i, v int) { a[i] = v }

// a by-reference receiver with parentheses at each hop
func (h *H) all() int {
	(h).c.Inc()
	((h).c).Inc()
	(h.c).Inc()
	(h).p.Inc()
	((h).arr)[1].Inc()
	(h.arr[0]).Inc()
	(h).m["k"]++
	((h).m)["k"] += 2
	return (h).c.n + (h.p).n + (h).arr[1].n + (h.arr)[0].n + (h.m)["k"]
}

func (h H) byValue() int {
	(h).c.Inc()
	(h.arr)[1].Inc()
	return (h).c.n + (h).arr[1].n
}

func local() string {
	var c C
	(c).Inc()
	p := &c
	(p).Inc()
	((p).Self()).Inc()
	h := H{p: &C{}, m: map[string]int{}}
	(h).c.Inc()
	(h.p).Inc()
	(h).arr[1].Inc()
	f := (c).Get
	g := (p).Inc
	g()
	e := (*C).Inc
	e(&c)
	t := (C).Get
	var a Arr
	(a).Put(0, 1)
	(a)[1] = 2
	pa := &a
	(pa).Put(2, 3)
	(pa)[1]++
	s := []C{{1}, {2}}
	(s)[0].Inc()
	(s[1]).Inc()
	x, y := 0, 0
	(s)[0].n, (h).c.n = (s)[1].n, (s)[0].n
	x, y = (s)[0].n, (h.c).n
	gi := G[int]{}
	(gi).Set(4)
	pg := &gi
	(pg).Set((gi).Val() + 1)
	mv := (G[int]).Val
	return fmt.Sprint(c.n, f(), t(c), h.c.n, h.p.n, h.arr[1].n, a, s, x, y, gi.v, mv(gi), (strings.Repeat)("a", 2))
}

func closures() string {
	c := C{}
	h := &H{p: &C{}, m: map[string]int{}}
	f := func() { (c).Inc(); (h).c.Inc(); (h.p).Inc() }
	f()
	defer func() { fmt.Println("deferred", (c).n) }()
	defer (h).p.Inc()
	defer (c).Inc()
	done := make(chan bool)
	go func() { (h).arr[0].Inc(); done <- true }()
	<-done
	q := &(c).n
	*q += 10
	r := &((h).arr)[1]
	r.Inc()
	return fmt.Sprint(c.n, h.c.n, h.p.n, h.arr[0].n, h.arr[1].n)
}

func shadow() int {
	c := C{1}
	{
		c := C{5}
		(c).Inc()
		if (c).n > 5 {
			return (c).n + c.Get()
		}
	}
	return (c).n
}

func main() {
	h := &H{p: &C{}, m: map[string]int{}}
	fmt.Println(h.all(), h.c.n, h.byValue(), h.c.n)
	fmt.Println(local())
	fmt.Println(closures())
	fmt.Println(shadow())
}
