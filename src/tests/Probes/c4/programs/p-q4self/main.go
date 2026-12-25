package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	N int32
	A [4]byte
}

func From(p unsafe.Pointer) *T { return (*T)(p) }

type P struct {
	T T
	S string
}

func get() *T { b := []uint32{5, 0x04030201}; return From(unsafe.Pointer(&b[0])) }

func main() {
	t := get()
	p := P{T: *t, S: "x"}
	d := p.T.A
	var e [4]byte
	e = p.T.A
	func() { s := p.T.A[:2]; fmt.Println(s) }()
	fmt.Println(d, e, t.A)
}
