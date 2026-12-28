package main

import (
	"fmt"
	"unsafe"
)

type S2 struct{ F0 [8]uint8 }
type A3 [5]S2
type S1 struct {
	F0 float64
	F1 [2]int64
	F2 A3
	F3 [4]uint32
}

func main() {
	x := new(S1)
	fmt.Println("from the struct", uintptr(unsafe.Pointer(&x.F2))-uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(&x.F2[0]))-uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(&x.F2[0].F0))-uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(&x.F2[2].F0[1]))-uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(&x.F1))-uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(&x.F1[1]))-uintptr(unsafe.Pointer(x)))
	fmt.Println("from F2", uintptr(unsafe.Pointer(&x.F2[0]))-uintptr(unsafe.Pointer(&x.F2)), uintptr(unsafe.Pointer(&x.F2[0].F0))-uintptr(unsafe.Pointer(&x.F2)), uintptr(unsafe.Pointer(&x.F2[2].F0[1]))-uintptr(unsafe.Pointer(&x.F2)), uintptr(unsafe.Pointer(&x.F2[4]))-uintptr(unsafe.Pointer(&x.F2)))
	fmt.Println("between", uintptr(unsafe.Pointer(&x.F2[4].F0[7]))-uintptr(unsafe.Pointer(&x.F2[0])), uintptr(unsafe.Pointer(&x.F2[4].F0))-uintptr(unsafe.Pointer(&x.F2[1].F0)))
}
