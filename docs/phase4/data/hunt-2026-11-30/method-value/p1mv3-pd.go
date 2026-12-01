package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func set(p *C, v int) int { p.n = v; return v }

func main() {
	var d C
	fn, p := d.Get, &d
	p.n = 5
	fmt.Println("addr", fn(), d.n)
	var e C
	fn2, a2 := e.Get, set(&e, 7)
	fmt.Println("arg addr", fn2(), a2, e.n)
	var g C
	var fn3 func() int
	fn3, g.n = g.Get, 9
	fmt.Println("field store", fn3(), g.n)
	var h C
	fn4, cp := h.Get, h
	h.Inc()
	fmt.Println("copy", fn4(), cp.n, h.n)
	var k C
	fn5, fn6 := k.Get, k.Inc
	fn6()
	fmt.Println("two values", fn5(), k.n)
}
