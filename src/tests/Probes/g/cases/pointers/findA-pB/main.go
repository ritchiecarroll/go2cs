package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type node struct{ v int }

func main() {
	n := &node{42}
	u := make([]uintptr, 4)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u[1])), unsafe.Pointer(n))
	fmt.Println(u[1] != 0)
}
