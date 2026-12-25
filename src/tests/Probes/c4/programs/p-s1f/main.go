package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type P struct{ A, B int }
type A2 [2]int

func E[T error](x T) string { return x.Error() }

func main() {
	p := &P{1, 2}
	v := (*A2)(unsafe.Pointer(&p.A))
	v[1] = 7
	c := *v
	fmt.Println(p.B, c, len(v))
	fmt.Println(E(syscall.ENOENT))
}
