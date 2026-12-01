package main

import "fmt"

type C struct{ n int }

func (c C) Get() int   { return c.n }
func (c *C) Inc() int  { c.n++; return c.n }
func (c *C) PGet() int { return c.n }

type G interface{ Get() int }

func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func useb(f func() int, b bool) int {
	if b {
		return f() + 1000
	}
	return f()
}
func use4(a int, f func() int, b int, c int) int { return a*1000000 + f()*10000 + b*100 + c }
func no() bool                                   { return false }
func incb(c *C) bool                             { c.n++; return true }

func ret() (func() int, int) {
	var c C
	return c.Get, c.Inc()
}

func retLeft() (int, func() int) {
	var c C
	return c.Inc(), c.Get
}

func main() {
	var c C
	fmt.Println("short-circuit right", useb(c.Get, no() || incb(&c)))

	var d C
	fmt.Println("reads around", use4(d.n, d.Get, d.Inc(), d.n))

	f, n := ret()
	fmt.Println("return tuple", f(), n)
	n2, f2 := retLeft()
	fmt.Println("return tuple left", n2, f2())

	e := &C{}
	fmt.Println("value method through pointer, right call", use3(0, e.Get, e.Inc()))
	g := e.Get
	e.n = 50
	fmt.Println("value method through pointer, later write", g())

	p := &C{1}
	q := &C{2}
	swap := func() int { p = q; return 0 }
	fmt.Println("pointer method, receiver reassigned", use3(0, p.PGet, swap()))

	var i G = C{1}
	reset := func() int { i = C{2}; return 0 }
	fmt.Println("interface, receiver reassigned", use3(0, i.Get, reset()))

	var h C
	switch x := use1(h.Get); x + use3(0, h.Get, h.Inc()) {
	case 1:
		fmt.Println("switch init and tag: 1")
	default:
		fmt.Println("switch init and tag: other")
	}

	var k C
	switch {
	case use3(0, k.Get, k.Inc()) == 1, use1(k.Get) == 7:
		fmt.Println("two labels: first")
	default:
		fmt.Println("two labels: default")
	}

	var m C
	if use3(0, m.Get, m.Inc()) == 5 {
		fmt.Println("if")
	} else if v := use3(0, m.Get, m.Inc()); v == 2 {
		fmt.Println("else if init", v)
	} else if use3(0, m.Get, m.Inc()) == 303 {
		fmt.Println("else if cond")
	}

	var o C
	xs := []int{0, 0, 0}
	xs[use3(0, o.Get, o.Inc())%3]++
	total := 0
	total += use3(0, o.Get, o.Inc())
	fmt.Println("inc and op-assign", xs, total)

	var r C
	func() {
		defer fmt.Println("defer args", use3(0, r.Get, r.Inc()))
	}()

	var s C
	ch := make(chan int, 1)
	ch <- use3(0, s.Get, s.Inc())
	fmt.Println("send", <-ch)

	var t C
	lit := []int{use3(0, t.Get, t.Inc()), t.n}
	fmt.Println("composite", lit)
}
