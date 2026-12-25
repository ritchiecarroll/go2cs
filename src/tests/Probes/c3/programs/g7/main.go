package main

import (
	"fmt"
	"unsafe"
)

func main() {
	m := [2][2]int32{{1, 2}, {3, 4}}
	p := (*[4]int32)(unsafe.Pointer(&m))
	fmt.Println(p[0], p[1])
	fmt.Println(p[2])
}
