package main

import (
	"fmt"
	"unsafe"
)

func set(p unsafe.Pointer, v unsafe.Pointer) { *(*unsafe.Pointer)(p) = v }

func main() {
	m := map[string]int{"a": 1}
	var out map[string]int
	set(unsafe.Pointer(&out), *(*unsafe.Pointer)(unsafe.Pointer(&m)))
	fmt.Println(out)
	set(unsafe.Pointer(&out), nil)
	fmt.Println(out == nil)
}
