package main

import (
	"fmt"
	"q4b/lib"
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
	var buf [4]byte; copy(buf[:], p.T.A[:]); copy(p.T.A[:], []byte{7}); fmt.Println(buf, p.T.A[0])
}
