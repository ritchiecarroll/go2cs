package main

import "fmt"
import (
	"reflect"
	"unsafe"
)

type sh struct {
	p    unsafe.Pointer
	l, c int
}

func set(dst, src unsafe.Pointer) { *(*sh)(dst) = *(*sh)(src) }
func main() {
	a := []int{1, 2, 3}
	b := []int{9, 8}
	set(unsafe.Pointer(&a), unsafe.Pointer(&b))
	fmt.Println(a)
	h := (*reflect.SliceHeader)(unsafe.Pointer(&a))
	h.Len = 1
	fmt.Println(a, len(a))
}
