package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

type W struct{ C }
type PW struct{ *C }
type I interface{ Get() int }

var keep func() int

func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func usev(a int, v int, b int) int        { return a*10000 + v*100 + b }
func store(f func() int) int              { keep = f; return 0 }
func mk(n int) C                          { return C{n} }

func right() {
	var c C
	fmt.Println("R1 ident", use3(0, c.Get, c.Inc()))
	fmt.Println("R1v plain read", usev(0, c.n, c.Inc()))
	var w W
	fmt.Println("R2 promoted", use3(0, w.Get, w.Inc()))
	pw := PW{&C{}}
	fmt.Println("R3 ptr promoted", use3(0, pw.Get, pw.Inc()))
	s := []C{{}}
	fmt.Println("R4 index", use3(0, s[0].Get, s[0].Inc()))
	var d C
	fn, a := d.Get, d.Inc()
	fmt.Println("R5 tuple define", fn(), a)
	var e C
	var fn2 func() int
	var a2 int
	fn2, a2 = e.Get, e.Inc()
	fmt.Println("R6 tuple assign", fn2(), a2)
	var g C
	fs := []func() int{g.Get, func() int { return g.Inc() }}
	g.Inc()
	fmt.Println("R7 literal then call", fs[0](), fs[1]())
	var h C
	fmt.Println("R8 literal with call", []int{use3(0, h.Get, 0), h.Inc()})
	var k C
	x := use3(0, k.Get, 0) + k.Inc()
	fmt.Println("R9 binary", x)
	var m C
	fmt.Println("R10 both sides", use3(m.Inc(), m.Get, m.Inc()))
	var i I = C{5}
	fmt.Println("R11 iface", use3(0, i.Get, func() int { i = C{6}; return 0 }()))
	fmt.Println("R12 call recv", use3(0, mk(7).Get, 0))
}

func tags() {
	var c C
	switch store(c.Get) {
	case 0:
		c.Inc()
		fmt.Println("T1 switch tag", keep())
	}
	switch {
	case store(c.Get) == 0:
		c.Inc()
		fmt.Println("T2 tagless case", keep())
	}
	if store(c.Get) == 0 {
		c.Inc()
		fmt.Println("T3 if cond", keep())
	}
	for store(c.Get) == 0 {
		c.Inc()
		fmt.Println("T4 for cond", keep())
		break
	}
	switch v := store(c.Get); v {
	case 0:
		c.Inc()
		fmt.Println("T5 switch init", keep())
	}
	switch c.n {
	case store(c.Get):
		fmt.Println("no")
	default:
		c.Inc()
		fmt.Println("T6 case expr", keep())
	}
}

func main() {
	right()
	tags()
}
