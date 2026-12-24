package main

import (
	"fmt"
	"unsafe"
)

// Exercises []T(nil) conversions: Go converts a nil source to a nil slice, never a
// fault. The append([]T(nil), src...) form is the stdlib's copy idiom (strings, sort).
func main() {
	s := append([]string(nil), "x", "y")
	fmt.Println(len(s), cap(s), s == nil)

	var b []byte
	c := append([]byte(nil), b...)
	fmt.Println(len(c), cap(c), c == nil)

	n := []int(nil)
	fmt.Println(len(n), cap(n), n == nil)

	var zs []string
	t := zs[0:0]
	fmt.Println(len(t), cap(t), t == nil)

	// An element type whose name has unsafe.Pointer in it took the pointer's nil.
	ps := append([]unsafe.Pointer(nil), unsafe.Pointer(&n), nil)
	fmt.Println(len(ps), ps[1] == nil, []unsafe.Pointer(nil) == nil, [][]unsafe.Pointer(nil) == nil)

	ms := append([]map[string]unsafe.Pointer(nil), nil)
	fmt.Println(len(ms), ms[0] == nil, unsafe.Pointer(nil) == nil, (*unsafe.Pointer)(nil) == nil)
}
