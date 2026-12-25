package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func d1(a *[25]uint64) { a[0] += 1 }

func run(d *state) {
	defer d1((*[25]uint64)(unsafe.Pointer(&d.a)))
}

func main() {
	d := new(state)
	run(d)
	var m [25]uint64
	func() { defer d1(&m) }()
	fmt.Println(d.a[0], m[0])
}
