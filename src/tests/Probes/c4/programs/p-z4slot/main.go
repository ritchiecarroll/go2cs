package main

import (
	"fmt"
	"unsafe"
)

func main() {
	n := 1
	v := struct{ p, q *int }{}
	*(*unsafe.Pointer)(unsafe.Pointer(&v)) = unsafe.Pointer(&n)
	fmt.Println(v.p == &n)
}
