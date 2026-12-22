package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// The two arms of the pointer-word read `*(*unsafe.Pointer)(unsafe.Pointer(&x))`:
//
//   - a uintptr source's word IS the number, and must round-trip exactly;
//   - a channel's or a map's word is nil for a nil one, and one and the same non-nil word for a live one, whichever
//     variable holds it.
//
// The un-fixed emission punned the source's first reference-sized bits into an
// unsafe.Pointer REFERENCE: junk dispatch on a quiet heap, an AccessViolationException
// when the bits landed unmapped (the asynctimerchan=2 witness, 2026-08-24).
func main() {
	u := uintptr(0xC0FFEE)
	q := *(*unsafe.Pointer)(unsafe.Pointer(&u))
	fmt.Println("uintptr word round-trips:", uintptr(q) == 0xC0FFEE)

	c := make(chan int, 1)
	p := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	fmt.Println("live channel word is non-nil:", p != nil)

	// The word is STABLE for the same storage: two reads agree.
	p2 := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	fmt.Println("re-read agrees:", uintptr(p) == uintptr(p2))

	c2, other := c, make(chan int, 1)
	fmt.Println("one channel, one word:", p == *(*unsafe.Pointer)(unsafe.Pointer(&c2)), p == *(*unsafe.Pointer)(unsafe.Pointer(&other)))

	type named map[string]int
	m := map[string]int{"a": 1}
	m2 := m
	var n named
	var e = named{}
	var nc <-chan int
	mp := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	fmt.Println("map words:", mp == nil, mp == *(*unsafe.Pointer)(unsafe.Pointer(&m2)), reflect.ValueOf(m).UnsafePointer() == mp, reflect.ValueOf(c).UnsafePointer() == p)
	fmt.Println("nil words:", *(*unsafe.Pointer)(unsafe.Pointer(&n)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&e)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&nc)) == nil)
	n = e
	fmt.Println("assigned:", *(*unsafe.Pointer)(unsafe.Pointer(&n)) == *(*unsafe.Pointer)(unsafe.Pointer(&e)))
	(*(*map[string]int)(unsafe.Pointer(&n)))["b"] = 2
	fmt.Println("written through:", n["b"], len(e))
}
