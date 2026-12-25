package main

import (
	"fmt"
	"unsafe"
)

type sh struct {
	p    unsafe.Pointer
	l, c int
}

func main() {
	a := []int{1, 2, 3}
	b := []int{9, 8}
	h := (*sh)(unsafe.Pointer(&a))
	g := (*sh)(unsafe.Pointer(&b))
	*h = *g
	fmt.Println(a, len(a))
	h.l = 1
	fmt.Println(a, len(a))
}
