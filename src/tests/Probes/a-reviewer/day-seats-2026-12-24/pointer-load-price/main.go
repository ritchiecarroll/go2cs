// The price of a plain load through a pointer to a pointer, to a map, to a channel, to a func and to a number.
package main

import (
	"fmt"
	"time"
)

type node struct {
	v    int64
	next *node
}

const n = 100_000_000

var sink int64

//go:noinline
func loadPtr(pp **node) int64 {
	var s int64
	for i := 0; i < n; i++ {
		p := *pp
		s += p.v + int64(i&1)
	}
	return s
}

//go:noinline
func loadMap(pm *map[int]int64) int64 {
	var s int64
	for i := 0; i < n; i++ {
		m := *pm
		s += int64(len(m)) + int64(i&1)
	}
	return s
}

//go:noinline
func loadMapIndex(pm *map[int]int64) int64 {
	var s int64
	for i := 0; i < n/10; i++ {
		s += (*pm)[i&3]
	}
	return s
}

//go:noinline
func loadChan(pc *chan int) int64 {
	var s int64
	for i := 0; i < n; i++ {
		c := *pc
		s += int64(cap(c)) + int64(i&1)
	}
	return s
}

//go:noinline
func loadInt(pi *int64) int64 {
	var s int64
	for i := 0; i < n; i++ {
		s += *pi + int64(i&1)
	}
	return s
}

//go:noinline
func loadElems(xs []*node) int64 {
	var s int64
	for i := 0; i < n; i++ {
		pp := &xs[i&7]
		s += (*pp).v
	}
	return s
}

//go:noinline
func loadField(h *struct {
	pad int64
	p   *node
}) int64 {
	var s int64
	for i := 0; i < n; i++ {
		pp := &h.p
		s += (*pp).v + int64(i&1)
	}
	return s
}

func best(name string, per int, f func() int64) {
	var min time.Duration
	var r int64
	for range 5 {
		t := time.Now()
		r = f()
		d := time.Since(t)
		if min == 0 || d < min {
			min = d
		}
	}
	sink += r
	fmt.Printf("%-14s %6.2f ns/op  (sum %d)\n", name, float64(min.Nanoseconds())/float64(per), r)
}

func main() {
	nd := &node{v: 3}
	m := map[int]int64{0: 1, 1: 2, 2: 3, 3: 4}
	c := make(chan int, 5)
	x := int64(7)
	xs := make([]*node, 8)
	for i := range xs {
		xs[i] = &node{v: int64(i)}
	}
	h := &struct {
		pad int64
		p   *node
	}{p: nd}
	best("**T", n, func() int64 { return loadPtr(&nd) })
	best("*map len", n, func() int64 { return loadMap(&m) })
	best("*map index", n/10, func() int64 { return loadMapIndex(&m) })
	best("*chan cap", n, func() int64 { return loadChan(&c) })
	best("*int64", n, func() int64 { return loadInt(&x) })
	best("&xs[i] **T", n, func() int64 { return loadElems(xs) })
	best("&h.p **T", n, func() int64 { return loadField(h) })
}
