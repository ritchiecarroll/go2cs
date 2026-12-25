package main

import (
	"fmt"
	"unsafe"
)

type UP[T any] unsafe.Pointer
type VP[T any] unsafe.Pointer
type PP unsafe.Pointer
type PQ unsafe.Pointer
type UI[T any] uintptr
type PI uintptr

func main() {
	x := 5
	up := UP[int](unsafe.Pointer(&x))
	pp := PP(up)
	up2 := UP[int](pp)
	vp := VP[int](up2)
	pq := PQ(pp)
	fmt.Println(*(*int)(unsafe.Pointer(pp)), *(*int)(unsafe.Pointer(up2)), *(*int)(unsafe.Pointer(vp)), *(*int)(unsafe.Pointer(pq)))
	ui := UI[int](7)
	fmt.Println(PI(ui), UI[string](PI(8)), fmt.Sprintf("%T %T", PP(up), UP[int](pp)))
}
