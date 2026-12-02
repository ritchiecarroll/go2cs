package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Inner struct {
	f   S
	arr [2]S
	sl  []S
	ps  *S
}
type E struct {
	e  Inner
	ea [2]Inner
}
type Outer struct{ *E }
type Wrap struct {
	o  Outer
	po *Outer
}
type E2 struct{ *E }
type O2 struct{ *E2 }
type H struct {
	pa *[2]Inner
	sl []Inner
}
type GI[T any] struct{ v T }
type GE[T any] struct{ e GI[T] }
type GO[T any] struct{ *GE[T] }

func mk() Outer {
	return Outer{&E{e: Inner{sl: make([]S, 2), ps: &S{}}}}
}
func mkp() *Outer { o := mk(); return &o }

var calls int

func key() string { calls++; return "a" }
func idx() int    { calls++; return 1 }

func ptrParam(r *Outer) { p := &r.e.f; p.n += 1 }
func (r *Outer) ptrRecv() {
	p := &r.e.f
	p.n += 2
}
func (r Outer) valRecvArr() {
	p := &r.ea[1].f
	p.n += 3
}
func wrapParam(w Wrap) {
	p := &w.o.e.f
	p.n += 4
	q := &w.po.e.f
	q.n += 5
}
func sliceField(h H) {
	p := &h.sl[0].f
	p.n += 6
	q := &h.pa[1].f.n
	*q += 7
}
func gen[T any](o GO[T], v T) {
	p := &o.e.v
	*p = v
}

func main() {
	// array, slice, map-of-values and call-result roots, each crossing the embedded pointer
	arr := [2]Outer{mk(), mk()}
	p1 := &arr[1].e.f
	p1.n += 1
	arr[0].e.f.Inc()
	fmt.Println("array root", arr[0].e.f.n, arr[1].e.f.n)

	sl := []Outer{mk()}
	p2 := &sl[0].e.f
	p2.n += 2
	sl[0].e.f.Inc()
	fmt.Println("slice root", sl[0].e.f.n)

	mv := map[string]Outer{"a": mk()}
	p3 := &mv["a"].e.f
	p3.n += 3
	mv["a"].e.f.Inc()
	fmt.Println("map value root", mv["a"].e.f.n)

	o4 := mk()
	keepE := o4.E
	p4 := &Outer{keepE}.e.f
	p4.n += 4
	fmt.Println("literal root", o4.e.f.n)

	p5 := &mkp().e.f
	p5.n += 5
	fmt.Println("pointer call root", p5.n)

	// deeper leaves behind the hop
	r := mk()
	a1 := &r.e.arr[1]
	a1.n += 1
	a2 := &r.e.arr[1].n
	*a2 += 2
	a3 := &r.e.sl[0].n
	*a3 += 3
	a4 := &r.ea[1].f.n
	*a4 += 4
	a5 := &r.e.ps.n
	*a5 += 5
	a6 := &r.e.f.n
	*a6 += 6
	r.e.arr[0].Inc()
	r.ea[0].f.Inc()
	r.ea[0].arr[1].Inc()
	fmt.Println("leaves", r.e.arr[0].n, r.e.arr[1].n, r.e.sl[0].n, r.ea[0].f.n, r.ea[0].arr[1].n, r.ea[1].f.n, r.e.ps.n, r.e.f.n)

	// parentheses
	b1 := &(r.e).f
	b1.n += 10
	b2 := &(r).e.f
	b2.n += 10
	(&r.e.f).Inc()
	(r.e.f).Inc()
	fmt.Println("parens", r.e.f.n)

	// pointer parameter, pointer receiver, value receiver through an array field, a wrapper, a holder
	ptrParam(&r)
	r.ptrRecv()
	r.valRecvArr()
	w := Wrap{o: r, po: mkp()}
	wrapParam(w)
	fmt.Println("roots", r.e.f.n, r.ea[1].f.n, w.po.e.f.n)
	h := H{pa: &[2]Inner{}, sl: make([]Inner, 1)}
	sliceField(h)
	fmt.Println("holder", h.sl[0].f.n, h.pa[1].f.n)

	// two embedded pointers
	o2 := O2{&E2{&E{}}}
	c1 := &o2.e.f
	c1.n += 9
	o2.e.f.Inc()
	fmt.Println("two hops", o2.e.f.n)

	// a closure
	func() {
		c := &r.e.f
		c.n += 100
	}()
	fmt.Println("closure", r.e.f.n)

	// operands evaluated once
	ms := map[string]*Wrap{"a": {o: mk()}}
	d1 := &ms[key()].o.e.f
	d1.n += 1
	hs := []H{{sl: make([]Inner, 2)}, {sl: make([]Inner, 2)}}
	d2 := &hs[idx()].sl[idx()].f.n
	*d2 += 2
	hs[idx()].sl[idx()].f.Inc()
	fmt.Println("once", calls, ms["a"].o.e.f.n, hs[1].sl[1].f.n)

	// generic
	gs := GO[string]{&GE[string]{}}
	gen(gs, "set")
	gp := &gs.e.v
	*gp += "!"
	fmt.Println("generic", gs.e.v)

	// nested slices, a map of slices, an anonymous struct
	ss := [][]Inner{make([]Inner, 2)}
	e1 := &ss[0][1].f.n
	*e1 += 1
	msl := map[string][]Inner{"a": make([]Inner, 1)}
	e2 := &msl["a"][0].f.n
	*e2 += 2
	msl["a"][0].f.Inc()
	x := struct{ p *Inner }{&Inner{}}
	e3 := &x.p.f.n
	*e3 += 3
	x.p.f.Inc()
	fmt.Println("nested", ss[0][1].f.n, msl["a"][0].f.n, x.p.f.n)
}
