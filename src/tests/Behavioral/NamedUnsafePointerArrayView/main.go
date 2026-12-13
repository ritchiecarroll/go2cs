// Guards a pointer-to-array conversion whose operand is a NAMED unsafe.Pointer type (`type P unsafe.Pointer`), viewed
// through every array use: a slice with a high bound (also three-index and resliced), an open slice, an index, a
// store through the dereference, a copy into the view, and a kept local. The view doors admitted only the basic
// unsafe.Pointer, so the slice with a high bound fell to the old copying span, whose `(uintptr)` cast of the named
// wrapper did not compile (CS0030). Each write is read back through the original array, so a view that copied
// instead of aliasing would print a different line.
//
// Two operands that are NOT unsafe.Pointer share the conversion's shape and must keep ordinary Go meaning: a slice,
// `(*[8]byte)(b)[2:6]` (Go 1.17's slice-to-array-pointer conversion, which aliases b), and a defined pointer type,
// `type BP *[8]byte`, whose view took the copying span too and lost its write (and its capacity). A defined pointer to
// a NAMED array, `type BPA *A8`, lost its write the same way, and its open slice did not compile (CS0030).
package main

import (
	"fmt"
	"unsafe"
)

// P is a defined type over unsafe.Pointer, as wrappers like `type Pointer unsafe.Pointer` are in ccgo and cgo output.
type P unsafe.Pointer

type words [4]uint16

// BP is a defined pointer type over an array, converted back to the unnamed pointer before it is sliced.
type BP *[8]byte

type A8 [8]byte

// BPA is a defined pointer type over a named array, converted back to the unnamed pointer before it is sliced.
type BPA *A8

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

	b := make([]byte, 8)
	(*[8]byte)(b)[2:6][0] = 99
	v := (*[8]byte)(b)[:4]
	v[1] = 7
	fmt.Println("slice operand:", b[1], b[2], len(v), cap(v))

	var y [8]byte
	var bp BP = &y
	q := (*[8]byte)(bp)[1:3:6]
	q[1] = 8
	fmt.Println("defined pointer:", y[2], len(q), cap(q))

	var z A8
	var bpa BPA = &z
	r := (*A8)(bpa)[1:4]
	r[1] = 2
	o := (*A8)(bpa)[:]
	o[3] = 4
	fmt.Println("bpa:", z[2], len(r), cap(r))
	fmt.Println("bpa open:", z[3], len(o), cap(o))
}
