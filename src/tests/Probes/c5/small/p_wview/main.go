package main

import "fmt"
import "unsafe"

func main() {
	a := []int32{1, 2, 3, 4}
	p := unsafe.Pointer(&a[0])
	q := (*int32)(unsafe.Add(p, 8))
	*q = 30
	fmt.Println(a, q == &a[2])
}
