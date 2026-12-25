package main

import (
	"fmt"
	"unsafe"
)

type st struct {
	a [32]byte
	n int
}

func nest(a *[2][2]uint64) {
	a[1][0] = 4
	a[0][1]++
	r := a[1]
	r[1] = 50
	fmt.Println(a[0], a[1], len(a[0]), r)
}

func main() {
	var m [2][2]uint64
	nest(&m)
	fmt.Println(m)
	d := new(st)
	nest((*[2][2]uint64)(unsafe.Pointer(&d.a)))
	fmt.Println(d.a[8], d.a[16])
}
