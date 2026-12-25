package main

import "fmt"
import "unsafe"

func main() {
	a := [4]byte{1, 2, 3, 4}
	s := unsafe.Slice((*byte)(unsafe.Pointer(&a)), len(a))
	s[0] = 9
	fmt.Println(a)
	n := [2]uint32{1, 2}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&n)), 8)
	b[4] = 7
	fmt.Println(n)
}
