package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func keep(f func() int, b int) func() int { return f }
func two() (int, int)                     { fmt.Println("  two"); return 1, 2 }
func add(a, b int) int                    { return a + b }
func idx() int                            { fmt.Println("  idx"); return 0 }

func main() {
	var g C
	var f1, ok1 = any(g.Get).(func() int)
	g.Inc()
	fmt.Println("var comma-ok", f1(), ok1)

	var h C
	var f2, ok2 = any(keep(h.Get, h.Inc())).(func() int)
	h.Inc()
	fmt.Println("var comma-ok, right call", f2(), ok2)

	m := map[int]string{3: "three"}
	var w, has = m[idx()+add(two())]
	fmt.Println("var comma-ok spread", w, has)

	w2, has2 := m[idx()+add(two())]
	fmt.Println("define comma-ok spread", w2, has2)

	var one = add(two())
	fmt.Println("var spread", one)

	var k C
	ch := make(chan func() int, 1)
	chs := map[int]chan func() int{1: ch}
	ch <- k.Get
	var f3, ok3 = <-chs[keep(k.Get, k.Inc())()]
	fmt.Println("var comma-ok receive", f3(), ok3)
}
