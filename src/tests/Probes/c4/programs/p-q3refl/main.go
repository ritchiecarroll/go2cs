package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	N int32
	A [4]byte
}
type P struct {
	T T
	S string
}

func from(p unsafe.Pointer) *T { return (*T)(p) }
func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	fn()
}

func main() {
	b := []uint32{5, 0x04030201}
	t := from(unsafe.Pointer(&b[0]))
	fmt.Println(t.N, t.A, len(t.A), t.A[1])
	try("v", func() { fmt.Printf("%v\n", *t) })
	p := P{T: *t, S: "x"}
	try("sl", func() { s := p.T.A[:2]; s[0] = 9; fmt.Println(s, p.T.A) })
	try("cp", func() { var buf [4]byte; copy(buf[:], p.T.A[:]); fmt.Println(buf) })
	try("loc", func() { d := p.T.A; s := d[:2]; fmt.Println(s) })
}
