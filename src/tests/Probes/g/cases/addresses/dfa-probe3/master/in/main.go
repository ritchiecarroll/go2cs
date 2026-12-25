package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct {
	c  C
	in In
}

type PS *St

func namedPlain(q PS)    { p := &q.in.x; p.Inc() }
func namedOne(q PS)      { p := &q.c; p.Inc() }
func namedStarOne(q PS)  { p := &(*q).c; p.Inc() }

func main() {
	a, b, c := &St{}, &St{}, &St{}
	namedPlain(a)
	namedOne(b)
	namedStarOne(c)
	fmt.Println(a.in.x.n, b.c.n, c.c.n)
}
