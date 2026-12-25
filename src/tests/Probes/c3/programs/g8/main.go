package main

import (
	"fmt"
	"unsafe"
)

func main() {
	m := [2][2]int32{{1, 2}, {3, 4}}
	s := unsafe.Slice(&m[0][0], 4)
	fmt.Println(s)
	q := (*int32)(unsafe.Add(unsafe.Pointer(&m[0][0]), 8))
	fmt.Println(*q)
}
