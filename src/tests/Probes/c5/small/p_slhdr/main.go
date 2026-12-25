package main

import "fmt"
import (
	"reflect"
	"unsafe"
)

func main() {
	a := []int{1, 2, 3}
	h := (*reflect.SliceHeader)(unsafe.Pointer(&a))
	h.Len = 1
	fmt.Println(a, len(a))
}
