package main

import (
	"fmt"
	"sync"
)

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

type T struct {
	f func() int
	n int
}

func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func ok() bool                            { return true }
func gen[V any](f func() V, b int) V      { return f() }

func ret() int {
	var c C
	defer func() {}()
	return use3(0, c.Get, c.Inc())
}

func main() {
	var a C
	chs := []chan int{make(chan int, 1), make(chan int, 1)}
	chs[1] <- 7
	select {
	case v := <-chs[use3(0, a.Get, a.Inc())-100]:
		fmt.Println("select receive index", v)
	}

	var b C
	var wg sync.WaitGroup
	wg.Add(1)
	go func(n int) { fmt.Println("go args", n); wg.Done() }(use3(0, b.Get, b.Inc()))
	wg.Wait()
	fmt.Println("return with defer", ret())

	var c C
	for use3(0, c.Get, c.Inc()) < 303 {
	}
	fmt.Println("plain for cond", c.n)

	var d C
	if x := 1; use3(x, d.Get, d.Inc()) == 10101 {
		fmt.Println("if init and cond: 10101")
	} else if ok() && use3(0, d.Get, d.Inc()) == 202 {
		fmt.Println("else-if and: 202")
	}

	var e C
	if func() bool { return use3(0, e.Get, e.Inc()) == 101 }() {
		fmt.Println("closure in condition: 101")
	}

	var g C
	v, isInt := any(use3(0, g.Get, g.Inc())).(int)
	m := map[int]string{101: "x"}
	w, has := m[use3(0, g.Get, g.Inc())-101]
	fmt.Println("comma-ok", v, isInt, w, has)

	var h C
	x, y := use3(0, h.Get, h.Inc()), h.n
	fmt.Println("tuple", x, y, gen(h.Get, h.Inc()))

	var k C
	t := T{f: k.Get, n: k.Inc()}
	fmt.Println("struct literal", t.f(), t.n)

	var o C
	arr := make([]int, 3)
	arr[o.Inc()] = use1(o.Get)
	fmt.Println("index store", arr)

	p := &C{}
	fmt.Println("explicit deref", use3(0, (*p).Get, p.Inc()))

	var q C
	xs := []int{1, 2, 3}
	for i := range xs[:use3(0, q.Get, q.Inc())-99] {
		fmt.Println("range slice", i)
	}

	var r C
outer:
	for i := 0; i < 2; i++ {
		switch {
		case i == 0:
			continue outer
		case use3(i, r.Get, r.Inc()) == 10101:
			fmt.Println("labeled: 10101")
		}
	}

	var s C
	z := ok() || use3(0, s.Get, s.Inc()) == 101
	fmt.Println("or skipped", z, s.n)
}
