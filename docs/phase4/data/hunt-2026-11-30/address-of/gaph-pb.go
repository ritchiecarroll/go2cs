package main

import "fmt"

type C struct{ n int }

func (c *C) Inc()    { c.n++ }
func (c C) Get() int { return c.n }

type G[T any] struct{ v T }

func (g *G[T]) Set(v T) { g.v = v }

type Arr [3]C

func (r *Arr) plain() {
	r[1].Inc()
	(r)[1].Inc()
	(*r)[1].Inc()
	(*(r))[1].Inc()
	p := &r[2]
	p.Inc()
	q := &(r)[2]
	q.Inc()
	s := &(*(r))[2]
	s.Inc()
	fmt.Println("plain", r[0].Get(), (r)[1].Get(), (*(r))[2].n, len(r), len(*(r)))
}

func (r *Arr) later() {
	defer r[0].Inc()
	defer (r)[0].Inc()
	f := r[1].Inc
	f()
	g := (r)[1].Inc
	g()
	done := make(chan bool)
	go func() { (r)[2].Inc(); done <- true }()
	<-done
	func() { r[2].Inc() }()
}

func (r *Arr) self() *Arr {
	r[1].Inc()
	(r)[1].Inc()
	(*(r))[1].Inc()
	return r
}

func (r *Arr) shadow() {
	r[0].Inc()
	{
		r := &Arr{}
		r[0].Inc()
		(r)[0].Inc()
		fmt.Println("shadow inner", r[0].n)
	}
}

func (r Arr) value() int {
	r[1].Inc()
	(r)[1].Inc()
	return r[1].n
}

type Sl []C

func (r *Sl) elems() {
	(*r)[0].Inc()
	(*(r))[0].Inc()
	p := &(*(r))[0]
	p.Inc()
}

type PA [2]*C

func (r *PA) ptrs() {
	r[0].Inc()
	(r)[1].Inc()
	(*(r))[1].n++
}

type AA [2][2]C

func (r *AA) nested() {
	r[1][0].Inc()
	(r)[1][0].Inc()
	(r)[1][1].n = 5
	p := &(r)[1][1]
	p.Inc()
}

type St struct{ a [2]C }

func (r *St) field() {
	(r).a[1].Inc()
	(*(r)).a[0].Inc()
	p := &(r).a[1]
	p.Inc()
}

type GA[T any] [2]G[T]

func (r *GA[T]) set(v T) {
	r[0].Set(v)
	(r)[1].Set(v)
}

type Wide [2]struct {
	c C
	a [2]C
}

func (r *Wide) deep() {
	r[1].c.Inc()
	(r)[1].c.Inc()
	(r)[1].a[0].Inc()
	p := &(r)[1].a[1]
	p.Inc()
	q := &(r)[0].c.n
	*q += 4
}

func main() {
	var a Arr
	a.plain()
	a.later()
	fmt.Println("later", a[0].n, a[1].n, a[2].n)
	b := a.self()
	b.shadow()
	fmt.Println("self", a[0].n, a[1].n, a.value(), a[1].n)
	s := Sl{{}, {}}
	s.elems()
	pa := PA{{}, {}}
	pa.ptrs()
	var aa AA
	aa.nested()
	var st St
	st.field()
	var ga GA[string]
	ga.set("g")
	var w Wide
	w.deep()
	fmt.Println("rest", s[0].n, pa[0].n, pa[1].n, aa[1][0].n, aa[1][1].n, st.a[0].n, st.a[1].n, ga[0].v, ga[1].v)
	fmt.Println("wide", w[0].c.n, w[1].c.n, w[1].a[0].n, w[1].a[1].n)
}
