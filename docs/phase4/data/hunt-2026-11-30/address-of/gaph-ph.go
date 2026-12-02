package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Inner struct{ f S }
type E struct{ e Inner }
type Outer struct{ *E }

// The grid's 259th A1 cell: a parenthesized pointer receiver, then the hop.
func (r *Outer) parenRecv() {
	(r).e.f.Inc()
	p := &(r).e.f
	p.Inc()
}

type St struct{ c S }

// A field address through a parenthesized dereference of the receiver.
func (r *St) starParen() {
	p := &(*(r)).c
	p.Inc()
}

func main() {
	o := Outer{&E{}}
	o.parenRecv()
	var st St
	st.starParen()
	fmt.Println(o.e.f.n, st.c.n)
}
