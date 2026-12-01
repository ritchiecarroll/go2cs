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
	mids [2]mid
	grid [2][2]mid
}

var calls int

func next() int { calls++; return 1 }

// a: promoted method, array-of-arrays element, no closure
func a() {
	var h holder
	h.grid[next()][0].inc()
	h.grid[1][0].inc()
	fmt.Println("a", h.grid[1][0].n, calls)
}

// b: the same two inside a closure
func b() {
	var h holder
	f := func() {
		h.grid[next()][0].inc()
		h.grid[1][0].inc()
	}
	f()
	fmt.Println("b", h.grid[1][0].n, calls)
}

// c: promoted method, one array level, call index and constant index
func c() {
	var h holder
	h.mids[next()].inc()
	h.mids[1].inc()
	f := func() {
		h.mids[next()].inc()
		h.mids[1].inc()
	}
	f()
	fmt.Println("c", h.mids[1].n, calls)
}

// d: direct (not promoted) method on the array-of-arrays element's field
func d() {
	var h holder
	f := func() {
		h.grid[next()][0].counter.inc()
		h.grid[next()][next()].slots[next()].inc()
	}
	f()
	fmt.Println("d", h.grid[1][0].n, h.grid[1][1].slots[1].n, calls)
}

func main() {
	a()
	b()
	c()
	d()
}
