package main

import (
	"fmt"
	"q3b/lib"
	"reflect"
	"unsafe"
)

type P struct {
	T lib.T
	S string
}

func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	fn()
}

func main() {
	b := []uint32{5, 0x04030201}
	t := lib.From(unsafe.Pointer(&b[0]))
	fmt.Println(t.N, t.A, len(t.A), t.A[1])
	for i, x := range t.A { fmt.Print(i, x, " ") }
	try("v", func() { fmt.Printf("%v\n", *t) })
	try("f", func() { fmt.Println(reflect.ValueOf(*t).Field(1).Len()) })
	p := P{T: *t, S: "x"}
	try("sl", func() { s := p.T.A[:2]; s[0] = 9; fmt.Println(s, p.T.A) })
	try("cp", func() { var buf [4]byte; copy(buf[:], p.T.A[:]); fmt.Println(buf) })
	try("loc", func() { d := p.T.A; s := d[:2]; fmt.Println(s) })
	try("own", func() { q := *t; s := q.A[:2]; s[1] = 8; fmt.Println(q.A) })
}
