package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type H uintptr
type P *int
type node struct {
	name string
	p    *int
	n    *node
	u    uintptr
	h    H
	d    P
	m    map[string]int
	c    chan int
	f    func() int
}

var gp *int
var gu uintptr

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	f()
}

func ops(name string, w *unsafe.Pointer, v, v2 unsafe.Pointer, is func(unsafe.Pointer) bool) {
	try(name, func() {
		runtime.GC()
		*w = v
		fmt.Print(name, " store ", is(v), " load ", *w == v)
		atomic.StorePointer(w, v2)
		fmt.Print(" atomic ", is(v2), atomic.LoadPointer(w) == v2)
		fmt.Print(" cas ", atomic.CompareAndSwapPointer(w, v, v), atomic.CompareAndSwapPointer(w, v2, v), is(v))
		fmt.Print(" swap ", atomic.SwapPointer(w, nil) == v, is(nil))
		fmt.Println(" nil", *w == nil)
	})
}

func main() {
	a, b := new(int), new(int)
	va, vb := unsafe.Pointer(a), unsafe.Pointer(b)
	x := &node{name: "x"}
	na, nb := unsafe.Pointer(&node{}), unsafe.Pointer(&node{})
	var lp *int
	e := make([]*int, 3)
	q := unsafe.Pointer(&lp)
	ops("local", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(lp) == v })
	q = unsafe.Pointer(&gp)
	ops("global", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(gp) == v })
	q = unsafe.Pointer(&e[1])
	ops("element", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(e[1]) == v })
	q = unsafe.Pointer(&x.p)
	ops("field", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.p) == v })
	q = unsafe.Pointer(&x.n)
	ops("field node", (*unsafe.Pointer)(q), na, nb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.n) == v })
	q = unsafe.Pointer(&x.u)
	ops("uintptr", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return x.u == uintptr(v) })
	q = unsafe.Pointer(&x.h)
	ops("handle", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return uintptr(x.h) == uintptr(v) })
	q = unsafe.Pointer(&gu)
	ops("global uintptr", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return gu == uintptr(v) })
	q = unsafe.Pointer(&x.d)
	ops("defined pointer", (*unsafe.Pointer)(q), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.d) == v })
	q = unsafe.Pointer(&x.m)
	ops("map", (*unsafe.Pointer)(q), nil, nil, func(v unsafe.Pointer) bool { return x.m == nil })
	q = unsafe.Pointer(&x.c)
	ops("chan", (*unsafe.Pointer)(q), nil, nil, func(v unsafe.Pointer) bool { return x.c == nil })
	q = unsafe.Pointer(&x.f)
	ops("func", (*unsafe.Pointer)(q), nil, nil, func(v unsafe.Pointer) bool { return x.f == nil })
	fmt.Println(x.name)
}
