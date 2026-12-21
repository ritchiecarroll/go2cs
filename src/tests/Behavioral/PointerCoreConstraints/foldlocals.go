package main

import "fmt"

// A keyed pointer element of an ELIDED inner literal holds the pointer itself, as the outer literal's element does, so
// a pointer method called through the interface is seen through the pointer.

type ctr struct{ n int }

func (c *ctr) Inc() { c.n++ }

type incr interface{ Inc() }

func keyedInnerElems(p *ctr) int {
	g := [][]incr{{1: p}}
	g[0][1].Inc()
	m := map[string][]incr{"k": {0: p}}
	m["k"][0].Inc()
	a := [1][2]incr{{1: p}}
	a[0][1].Inc()
	return p.n
}

// The address of an erased P is the address of the parameter variable, so a write through it re-points p.

func addrErased[P *cell](p P) int {
	q := &p
	(**q).v = 3
	return (*p).v
}

func repointErased[P *cell](p, other P) (int, bool) {
	q := &p
	*q = other
	(*p).v = 9
	return (*other).v, p == other
}

func passErased[P *cell](p P) int { return (*p).v }

func addrThenPass[P *cell](p P) int {
	q := &p
	return passErased(*q) + passErased(p)
}

func namedPtrPtr[P *cell](p P) int {
	type pp *P
	q := pp(&p)
	(**q).v = 4
	return (*p).v
}

func foldLocals() {
	c := &ctr{}
	k := keyedInnerElems(c)
	x, y := &cell{}, &cell{}
	a := addrErased(x)
	b, same := repointErased(x, y)
	xv, yv := x.v, y.v
	t := addrThenPass(y)
	n := namedPtrPtr(x)
	fmt.Println("fold locals", k, c.n, a, b, same, xv, yv, t, n, x.v)
}
