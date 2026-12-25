package main

import (
	"fmt"
	"unsafe"
)

func main() {
	n := 1
	s := []unsafe.Pointer{unsafe.Pointer(&n)}
	c := append([]unsafe.Pointer(nil), s...)
	d := []unsafe.Pointer(nil)
	fmt.Println(len(c), d == nil)
}
