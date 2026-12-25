package main

import (
	"fmt"
	"q4e/lib"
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
	fmt.Println(t.A, len(t.A), t.A[1]); for i, x := range t.A { fmt.Print(i, x, " ") }; fmt.Printf("%v\n", *t)
}
