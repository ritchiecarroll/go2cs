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
	ops("local", (*unsafe.Pointer)(unsafe.Pointer(&lp)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(lp) == v })
	ops("global", (*unsafe.Pointer)(unsafe.Pointer(&gp)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(gp) == v })
	ops("element", (*unsafe.Pointer)(unsafe.Pointer(&e[1])), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(e[1]) == v })
	ops("field", (*unsafe.Pointer)(unsafe.Pointer(&x.p)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.p) == v })
	ops("field node", (*unsafe.Pointer)(unsafe.Pointer(&x.n)), na, nb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.n) == v })
	ops("uintptr", (*unsafe.Pointer)(unsafe.Pointer(&x.u)), va, vb, func(v unsafe.Pointer) bool { return x.u == uintptr(v) })
	ops("handle", (*unsafe.Pointer)(unsafe.Pointer(&x.h)), va, vb, func(v unsafe.Pointer) bool { return uintptr(x.h) == uintptr(v) })
	ops("global uintptr", (*unsafe.Pointer)(unsafe.Pointer(&gu)), va, vb, func(v unsafe.Pointer) bool { return gu == uintptr(v) })
	ops("defined pointer", (*unsafe.Pointer)(unsafe.Pointer(&x.d)), va, vb, func(v unsafe.Pointer) bool { return unsafe.Pointer(x.d) == v })
	ops("map", (*unsafe.Pointer)(unsafe.Pointer(&x.m)), nil, nil, func(v unsafe.Pointer) bool { return x.m == nil })
	ops("chan", (*unsafe.Pointer)(unsafe.Pointer(&x.c)), nil, nil, func(v unsafe.Pointer) bool { return x.c == nil })
	ops("func", (*unsafe.Pointer)(unsafe.Pointer(&x.f)), nil, nil, func(v unsafe.Pointer) bool { return x.f == nil })
	fmt.Println(x.name)
}
