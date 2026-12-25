package main

import (
	"fmt"
	"q4f/lib"
	"reflect"
	"unsafe"
)

type P struct {
	T lib.T
	S string
}

var _ = reflect.TypeOf

func get() *lib.T { b := []uint32{5, 0x04030201}; return lib.From(unsafe.Pointer(&b[0])) }

func main() {
	t := get()
	p := P{T: *t, S: "x"}
	_ = p
	q := *t; s := q.A[:2]; s[1] = 8; fmt.Println(q.A); func() { s[0] = 1; fmt.Println(q.A[0]) }()
}
