package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var k [32]byte
	for i := range k {
		k[i] = byte(i)
	}
	v := (*[16]byte)(unsafe.Pointer(&k))
	fmt.Println(len(v[:]), *v)
	n := 0
	for range v {
		n++
	}
	fmt.Println(n)
	*v = [16]byte{}
	fmt.Println(k)
}
