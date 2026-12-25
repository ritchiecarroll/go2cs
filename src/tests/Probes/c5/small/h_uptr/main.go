package main

import (
	"fmt"
	"unsafe"
)

type sh struct {
	p    unsafe.Pointer
	l, c int
}

func set(dst, src unsafe.Pointer) { *(*sh)(dst) = *(*sh)(src) }

func main() {
	a := []int{1, 2, 3}
	b := []int{9, 8}
	set(unsafe.Pointer(&a), unsafe.Pointer(&b))
	fmt.Println(a, len(a))
}
