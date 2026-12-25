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

// receiver: deref forms, then their plain controls
func (r *St) rStar()        { p := &(*r).c; p.Inc() }
func (r *St) rStarParen()   { p := &(*(r)).c; p.Inc() }
func (r *St) rStarNested()  { p := &(*r).in.x; p.Inc() }
func (r *St) rStarElem()    { p := &(*r).a[1]; p.Inc() }
func (r *St) rStarElemFld() { p := &(*r).a[1].n; *p += 10 }
func (r *St) rPlainNested() { p := &r.in.x; p.Inc() }
func (r *St) rPlainElemFld() { p := &r.a[1].n; *p += 10 }

// parameter
func qStar(q *St)        { p := &(*q).c; p.Inc() }
func qStarParen(q *St)   { p := &(*(q)).c; p.Inc() }
func qStarNested(q *St)  { p := &(*q).in.x; p.Inc() }
func qStarElem(q *St)    { p := &(*q).a[0]; p.Inc() }
func qStarElemFld(q *St) { p := &(*q).a[0].n; *p += 100 }
func qPlainNested(q *St) { p := &q.in.x; p.Inc() }
func qPlainElem(q *St)   { p := &q.a[0]; p.Inc() }

func main() {
	s := &St{}
	s.rStar()
	s.rStarParen()
	s.rStarNested()
	s.rStarElem()
	s.rStarElemFld()
	s.rPlainNested()
	s.rPlainElemFld()
	fmt.Println("recv", s.c.n, s.in.x.n, s.a[1].n)
	t := &St{}
	qStar(t)
	qStarParen(t)
	qStarNested(t)
	qStarElem(t)
	qStarElemFld(t)
	qPlainNested(t)
	qPlainElem(t)
	fmt.Println("param", t.c.n, t.in.x.n, t.a[0].n)
	l := &St{}
	lp := &(*l).in.x
	lp.Inc()
	le := &(*l).a[1]
	le.Inc()
	fmt.Println("local", l.in.x.n, l.a[1].n)
}
