package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

func chain(d *state) {
	a := (*[25]uint64)(unsafe.Pointer(&d.a))
	b := a
	var c *[25]uint64
	c = b
	mix(c)
}

func cp(a *[25]uint64) uint64 {
	c := a
	c[1] = 7
	var e *[25]uint64
	e = c
	e[2] = 8
	return c[1] + e[2] + a[1]
}

func main() {
	var m [25]uint64
	fmt.Println(cp(&m), m[1], m[2])
	d := new(state)
	chain(d)
	fmt.Println(d.a[8], d.a[16], d.a[192])
	fmt.Println(cp((*[25]uint64)(unsafe.Pointer(&d.a))), d.a[8], d.a[16])
}
