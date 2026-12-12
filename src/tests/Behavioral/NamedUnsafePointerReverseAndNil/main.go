package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type Pointer unsafe.Pointer

type atomicInfo struct{ p Pointer }

type holder struct {
	n  int
	up unsafe.Pointer
}

func main() {
	x := 42
	p := Pointer(unsafe.Pointer(&x))
	var q Pointer

	// (b) a nil that reaches the wrapper by each route compares equal to nil and to another nil.
	var mi atomicInfo
	pp := (*unsafe.Pointer)(&mi.p)
	fmt.Println("zero", mi.p == nil, mi.p == q)
	atomic.StorePointer(pp, unsafe.Pointer(p))
	fmt.Println("set", mi.p == nil, mi.p != nil, mi.p == p)
	atomic.StorePointer(pp, nil)
	fmt.Println("store-nil", mi.p == nil, mi.p != nil, mi.p == q, q == mi.p, unsafe.Pointer(mi.p) == nil)
	atomic.StorePointer(pp, unsafe.Pointer(p))
	old := atomic.SwapPointer(pp, nil)
	fmt.Println("swap-nil", mi.p == nil, mi.p == q, Pointer(old) == p)
	fmt.Println("cas-nil", atomic.CompareAndSwapPointer(pp, nil, unsafe.Pointer(p)), mi.p == p)
	atomic.StorePointer(pp, nil)
	m := map[Pointer]int{q: 1}
	v, ok := m[mi.p]
	fmt.Println("map-key", v, ok, len(m))
	m[mi.p] = 2
	fmt.Println("map-store", len(m), m[q])
	var e any = mi.p
	var z any = q
	fmt.Println("iface", e == z)

	// (a) the reverse conversion, *unsafe.Pointer to *Pointer, over each storage kind.
	var up unsafe.Pointer
	rp := (*Pointer)(&up)
	*rp = p
	fmt.Println("reverse-store", up == unsafe.Pointer(p))
	up = nil
	fmt.Println("reverse-read", *rp == nil)
	var h holder
	fp := (*Pointer)(&h.up)
	*fp = p
	fmt.Println("reverse-field", h.up == unsafe.Pointer(p), *fp == p)
	ups := make([]unsafe.Pointer, 3)
	ep := (*Pointer)(&ups[1])
	*ep = p
	fmt.Println("reverse-element", ups[1] == unsafe.Pointer(p), ups[0] == nil, *ep == p)
	np := new(unsafe.Pointer)
	*(*Pointer)(np) = p
	fmt.Println("reverse-new", *np == unsafe.Pointer(p))
	rt := (*unsafe.Pointer)(rp)
	fmt.Println("round-trip", rt == &up)
}
