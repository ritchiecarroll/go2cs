package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	a := []int{1, 2, 3}
	b := []int{9, 8}
	h := (*reflect.SliceHeader)(unsafe.Pointer(&a))
	g := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	*h = *g
	fmt.Println(a, len(a))
	h.Len = 1
	fmt.Println(a, len(a))
}
