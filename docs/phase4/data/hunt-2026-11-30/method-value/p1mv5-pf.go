package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func ok() bool                            { return true }

var stored func() int

func store(f func() int) int { stored = f; return 0 }

func main() {
	e := &C{}
	fmt.Println("ptr value method, right call", use3(0, e.Get, e.Inc()))
	fmt.Println("ptr value method, left call", use3(e.Inc(), e.Get, 0))

	es := []*C{{}}
	fmt.Println("elem ptr value method, right call", use3(0, es[0].Get, es[0].Inc()))

	var a C
	if ok() && use3(0, a.Get, a.Inc()) == 101 {
		fmt.Println("and-operand: 101")
	} else {
		fmt.Println("and-operand: other")
	}

	var b C
	switch {
	case use3(0, b.Get, b.Inc()) == 101:
		fmt.Println("lone label: 101")
	default:
		fmt.Println("lone label: other")
	}

	var k C
	switch {
	case use3(0, k.Get, k.Inc()) == 1, use1(k.Get) == 7:
		fmt.Println("two labels: first")
	default:
		fmt.Println("two labels: default")
	}

	var d C
	n := 0
	for i := 0; use3(0, d.Get, d.Inc()) < 303 && n < 10; i++ {
		n++
	}
	fmt.Println("for cond", n, d.n)

	var o C
	xs := []int{0, 0, 0}
	xs[store(o.Get)]++
	o.n = 9
	fmt.Println("inc index", stored())

	var w C
	x := 0
	x += store(w.Get)
	w.n = 9
	fmt.Println("op-assign", stored())
}
