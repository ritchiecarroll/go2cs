package main

import (
	"fmt"
	"unsafe"
)

func main() {
	x := uint32(0x01020304)
	b := (*[4]byte)(unsafe.Pointer(&x))
	b[0] = 0xff
	fmt.Println(b[1], len(b))
	c := *b
	fmt.Println(c)
	fmt.Println(*b)
}
