package main

import (
	"fmt"
	"unsafe"
)

type offs struct {
	n int32
	A int64
	B int16
	C [3]byte
}

func main() {
	o := offs{1, 2, 3, [3]byte{4, 5, 6}}
	fmt.Println(unsafe.Offsetof(o.C), *(*int64)(unsafe.Add(unsafe.Pointer(&o), unsafe.Offsetof(o.A))), o.C)
	fmt.Printf("%v\n", o)
}
