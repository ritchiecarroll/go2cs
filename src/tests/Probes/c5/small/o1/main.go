package main

import (
	"fmt"
	"slices"
	"unsafe"
)

func main() {
	a, b := 1, 2
	seen := []unsafe.Pointer{unsafe.Pointer(&a)}
	fmt.Println(slices.Contains(seen, unsafe.Pointer(&a)), slices.Contains(seen, unsafe.Pointer(&b)), slices.Index(seen, unsafe.Pointer(&a)))
	us := []uintptr{1, 2}
	fmt.Println(slices.Contains(us, 2))
}
