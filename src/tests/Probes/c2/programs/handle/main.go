package main

import (
	"fmt"
	"unsafe"
)

type Handle uintptr

func main() {
	n := 5
	p := &n
	h := Handle(uintptr(unsafe.Pointer(p)))
	q := *(*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println(q == unsafe.Pointer(p), q == unsafe.Pointer(&h))
}
