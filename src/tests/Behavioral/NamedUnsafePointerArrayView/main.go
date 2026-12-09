// Guards a pointer-to-array conversion whose operand is a NAMED unsafe.Pointer type (`type P unsafe.Pointer`), viewed
// through every array use: a slice with a high bound (also three-index and resliced), an open slice, an index, a
// store through the dereference, a copy into the view, and a kept local. The view doors admitted only the basic
// unsafe.Pointer, so the slice with a high bound fell to the old copying span, whose `(uintptr)` cast of the named
// wrapper did not compile (CS0030). Each write is read back through the original array, so a view that copied
// instead of aliasing would print a different line.
package main

import (
	"fmt"
	"unsafe"
)

// P is a defined type over unsafe.Pointer, as wrappers like `type Pointer unsafe.Pointer` are in ccgo and cgo output.
type P unsafe.Pointer

type words [4]uint16

func main() {
	var x [8]byte
	p := P(unsafe.Pointer(&x))

	s := (*[8]byte)(p)[:4]
	s[0] = 1
	(*[8]byte)(p)[2:6][1] = 3
	(*[8]byte)(p)[5] = 5
	*(*[2]byte)(p) = [2]byte{1, 2}
	copy((*[8]byte)(p)[6:], []byte{6, 7})
	fmt.Println("writes:", x, s[1])

	w := (*words)(p)[:]
	w[3] = 0x0909
	fmt.Println("named array:", x[6], x[7], len(w))

	three := (*[8]byte)(p)[1:3:5]
	three = append(three, 8)
	fmt.Println("three-index:", len(three), cap(three), x[3])

	f := (*[8]byte)(p)
	f[4] = 4
	fmt.Println("kept:", x[4], (*[8]byte)(p)[4])
}
