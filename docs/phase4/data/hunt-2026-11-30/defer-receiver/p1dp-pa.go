package main

import "fmt"

type C struct{ n int }

func (c *C) Inc(k int) { c.n += k }
func (c C) Get() int   { return c.n }

type W struct {
	C
	in  C
	arr [2]C
}

var calls int

func idx() int { calls++; return 1 }
func arg() int { calls += 10; return 2 }

// a: value-receiver method deferred: Go copies the receiver at the statement (near miss)
func a(c C) {
	defer func() { fmt.Println("a end", c.n) }()
	defer fmt.Println("a get", c.Get())
	defer c.Get()
	c.n = 5
}

// b: a field, a promoted method, and an element with a call index; arguments evaluated at the statement
func b(w W) (r W) {
	defer func() { fmt.Println("b end", w.in.n, w.n, w.arr[1].n, r.in.n, calls) }()
	defer w.in.Inc(1)
	defer w.Inc(2)
	defer w.arr[idx()].Inc(arg())
	defer r.in.Inc(4)
	w.in.n, w.n = 100, 200
	calls = 1000
	return
}

// c: a loop: one variable per pass, each deferred call writes its own
func c() {
	var keep []*C
	for i := 0; i < 2; i++ {
		v := C{n: i}
		defer v.Inc(10)
		keep = append(keep, &v)
	}
	for _, v := range []C{{1}, {2}} {
		defer v.Inc(20)
		defer func() { fmt.Println("c range", v.n) }()
	}
	defer func() { fmt.Println("c end", keep[0].n, keep[1].n) }()
}

// d: a deferred call inside a closure on a captured variable, and a parenthesized callee
func d() {
	var v C
	func() {
		defer v.Inc(1)
		defer (v.Inc)(2)
	}()
	fmt.Println("d", v.n)
}

// e: a pointer variable (no address taken), and a variable only read after
func e() {
	p := &C{}
	defer func() { fmt.Println("e end", p.n) }()
	defer p.Inc(3)
	q := p
	p = &C{n: 50}
	_ = q
}

// f: go on a field and an element
func f(w W) {
	done := make(chan bool)
	go func() { w.in.Inc(1); done <- true }()
	<-done
	go w.arr[0].incDone(2, done)
	<-done
	fmt.Println("f", w.in.n, w.arr[0].n)
}

func (c *C) incDone(k int, done chan bool) { c.n += k; done <- true }

// g: a named result read by the caller after a deferred write, with a panic recovered
func g() (r C) {
	defer func() { recover() }()
	defer r.Inc(7)
	panic("x")
}

// h: generic struct
type G[T any] struct {
	v T
	n int
}

func (g *G[T]) Inc() { g.n++ }

func h(x G[string]) int {
	defer func() { fmt.Println("h end", x.n) }()
	defer x.Inc()
	return x.n
}

func main() {
	a(C{n: 1})
	b(W{})
	c()
	d()
	e()
	f(W{})
	fmt.Println("g", g().n)
	fmt.Println("h", h(G[string]{}))
}
