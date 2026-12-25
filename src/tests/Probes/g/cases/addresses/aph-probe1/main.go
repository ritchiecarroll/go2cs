package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Inner struct{ f S }
type E struct{ e Inner }
type Outer struct{ *E }

type Deep struct{ Outer }

func main() {
	r := Outer{&E{e: Inner{f: S{n: 1}}}}
	p := &r.e
	p.f.n += 5
	r.e.f.Inc()
	q := &r.E.e.f
	q.n += 1
	d := Deep{Outer{&E{}}}
	t := &d.e.f
	t.n = 9
	fmt.Println(r.e.f.n, d.e.f.n)
}
