package main

import (
	"fmt"
	"unsafe"
)

func main() {
	s := []int{10, 20, 30, 40}
	w := (*[2]int)(s[1:])
	fmt.Println(*(*int)(unsafe.Pointer(w)))
}
