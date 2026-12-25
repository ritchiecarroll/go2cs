package main

import (
	"fmt"
	"ina2/lib"
)

func main() {
	var m lib.Mreq
	arr := [4]byte{1, 2, 3, 4}
	m.Addr = [4]byte{1, 2, 3, 4}
	fmt.Println(m.Addr == arr, m.Addr == m.Peer)
	switch m.Addr {
	case arr:
		fmt.Println("arr")
	}
}
