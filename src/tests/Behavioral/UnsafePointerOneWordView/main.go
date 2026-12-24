package main

import (
	"fmt"
	"unsafe"
)

// An unsafe.Pointer variable that holds a map, a channel or a pointer, read through its address as that type. A json library
// hands every such value on by the address of its word.

type rec struct {
	a int
	s string
}

type node struct {
	name string
	w    unsafe.Pointer
}

type table map[string]int

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func readMap(p unsafe.Pointer) map[string]int { return *(*map[string]int)(p) }
func readTable(p unsafe.Pointer) table        { return *(*table)(p) }
func readChan(p unsafe.Pointer) chan int      { return *(*chan int)(p) }
func readRec(p unsafe.Pointer) *rec           { return *(**rec)(p) }

func main() {
	m := map[string]int{"k": 3}
	c := make(chan int, 4)
	r := &rec{7, "seven"}

	mw := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	cw := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	rw := unsafe.Pointer(r)

	// The variable's own address, and the same address through a helper that hides it from the compiler.
	fmt.Println("map", readMap(unsafe.Pointer(&mw))["k"], readMap(noescape(unsafe.Pointer(&mw)))["k"])
	fmt.Println("table", readTable(unsafe.Pointer(&mw))["k"])
	fmt.Println("chan", cap(readChan(unsafe.Pointer(&cw))), cap(readChan(noescape(unsafe.Pointer(&cw)))))
	fmt.Println("pointer", readRec(unsafe.Pointer(&rw)).s, readRec(noescape(unsafe.Pointer(&rw))).s)

	// The value read is the one the program has, not a copy of it.
	readMap(unsafe.Pointer(&mw))["new"] = 9
	readRec(unsafe.Pointer(&rw)).a++
	readChan(unsafe.Pointer(&cw)) <- 5
	fmt.Println("shared", m["new"], r.a, <-c, readRec(unsafe.Pointer(&rw)) == r)

	// The variable as a field, and as an element of a slice.
	n := &node{"n", mw}
	fmt.Println("field map", readMap(unsafe.Pointer(&n.w))["k"])
	n.w = rw
	fmt.Println("field pointer", readRec(unsafe.Pointer(&n.w)).a)

	e := []unsafe.Pointer{rw, mw, cw}
	fmt.Println("elements", readRec(unsafe.Pointer(&e[0])).a, readMap(unsafe.Pointer(&e[1]))["k"], cap(readChan(unsafe.Pointer(&e[2]))))

	base := unsafe.Pointer(&e[0])
	fmt.Println("stepped", readMap(unsafe.Pointer(uintptr(base) + unsafe.Sizeof(base)))["k"])

	// Nil in the variable is nil of each type.
	var w unsafe.Pointer
	p := unsafe.Pointer(&w)
	fmt.Println("nil", readMap(p) == nil, readChan(p) == nil, readRec(p) == nil)

	// The variable set after the pointer to it was taken.
	w = mw
	fmt.Println("later", readMap(p)["k"])
	w = rw
	fmt.Println("later", readRec(p).s)
}
