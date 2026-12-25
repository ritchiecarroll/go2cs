package main

import (
	"fmt"
	"unsafe"
)

type st struct {
	arr [4]int
	n   int
}

func main() {
	x := st{}
	xs := make([][3]int, 2)
	fmt.Println("known", unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0]), unsafe.Add(unsafe.Pointer(&x.arr), 8) == unsafe.Pointer(&x.arr[1]),
		unsafe.Pointer(&xs[0]) == unsafe.Pointer(&xs[0][0]), unsafe.Pointer(&x) == unsafe.Pointer(&x.arr[0]),
		unsafe.Pointer((*[4]int)(x.arr[:])) == unsafe.Pointer(&x.arr))
	fmt.Println("typed", (*[4]int)(x.arr[:]) == &x.arr, (*int)(unsafe.Add(unsafe.Pointer(&x.arr), 8)) == &x.arr[1],
		(*int)(unsafe.Pointer(&xs[0])) == &xs[0][0], (*int)(unsafe.Pointer(&x)) == &x.arr[0], unsafe.Pointer(&x) == unsafe.Pointer(&x.arr))
}
