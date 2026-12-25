package main

import "fmt"
import "unsafe"

func main() {
	b := []byte{1, 2, 3}
	s := unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b))
	s[0] = -1
	b[1] = 7
	fmt.Println(b, s)
	u := []int64{5}
	w := unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(u))), 1)
	w[0] = 6
	fmt.Println(u)
}
