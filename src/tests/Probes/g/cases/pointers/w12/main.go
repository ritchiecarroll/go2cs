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

	(*[8]byte)(p)[5] = 5
	fmt.Println("index store:", x[5])
	fmt.Println("index load:", (*[8]byte)(p)[5])

	*(*[2]byte)(p) = [2]byte{1, 2}
	fmt.Println("deref store:", x[0], x[1])

	copy((*[8]byte)(p)[6:], []byte{6, 7})
	fmt.Println("copy into open slice:", x[6], x[7])

	o := (*[8]byte)(p)[:]
	o[2] = 3
	fmt.Println("open slice write:", x[2])

	w := (*words)(p)[:]
	w[1] = 0x0909
	fmt.Println("open slice of named array write:", x[2], x[3], len(w))

	f := (*[8]byte)(p)
	f[4] = 4
	fmt.Println("kept local write:", x[4])
}
