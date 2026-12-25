package main

import (
	"fmt"
	"q4g/lib"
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
	var d [4]byte; d = p.T.A; e := t.A; fmt.Println(d, e)
}
