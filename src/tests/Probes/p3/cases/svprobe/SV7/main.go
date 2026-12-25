package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func (d *state) two(a *[25]uint64, b *[25]uint64) uint64 {
	a[0]++
	b[0] += 2
	return a[0] + b[0]
}

func main() {
	var m, n [25]uint64
	d := new(state)
	fmt.Println((*state).two(d, &m, &n), d.two(&n, &m), m[0], n[0])
	fmt.Println((*state).two(d, (*[25]uint64)(unsafe.Pointer(&d.a)), &m), d.a[0], m[0])
}
