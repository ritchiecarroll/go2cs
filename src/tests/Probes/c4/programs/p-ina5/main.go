package main

import (
	"fmt"
	"ina5/lib"
)

func four() [4]byte { return [4]byte{4, 3, 2, 1} }
func main() {
	var m, o lib.Mreq
	m.Addr = four()
	o.Addr = m.Addr
	o.Addr, o.Peer = o.Peer, o.Addr
	fmt.Println(m.Addr[0], o.Peer[1])
	var d [4]byte
	d = m.Addr
	fmt.Println(d)
}
