package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var h uintptr = 51
	p := *(*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println("back", *(*uintptr)(unsafe.Pointer(&p)))
}
