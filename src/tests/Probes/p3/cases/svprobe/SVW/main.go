package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func (d *state) words() *[25]uint64 { return (*[25]uint64)(unsafe.Pointer(&d.a)) }

func mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

func only(a *[25]uint64) {
	a[3] += 5
}

func direct(a *[25]uint64) {
	a[1] = 7
}

func bump(p *uint64) { *p += 3 }

func addr(a *[25]uint64) {
	bump(&a[2])
}

func main() {
	d := new(state)
	v := d.words()
	mix(v)
	only(v)
	fmt.Println(d.a[24])
	fmt.Println(d.a[8], d.a[16])
	w := (*[25]uint64)(unsafe.Pointer(&d.a))
	mix(w)
	fmt.Println(d.a[8], d.a[16])
	direct(w)
	addr(w)
	fmt.Println(d.a[8], d.a[16], w[1], w[2])
}
