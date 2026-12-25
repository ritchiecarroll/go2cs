package main

import (
	"fmt"
	"q4h/lib"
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
	func() { fmt.Println(q(p)) }()
}

func q(p P) byte { return p.T.A[2] }
