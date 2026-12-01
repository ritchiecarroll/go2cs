package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func keep(f func() int, b int) func() int { return f }

var pg C
var pf, pok = any(pg.Get).(func() int)
var ph C
var pk, pn = keep(ph.Get, ph.Inc()), ph.n

func main() {
	pg.Inc()
	ph.Inc()
	fmt.Println("package var comma-ok", pf(), pok, "package var pair", pk(), pn)

	var g C
	var f1, ok1 = any(g.Get).(func() int)
	g.Inc()
	fmt.Println("var comma-ok", f1(), ok1)

	var h C
	var f2, ok2 = any(keep(h.Get, h.Inc())).(func() int)
	h.Inc()
	fmt.Println("var comma-ok, right call", f2(), ok2)

	var k C
	var f3, n3 = keep(k.Get, k.Inc()), k.n
	k.Inc()
	fmt.Println("var pair", f3(), n3)

	var m C
	mm := map[int]func() int{0: m.Get}
	m.Inc()
	var f4, ok4 = mm[0]
	fmt.Println("var map comma-ok", f4(), ok4)

	var o C
	f5, ok5 := any(keep(o.Get, o.Inc())).(func() int)
	o.Inc()
	fmt.Println("define comma-ok", f5(), ok5)
}
