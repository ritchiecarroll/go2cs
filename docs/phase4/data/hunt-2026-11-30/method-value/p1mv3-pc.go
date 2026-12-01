package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func main() {
	var d C
	fn, a := d.Get, d.Inc()
	fmt.Println("define", fn(), a, d.n)
	var e C
	var fn2 func() int
	var a2 int
	fn2, a2 = e.Get, e.Inc()
	fmt.Println("assign", fn2(), a2, e.n)
	var g C
	a3, fn3 := g.Inc(), g.Get
	fmt.Println("call first", a3, fn3(), g.n)
	var h C
	fn4, n4 := h.Get, h.n
	h.Inc()
	fmt.Println("no call", fn4(), n4, h.n)
}
