package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct {
	counter
	slots [3]counter
}

type holder struct {
	in   mid
	grid [2][2]mid
}

var calls int

func next() int { calls++; return 1 }

// a: parentheses in the chain, in a closure and outside one
func a() {
	var h holder
	f := func() { (h.in).counter.inc(); ((h).in).inc() }
	f()
	(h.in).counter.inc()
	p := &(h.in).counter
	p.inc()
	fmt.Println("a", h.in.n)
}

// b: array elements in the chain, and an index with a side effect
func b() {
	var h holder
	f := func() {
		h.in.slots[1].inc()
		h.in.slots[next()].inc()
		h.grid[1][0].slots[2].inc()
		h.grid[next()][0].inc()
	}
	f()
	fmt.Println("b", h.in.slots[1].n, h.grid[1][0].slots[2].n, h.grid[1][0].n, calls)
}

// c: a method value taken outside any closure, then called after a write
func c() {
	var h holder
	f := h.in.inc
	g := h.in.slots[0].inc
	h.in.n = 10
	f()
	g()
	fmt.Println("c", h.in.n, h.in.slots[0].n)
}

// d: a three-clause loop variable (one per pass) with the deep receiver in a kept closure
func d() {
	var fs []func() int
	for i, h := 0, (holder{}); i < 2; i++ {
		fs = append(fs, func() int { h.in.inc(); return h.in.n })
		h.in.n += 10
	}
	fmt.Println("d", fs[0](), fs[1](), fs[0]())
}

// e: a value receiver and a pointer receiver as the root
func (h holder) run() int {
	f := func() { h.in.inc() }
	f()
	return h.in.n
}

func (h *holder) runp() int {
	f := func() { h.in.inc() }
	f()
	return h.in.n
}

// f: the variable is reassigned whole after the closure is made; a returned closure
func f() func() int {
	var h holder
	bump := func() int { h.in.inc(); return h.in.n }
	bump()
	h = holder{}
	h.in.n = 5
	return bump
}

// g: a deferred call with the deep receiver in a closure that also reads a loop index
func g() (out int) {
	var h holder
	defer func() { out = h.in.n }()
	for i := 0; i < 3; i++ {
		defer func() { h.in.slots[i].inc(); h.in.inc() }()
	}
	return 0
}

func main() {
	a()
	b()
	c()
	d()
	var h holder
	fmt.Println("e", h.run(), h.in.n, h.runp(), h.in.n)
	fmt.Println("f", f()())
	fmt.Println("g", g())
}
