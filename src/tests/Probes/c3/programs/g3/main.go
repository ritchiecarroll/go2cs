package main

import (
	"fmt"
	"unsafe"
)

func main() {
	a := []int64{1, 2, 3, 4}
	p := (*int64)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	fmt.Println(p == &a[1], *p)
	s := "substring"
	fmt.Println(unsafe.StringData(s[3:]) == (*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(s)), 3)))
	end := unsafe.Pointer(&a[3])
	n := 0
	for q := unsafe.Pointer(&a[0]); q != end; q = unsafe.Add(q, 8) {
		n++
		if n > 10 {
			break
		}
	}
	fmt.Println(n)
	m := map[*int64]int{&a[2]: 5}
	fmt.Println(m[(*int64)(unsafe.Add(unsafe.Pointer(&a[0]), 16))])
}
