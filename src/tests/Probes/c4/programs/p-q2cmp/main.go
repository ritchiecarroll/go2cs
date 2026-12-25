package main

import (
	"fmt"
	"q2cmp/lib"
)

func main() {
	var m lib.Req
	arr := [4]byte{1, 2, 3, 4}
	d := m.Addr; _ = d
	fmt.Println(m.Addr == arr, len(lib.Raw(&m)))
}
