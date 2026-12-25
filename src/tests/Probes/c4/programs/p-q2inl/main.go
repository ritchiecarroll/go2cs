package main

import (
	"fmt"
	"q2inl/lib"
)

func main() {
	var m lib.Req
	arr := [4]byte{1, 2, 3, 4}
	m.Addr = arr
	fmt.Println(m.Addr == arr, len(lib.Raw(&m)))
}
