package main

import (
	"fmt"
	"unsafe"
)

type A[T any] struct{ V T }
type B[T any] struct{ V T }
type PP unsafe.Pointer
type PQ unsafe.Pointer

func main() {
	fmt.Println(A[int](B[int]{4}))
	n := 3
	pp := PP(unsafe.Pointer(&n))
	fmt.Println(*(*int)(unsafe.Pointer(PQ(pp))))
}
