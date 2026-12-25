package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct {
	c  C
	a  [2]C
	in In
}

func (r *St) plain()      { p := &r.c; p.Inc() }
func (r *St) star()       { p := &(*r).c; p.Inc() }
func (r *St) starParen()  { p := &(*(r)).c; p.Inc() }
func (r *St) starElem()   { p := &(*r).a[1]; p.Inc() }
func (r *St) starNested() { p := &(*r).in.x; p.Inc() }
func (r *St) plainElem()  { p := &r.a[1]; p.Inc() }

func param(q *St)      { p := &(*q).c; p.Inc() }
func paramParen(q *St) { p := &(*(q)).c; p.Inc() }
func paramPlain(q *St) { p := &q.c; p.Inc() }
func paramElem(q *St)  { p := &(*q).a[0]; p.Inc() }

func ptrptr(pp **St) { p := &(*pp).c; p.Inc() }

func main() {
	s := &St{}
	s.plain()
	s.star()
	s.starParen()
	s.starElem()
	s.starNested()
	s.plainElem()
	param(s)
	paramParen(s)
	paramPlain(s)
	paramElem(s)
	ptrptr(&s)
	l := &St{}
	lp := &(*l).c
	lp.Inc()
	fmt.Println(s.c.n, s.a[0].n, s.a[1].n, s.in.x.n, l.c.n)
}
