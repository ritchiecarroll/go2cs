package main

import "fmt"

type Counter func() int

func (c *Counter) Wrap(add int) {
	old := *c
	*c = func() int { return old() + add }
}

func (c *Counter) Reset() {
	if c == nil || *c == nil {
		return
	}
	*c = one
}

func (c *Counter) Swap(o *Counter) {
	q := &c
	*q = o
	(*c).Wrap(1)
}

type Gen[T any] func() T

func (g *Gen[T]) Fix(v T) { *g = func() T { return v } }

type wrapper interface{ Wrap(int) }

type holder struct{ c Counter }

type embeds struct{ Counter }

func one() int { return 1 }

var pkgC Counter = one

func main() {
	fs := []Counter{one, one}
	fs[0].Wrap(10)
	for i := range fs {
		fs[i].Wrap(i + 1)
	}
	arr := [2]Counter{one, one}
	arr[1].Wrap(20)
	fmt.Println("elements", fs[0](), fs[1](), arr[0](), arr[1]())

	ph := &holder{c: one}
	ph.c.Wrap(30)
	e := embeds{one}
	e.Wrap(40)
	pe := &e
	pe.Wrap(1)
	fmt.Println("fields", ph.c(), e.Counter(), e.Counter.Value())

	var c Counter = one
	(*Counter).Wrap(&c, 50)
	var w wrapper = &c
	w.Wrap(2)
	fmt.Println("expression, interface", c())

	pkgC.Wrap(60)
	fmt.Println("package", pkgC())

	var g Gen[string]
	g.Fix("fixed")
	fmt.Println("generic", g())

	var n *Counter
	n.Reset()
	var z Counter
	z.Reset()
	c.Reset()
	fmt.Println("reset", n == nil, z == nil, c())

	var d Counter = one
	c.Swap(&d)
	fmt.Println("swap", c(), d())

	done := make(chan bool)
	go func() {
		d.Wrap(100)
		done <- true
	}()
	<-done
	fmt.Println("goroutine", d())
}

func (c Counter) Value() int { return c() }
