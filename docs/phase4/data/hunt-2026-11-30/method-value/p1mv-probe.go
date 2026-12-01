package main

import "fmt"

type N int

func (n N) Get() int { return int(n) }

type C struct{ n int }

func (c C) Get() int      { return c.n }
func (c *C) PGet() int    { return c.n }
func (c C) Add(d int) int { return c.n + d }

type W struct{ *C }
type V struct{ C }

type I interface{ Get() int }

type SI struct{ I }

type H struct{ f func() int }

var gs = []C{{1}, {2}}
var g = C{3}
var pf = gs[0].Get
var pg = g.Get
var pw = (&W{&C{4}}).Get

var calls int

func mk() C { calls++; return C{calls} }

func twice(f func() int) int { return f() + f() }

func ret(c C) func() int { return c.Get }

func retp(p *C) func() int { return p.Get }

func main() {
	n := N(1)
	f := n.Get
	n = 2
	var f2 func() int
	f2 = n.Get
	n = 3
	fmt.Println(f(), f2())

	w := W{&C{1}}
	fw := w.Get
	w.n = 9
	pv := &V{C{1}}
	fv := pv.Get
	pv.n = 9
	fmt.Println(fw(), fv())

	fmt.Println(twice(mk().Get), calls)

	s := []C{{7}}
	fs := s[0].Get
	s[0].n = 9
	m := map[string]C{"k": {7}}
	fm := m["k"].Get
	m["k"] = C{9}
	fmt.Println(fs(), fm())

	gs[0].n = 8
	g.n = 8
	fmt.Println(pf(), pg(), pw())

	c := C{1}
	pc := &c
	fp := pc.Get
	fpp := pc.PGet
	fa := c.PGet
	fd := (*pc).Get
	fadd := c.Add
	c.n = 5
	fmt.Println(fp(), fpp(), fa(), fd(), fadd(1))

	var i I = C{1}
	fi := i.Get
	i = C{2}
	fmt.Println(fi())

	si := SI{C{1}}
	fsi := si.Get
	si.I = C{2}
	psi := &SI{C{1}}
	fpsi := psi.Get
	psi.I = C{2}
	fmt.Println(fsi(), fpsi())

	w2 := W{&C{1}}
	fw2 := w2.PGet
	w2.C = &C{5}
	v2 := V{C{1}}
	fv2 := v2.PGet
	v2.C.n = 9
	fv3 := v2.Get
	v2 = V{C{7}}
	fmt.Println(fw2(), fv2(), fv3())

	h := H{f: c.Get}
	lst := []func() int{c.Get, pc.Get}
	r := ret(c)
	rp := retp(pc)
	c.n = 6
	fmt.Println(h.f(), lst[0](), lst[1](), r(), rp())

	var fns []func() int
	xs := []C{{1}, {2}}
	for k := range xs {
		fns = append(fns, xs[k].Get)
		xs[k].n += 10
	}
	for _, x := range xs {
		fns = append(fns, x.Get)
		x.n += 100
	}
	fmt.Println(fns[0](), fns[1](), fns[2](), fns[3]())

	func() {
		defer fmt.Println(twice(c.Get))
		defer func(q func() int) { fmt.Println(q()) }(c.Get)
		c.n = 70
	}()

	ch := make(chan func() int, 1)
	ch <- c.Get
	c.n = 71
	fmt.Println((<-ch)())

	ok := c.n > 0 && twice(c.Get) > 0
	if q := c.Get; q() > 0 {
		c.n = 72
		fmt.Println(ok, q())
	}
	switch q := c.Get; {
	case true:
		c.n = 73
		fmt.Println(q())
	}
	cl := func() func() int { q := c.Get; c.n = 74; return q }
	fmt.Println(cl()(), c.n)
}
