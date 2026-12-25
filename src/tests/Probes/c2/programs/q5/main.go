package main

import (
	"fmt"
	"unsafe"
)

type P unsafe.Pointer

type H uintptr

func round(p P) P { return P(uintptr(p)) }

func main() {
	x := 7
	p := P(&x)
	u := uintptr(p)
	fmt.Println(u != 0, *(*int)(p), P(u) == p, round(p) == p, unsafe.Pointer(p) == unsafe.Pointer(&x))
	var z P
	fmt.Println(z == nil, uintptr(z), H(uintptr(p)) == H(u), P(uintptr(0)) == nil)
	q := (*int)(unsafe.Pointer(p))
	*q = 8
	fmt.Println(x)
	fmt.Println(direct(&x))
	fmt.Println(words(&x))
	h := holder{p: p}
	a, b, d := h.flip()
	fmt.Println(a == u, b == p, d == H(u), off(p, 8) != p, cmp(p, off(p, 8)), uintptr(P(nil)))
	arr := [2]int64{1, 2}
	fmt.Println(*(*int64)(off(P(&arr[0]), 8)))
}
