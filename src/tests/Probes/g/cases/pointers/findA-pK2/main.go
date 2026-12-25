package main

import (
	"fmt"
	"unsafe"
)

type key struct {
	a uint64
	b uint32
	c uint16
	d [2]byte
}

func hash(k *key) (h uint32) {
	for _, x := range unsafe.Slice((*byte)(unsafe.Pointer(k)), unsafe.Sizeof(*k)) {
		h = h*31 + uint32(x)
	}
	return h
}

func main() {
	k := key{1, 2, 3, [2]byte{4, 5}}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), unsafe.Sizeof(k))
	fmt.Println("read", b)
	b[15] = 9
	k.d[0] = 8
	fmt.Println("write", k, b[14:])
	fmt.Println("hash", hash(&k))
	ks := []key{k, {a: 7}}
	fmt.Println("slice", unsafe.Slice((*byte)(unsafe.Pointer(&ks[0])), 32)[14:18])
}
