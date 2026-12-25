package main

import "fmt"

type S struct{ n, k int }

func (s *S) Inc() { s.n++ }

type F struct{ f S }
type E struct{ e F }
type T struct{ *E }
type M map[int]*T

func main() {
	r := M{0: &T{&E{e: F{f: S{n: 1}}}}}
	r[0].e.f.Inc()
	p := &r[0].e.f
	p.n += 5
	fmt.Println(r[0].e.f.n)
	g(r)
}

func g(r M) {
	pe := &r[0].e
	pe.f.n += 100
	pt := r[0]
	pe2 := &pt.e
	pe2.f.n += 1000
	fmt.Println(r[0].e.f.n)
}
