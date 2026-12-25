package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	arr [4]int
	n   int
}

func main() {
	t := &T{n: 5}
	p := (*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))
	fmt.Println(*p)
	*p = 9
	fmt.Println(t.n)
}
