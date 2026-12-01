package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct {
	counter
	tag string
}

type top struct {
	mid
	hits atomic.Int64
}

type guarded struct {
	sync.Mutex
	n int
}

type cache struct {
	guarded
	name string
}

type holder struct {
	in  mid
	ptr *mid
	sl  []mid
}

type gbox[T any] struct {
	c counter
	v T
}

type gouter[T any] struct{ b gbox[T] }

// a: a method promoted through two embeds from the variable itself
func a() {
	var t top
	inc := func() { t.inc() }
	inc()
	inc()
	fmt.Println("a", t.n)
}

// b: the commonest form: a mutex two embeds up, locked in a closure, tested outside
func b() {
	var c cache
	lock := func() { c.Lock() }
	lock()
	fmt.Println("b", c.TryLock())
	c.Unlock()
}

// c: a method value taken in the closure
func c() {
	var h holder
	bump := func() {
		f := h.in.inc
		f()
	}
	bump()
	fmt.Println("c", h.in.n)
}

// d: a nested closure
func d() {
	var h holder
	outer := func() {
		inner := func() { h.in.counter.inc() }
		inner()
	}
	outer()
	fmt.Println("d", h.in.n)
}

// e: a parameter and a named result as the variable
func e(h holder) (r holder) {
	p := func() { h.in.inc() }
	p()
	q := func() { r.in.inc(); r.in.inc() }
	q()
	fmt.Println("e", h.in.n)
	return
}

// f: near misses: the chain passes a pointer or a slice element, so the copy shares the target
func f() {
	h := holder{ptr: &mid{}, sl: make([]mid, 1)}
	g := func() {
		h.ptr.inc()
		h.sl[0].inc()
	}
	g()
	fmt.Println("f", h.ptr.n, h.sl[0].n)
}

// g: a generic struct two fields down
func g() {
	var o gouter[string]
	inc := func() { o.b.c.inc() }
	inc()
	fmt.Println("g", o.b.c.n)
}

// h: a goroutine with a WaitGroup, the deep receiver in a loop body
func h() {
	var t top
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t.hits.Add(1)
			t.mid.counter.inc()
		}()
		wg.Wait()
	}
	fmt.Println("h", t.hits.Load(), t.n)
}

// i: the address taken explicitly in the closure
func i() {
	var h holder
	p := func() *counter { return &h.in.counter }
	p().inc()
	fmt.Println("i", h.in.n)
}

// j: the method called on a range variable's deep field in a closure
func j() {
	total := 0
	for _, v := range []holder{{}, {}} {
		bump := func() { v.in.inc() }
		bump()
		total += v.in.n
	}
	fmt.Println("j", total)
}

func main() {
	a()
	b()
	c()
	d()
	fmt.Println("e", e(holder{}).in.n)
	f()
	g()
	h()
	i()
	j()
}
