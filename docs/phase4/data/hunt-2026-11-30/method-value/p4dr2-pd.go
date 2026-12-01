package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct {
	counter
}

type holder struct {
	mids [2]mid
	ms   []mid
}

var g holder
var garr [2]mid

// a: a local array of structs, promoted pointer method on an element
func a() {
	var arr [2]mid
	arr[1].inc()
	for i := range arr {
		arr[i].inc()
	}
	fmt.Println("a", arr[0].n, arr[1].n)
}

// b: an array field of a local struct
func b() {
	var h holder
	h.mids[1].inc()
	fmt.Println("b", h.mids[1].n)
}

// c: a slice field and a local slice
func c() {
	h := holder{ms: make([]mid, 2)}
	h.ms[1].inc()
	s := make([]mid, 2)
	s[1].inc()
	fmt.Println("c", h.ms[1].n, s[1].n)
}

// d: through a pointer, a parameter and a package variable
func d(hp *holder, hv holder) {
	hp.mids[1].inc()
	hv.mids[1].inc()
	g.mids[1].inc()
	garr[1].inc()
	fmt.Println("d", hp.mids[1].n, hv.mids[1].n, g.mids[1].n, garr[1].n)
}

// e: a method on the holder (pointer and value receivers)
func (h *holder) bump()     { h.mids[1].inc() }
func (h holder) bumpv() int { h.mids[1].inc(); return h.mids[1].n }

func main() {
	a()
	b()
	c()
	var h holder
	d(&h, h)
	h.bump()
	fmt.Println("e", h.mids[1].n, h.bumpv(), h.mids[1].n)
}
