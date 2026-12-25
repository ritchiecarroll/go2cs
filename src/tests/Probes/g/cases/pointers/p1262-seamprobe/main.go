package main

import (
	"fmt"
	"unsafe"
)

type rec struct {
	Ino    uint64
	Reclen uint16
	Name   [16]int8
	Pad    [6]byte
}

func main() {
	var r rec
	data := make([]byte, unsafe.Sizeof(r))
	data[8] = 32
	data[10] = 'h'
	copy((*[unsafe.Sizeof(r)]byte)(unsafe.Pointer(&r))[:], data)
	out := make([]byte, 4)
	copy(out, unsafe.Slice((*byte)(unsafe.Pointer(&r)), 4))
	fmt.Println(r.Reclen, r.Name[0], out)
}
