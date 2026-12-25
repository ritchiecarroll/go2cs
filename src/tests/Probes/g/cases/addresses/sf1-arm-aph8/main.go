// SHOULD-FIX 1 probe: the address of a field (and of an element of an array field) on a dereferenced pointer
// receiver, parameter and local, with and without parentheses around the pointer.
package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type St struct {
	c C
	a [2]C
}

func (r *St) bare()   { p := &(*r).c; p.Inc() }
func (r *St) paren()  { p := &(*(r)).c; p.Inc() }
func (r *St) plain()  { p := &r.c; p.Inc() }
func (r *St) elem()   { p := &(*(r)).a[1]; p.Inc() }
func (r *St) elemB()  { p := &(*r).a[1]; p.Inc() }
func param(q *St)     { p := &(*(q)).c; p.Inc(); e := &(*(q)).a[0]; e.Inc() }
func local(s St) St   { q := &s; p := &(*(q)).c; p.Inc(); return s }
func (r *St) direct() { (*(r)).c.Inc(); (*(r)).a[0].Inc() }

func main() {
	s := &St{}
	s.bare()
	s.paren()
	s.plain()
	fmt.Println("recv field", s.c.n)
	s.elem()
	s.elemB()
	fmt.Println("recv elem", s.a[1].n)
	param(s)
	fmt.Println("param", s.c.n, s.a[0].n)
	fmt.Println("local", local(St{}).c.n)
	s.direct()
	fmt.Println("direct", s.c.n, s.a[0].n)
}
