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

type PS *St

func param(q PS)     { p := &q.in.x; p.Inc() }
func paramDeep(q PS) { p := &q.in.x.n; *p += 10 }
func paramCall(q PS) { q.in.x.Inc() }

type Holder struct{ ps PS }

func field(h Holder) { p := &h.ps.in.x; p.Inc() }

func main() {
	a := &St{}
	param(a)
	paramDeep(a)
	paramCall(a)
	var l PS = &St{}
	lp := &l.in.x
	lp.Inc()
	h := Holder{ps: &St{}}
	field(h)
	fmt.Println(a.in.x.n, l.in.x.n, h.ps.in.x.n)
}
