package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type H uintptr
type box struct {
	u uintptr
	h H
	s string
}

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }
func take(p *unsafe.Pointer)                   { *p = nil }

var g uintptr

func main() {
	b := &box{u: 7, h: 7}
	x := new(int)
	n := uintptr(3)
	r1 := *(*unsafe.Pointer)(unsafe.Pointer(&b.u))
	r2 := *(*unsafe.Pointer)(noescape(unsafe.Pointer(&b.u)))
	r3 := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&b.u)))
	r4 := atomic.LoadPointer((*unsafe.Pointer)(noescape(unsafe.Pointer(&b.u))))
	fmt.Println(uintptr(r1), uintptr(r2), uintptr(r3), uintptr(r4))
	take((*unsafe.Pointer)(unsafe.Pointer(&b.u)))
	fmt.Println(b.u)
	b.u = 7
	take((*unsafe.Pointer)(noescape(unsafe.Pointer(&b.u))))
	fmt.Println(b.u)
	w1 := (*unsafe.Pointer)(unsafe.Pointer(&n))
	*w1 = unsafe.Pointer(x)
	fmt.Println(n == uintptr(unsafe.Pointer(x)))
	w2 := (*unsafe.Pointer)(noescape(unsafe.Pointer(&g)))
	*w2 = unsafe.Pointer(x)
	fmt.Println(g == uintptr(unsafe.Pointer(x)))
	w3 := (*unsafe.Pointer)(noescape(unsafe.Pointer(&b.h)))
	*w3 = unsafe.Pointer(x)
	fmt.Println(uintptr(b.h) == uintptr(unsafe.Pointer(x)), *w3 == unsafe.Pointer(x))
	w4 := (*unsafe.Pointer)(unsafe.Pointer(&b.h))
	*w4 = nil
	fmt.Println(b.h)
	pp := &b.u
	w5 := (*unsafe.Pointer)(noescape(unsafe.Pointer(pp)))
	atomic.StorePointer(w5, unsafe.Pointer(x))
	fmt.Println(b.u == uintptr(unsafe.Pointer(x)))
}
