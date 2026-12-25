package main

import (
	"fmt"
	"slices"
	"unsafe"
)

func addr(q *unsafe.Pointer) bool { return *q != nil }

func has(seen []unsafe.Pointer, p unsafe.Pointer) bool {
	if slices.Contains(seen, p) {
		return addr(&p)
	}
	return false
}

func main() {
	a, b := 1, 2
	seen := []unsafe.Pointer{unsafe.Pointer(&a)}
	fmt.Println(has(seen, unsafe.Pointer(&a)), has(seen, unsafe.Pointer(&b)))
}
