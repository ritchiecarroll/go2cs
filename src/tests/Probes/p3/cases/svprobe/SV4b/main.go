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

func (d *state) words() *[25]uint64 {
	return (*[25]uint64)(unsafe.Pointer(&d.a))
}

func main() {
	var m [25]uint64
	mix(&m)
	fmt.Println(m[1], m[24])
	d := new(state)
	mix(d.words())
	fmt.Println(d.a[8], d.a[16], d.a[192])
}
