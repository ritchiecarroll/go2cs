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

func mix2(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*7 + uint64(i)
	}
}

func main() {
	d := new(state)
	var a = (*[25]uint64)(unsafe.Pointer(&d.a))
	mix(a)
	var b *[25]uint64 = a
	mix2(b)
	fmt.Println(d.a[8], d.a[16], d.a[192])
}
