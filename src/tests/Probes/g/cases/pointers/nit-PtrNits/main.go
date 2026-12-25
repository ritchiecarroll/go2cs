package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

func main() {
	// NIT 1: CAS whose old is the array's pointer converted, the slot holding &arr[0].
	var arr [3]int
	ip := &arr[0]
	ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer((*int)(unsafe.Pointer(&arr))), unsafe.Pointer(&arr[2]))
	fmt.Println("nit1 CAS old (*int)(unsafe.Pointer(&arr)), slot &arr[0]:", ok, ip == &arr[2])
	// Control: the same old spelled &arr[0].
	ip = &arr[0]
	ok = atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(&arr[0]), unsafe.Pointer(&arr[2]))
	fmt.Println("nit1 control, old &arr[0]:", ok, ip == &arr[2])

	// NIT 2: LoadPointer of a struct's first pointer field word.
	x := 1
	v := struct{ p, q *int }{p: &x}
	fmt.Println("nit2 LoadPointer of a struct's first word:", (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&v)))) == &x)
	// Control: one pointer variable.
	pv := &x
	fmt.Println("nit2 control, a *int variable:", (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&pv)))) == &x)

	// NIT 3: StorePointer held in a func value.
	var fp *int
	f := atomic.StorePointer
	f((*unsafe.Pointer)(unsafe.Pointer(&fp)), unsafe.Pointer(&x))
	fmt.Println("nit3 StorePointer through a func value:", fp == &x)
}
