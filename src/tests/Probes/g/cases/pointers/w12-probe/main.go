package main

import (
	"fmt"
	"unsafe"
)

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
	w := (*words)(p)[:]
	w[3] = 0x0909
	fmt.Println(x, s[1], len(w), cap((*[8]byte)(p)[1:3:5]))

	f := (*[8]byte)(p)
	f[4] = 4
	fmt.Println(x[4], (*[8]byte)(p)[4])
}
