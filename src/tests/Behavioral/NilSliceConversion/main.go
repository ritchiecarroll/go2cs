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

	// A slice of unsafe.Pointer converts nil as every other slice does.
	x := 7
	ps := []unsafe.Pointer{unsafe.Pointer(&x), nil}
	pc := append([]unsafe.Pointer(nil), ps...)
	fmt.Println(len(pc), pc[1] == nil, *(*int)(pc[0]))

	pn, pp := []unsafe.Pointer(nil), [][]unsafe.Pointer(nil)
	fmt.Println(len(pn), cap(pn), pn == nil, len(pp), pp == nil)
	fmt.Printf("%T %T %v\n", pn, pp, []unsafe.Pointer((nil)) == nil)

	pn = append(pn, nil, unsafe.Pointer(&x))
	fmt.Println(len(pn), pn[0] == nil, *(*int)(pn[1]))
}
