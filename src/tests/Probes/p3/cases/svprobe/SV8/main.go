package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func raw(a *[25]uint64) byte {
	a[1] = 0x0807060504030201
	b := (*[200]byte)(unsafe.Pointer(a))
	return b[9]
}

func aligned(a *[25]uint64) bool {
	return uintptr(unsafe.Pointer(a))%8 == 0
}

func main() {
	var m [25]uint64
	fmt.Println(aligned(&m))
	fmt.Println(raw(&m))
	d := new(state)
	fmt.Println(aligned((*[25]uint64)(unsafe.Pointer(&d.a))))
	fmt.Println(raw((*[25]uint64)(unsafe.Pointer(&d.a))), d.a[9])
}
