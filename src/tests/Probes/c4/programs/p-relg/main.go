package main

import (
	"fmt"
	"relg/lib"
)

func main() {
	var m lib.Req
	m.Addr[1] = 2
	arr := [4]byte{0, 2}
	same := true
	var d [4]byte
	for i := range arr {
		same = same && m.Addr[i] == arr[i]
		d[i] = m.Addr[i]
	}
	fmt.Println(same, d)
}
