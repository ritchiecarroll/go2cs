package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type node struct{ v int }

type rnode struct{ s string }

func main() {
	n := &node{42}
	words := make([]unsafe.Pointer, 4)
	atomic.StorePointer(&words[1], unsafe.Pointer(n))
	fmt.Println("workaround", (*node)(atomic.LoadPointer(&words[1])).v, words[0] == nil)

	u := make([]uintptr, 4)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u[1])), unsafe.Pointer(n))
	fmt.Println("slot nonzero", u[1] != 0, u[1] == uintptr(unsafe.Pointer(n)))
	*(*unsafe.Pointer)(unsafe.Pointer(&u[2])) = unsafe.Pointer(n)
	fmt.Println("plain store", u[2] != 0, u[2] == uintptr(unsafe.Pointer(n)))
	p := *(*unsafe.Pointer)(unsafe.Pointer(&u[2]))
	fmt.Println("plain load", p != nil, p == unsafe.Pointer(n))

	var one uintptr
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&one)), unsafe.Pointer(n))
	fmt.Println("variable", one != 0, atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&one))) == unsafe.Pointer(n))

	r := &rnode{"r"}
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u[3])), unsafe.Pointer(r))
	q := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&u[3])))
	fmt.Println("reference node", u[3] != 0, q == unsafe.Pointer(r))
}
