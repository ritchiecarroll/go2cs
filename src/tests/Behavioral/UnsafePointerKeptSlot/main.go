package main

// (*unsafe.Pointer)(unsafe.Pointer(&x)) kept in a variable, handed to a function, returned or held in a field is a pointer to
// x: what is written through it reaches x, and what is written to x is read through it. UnsafePointerSlotWrite has the
// writes through the conversion itself.

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type handle uintptr

type pair struct {
	p *int
	s string
}

type node struct {
	name string
	p    *int
	n    *node
	u    uintptr
	h    handle
	m    map[string]int
	c    chan int
	f    func() int
	t    pair
	s    string
	b    []int
	i    any
}

type holder struct{ slot *unsafe.Pointer }

var (
	gp   *int
	gu   uintptr
	kept = (*unsafe.Pointer)(unsafe.Pointer(&gp))
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

// ops writes v and v2 through w in each way there is; is says whether the variable holds what was written.
func ops(name string, w *unsafe.Pointer, v, v2 unsafe.Pointer, is func(unsafe.Pointer) bool) {
	runtime.GC()
	*w = v
	fmt.Print(name, ": store ", is(v), " load ", *w == v)
	atomic.StorePointer(w, v2)
	fmt.Print(", atomic ", is(v2), " ", atomic.LoadPointer(w) == v2)
	fmt.Print(", cas ", atomic.CompareAndSwapPointer(w, v2, v), " ", is(v))
	fmt.Print(", swap ", atomic.SwapPointer(w, nil) == v, " ", is(nil))
	fmt.Println(", nil", *w == nil)
}

func slotOf(x *node) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(&x.p)) }

func through(p **int, v *int) {
	w := (*unsafe.Pointer)(unsafe.Pointer(p))
	*w = unsafe.Pointer(v)
}

func main() {
	a, b := new(int), new(int)
	va, vb := unsafe.Pointer(a), unsafe.Pointer(b)
	x := &node{name: "x"}
	var lp *int
	var lu uintptr
	e := make([]*int, 3)

	ops("local", (*unsafe.Pointer)(unsafe.Pointer(&lp)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(lp) == v })
	ops("global", kept, va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(gp) == v })
	ops("element", (*unsafe.Pointer)(unsafe.Pointer(&e[1])), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(e[1]) == v })
	ops("field", slotOf(x), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.p) == v })
	ops("field through a number", (*unsafe.Pointer)(noescape(unsafe.Pointer(&x.p))), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.p) == v })
	ops("field of its own type", (*unsafe.Pointer)(unsafe.Pointer(&x.n)), unsafe.Pointer(x), unsafe.Pointer(new(node)), func(v unsafe.Pointer) bool { return unsafe.Pointer(x.n) == v })
	ops("first word of a struct", (*unsafe.Pointer)(unsafe.Pointer(&x.t)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.t.p) == v })
	ops("uintptr", (*unsafe.Pointer)(unsafe.Pointer(&lu)), va, vb, func(v unsafe.Pointer) bool { return lu == uintptr(v) })
	ops("uintptr global", (*unsafe.Pointer)(unsafe.Pointer(&gu)), va, vb, func(v unsafe.Pointer) bool { return gu == uintptr(v) })
	ops("uintptr field", (*unsafe.Pointer)(unsafe.Pointer(&x.u)), va, vb, func(v unsafe.Pointer) bool { return x.u == uintptr(v) })
	ops("uintptr field through a number", (*unsafe.Pointer)(noescape(unsafe.Pointer(&x.u))), va, vb, func(v unsafe.Pointer) bool { return x.u == uintptr(v) })
	ops("handle", (*unsafe.Pointer)(unsafe.Pointer(&x.h)), va, vb, func(v unsafe.Pointer) bool { return uintptr(x.h) == uintptr(v) })

	through(&x.p, a)
	fmt.Println("parameter:", x.p == a)
	h := holder{(*unsafe.Pointer)(unsafe.Pointer(&x.p))}
	*h.slot = vb
	fmt.Println("held in a field:", x.p == b)
	store := atomic.StorePointer
	store((*unsafe.Pointer)(unsafe.Pointer(&x.p)), va)
	fmt.Println("a func value:", x.p == a)
	w := (*unsafe.Pointer)(unsafe.Pointer(&x.p))
	x.p = b
	fmt.Println("read after a write to the variable:", *w == vb, *(*int)(*w) == *b)

	// A map, a channel and a func: one word each.
	m, c, f := map[string]int{"k": 3}, make(chan int, 4), func() int { return 5 }
	mw, cw, fw := (*unsafe.Pointer)(unsafe.Pointer(&x.m)), (*unsafe.Pointer)(unsafe.Pointer(&x.c)), (*unsafe.Pointer)(unsafe.Pointer(&x.f))
	fmt.Println("nil words:", *mw == nil, *cw == nil, *fw == nil)
	*mw = *(*unsafe.Pointer)(unsafe.Pointer(&m))
	*cw = *(*unsafe.Pointer)(unsafe.Pointer(&c))
	*fw = *(*unsafe.Pointer)(unsafe.Pointer(&f))
	fmt.Println("stored words:", x.m["k"], cap(x.c), x.f(), *mw == nil, *cw == nil, *fw == nil)
	*mw = nil
	*cw = nil
	*fw = nil
	fmt.Println("stored nil:", x.m == nil, x.c == nil, x.f == nil)

	// The word of a string, a slice and an interface is read.
	sw, bw, iw := (*unsafe.Pointer)(unsafe.Pointer(&x.s)), (*unsafe.Pointer)(unsafe.Pointer(&x.b)), (*unsafe.Pointer)(unsafe.Pointer(&x.i))
	fmt.Println("empty:", *sw == nil, *bw == nil, *iw == nil)
	x.s, x.b, x.i = "abc", []int{7, 8}, 9
	fmt.Println("set:", *(*byte)(*sw), *(*int)(*bw), *iw == nil)
	fmt.Println(x.name)
}
