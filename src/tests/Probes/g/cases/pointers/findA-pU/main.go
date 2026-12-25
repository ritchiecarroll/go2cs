package main

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

type luid struct {
	Low  uint32
	High int32
}

type attr struct {
	Luid       luid
	Attributes uint32
}

func main() {
	b := make([]byte, 4+2*12)
	binary.LittleEndian.PutUint32(b, 2)
	b[4], b[8], b[12], b[16] = 1, 2, 3, 4
	n := binary.LittleEndian.Uint32(b)
	s := unsafe.Slice((*attr)(unsafe.Pointer(&b[4])), n)
	s[1].Attributes = 9
	fmt.Println(n, s, b[24:])
	data := []byte{'a', 0, 'b', 0}
	fmt.Println(unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), 2))
}
