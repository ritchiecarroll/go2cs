package main

import (
	"fmt"
	"unsafe"
)

func main() {
	b := make([]byte, 16)
	u := unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), 2)
	u[1] = 5
	fmt.Println(b)
	f := []float32{1, 2, 3}
	w := unsafe.Slice((*uint32)(unsafe.Pointer(&f[0])), len(f))
	w[2] = 0x40000000
	fmt.Println(f)
	i := []int32{1, 2, 3, 4}
	by := unsafe.Slice((*byte)(unsafe.Pointer(&i[1])), 8)
	by[4] = 9
	i[1] = 0x0102
	fmt.Println(i, by)
	var arr [4]uint16
	x := unsafe.Slice((*uint64)(unsafe.Pointer(&arr)), 1)
	x[0] = 0x0001000200030004
	fmt.Println(arr)
	type hdr struct { A, B uint16; C uint32 }
	hb := []byte{1, 0, 2, 0, 3, 0, 0, 0}
	h := (*hdr)(unsafe.Pointer(&hb[0]))
	h.C = 7
	fmt.Println(*h, hb)
	q := *(*[]uint32)(unsafe.Pointer(&i))
	q[0] = 77
	fmt.Println(i[0])
}
