// Arrays of named arrays, and a named array of arrays.
package main

import (
	"fmt"
	"unsafe"
)

type macs struct {
	N    uint16
	Macs [2]mac
}

func nested() {
	b := make([]byte, 14)
	for i := range b {
		b[i] = byte(i)
	}
	t := (*macs)(unsafe.Pointer(&b[0]))
	fmt.Println(t.N, t.Macs[1][2], len(t.Macs), t.Macs[1])
	fmt.Println(t.Macs)
	fmt.Println(t.Macs[0].String())
	for _, m := range t.Macs {
		fmt.Println(m[1])
	}
	fmt.Printf("%v\n", *t)
	c := []byte{1, 0, 0, 0, 5, 6, 7, 8}
	u := (*grids)(unsafe.Pointer(&c[0]))
	fmt.Println(u.N, u.G[1][0], len(u.G))
	fmt.Println(u.G)
	fmt.Println(u.G.String())
	fmt.Printf("%v\n", *u)
}

type grid [2][2]byte

func (g grid) String() string { return fmt.Sprint(g[0][0], "/", g[1][1]) }

type grids struct {
	N uint32
	G grid
}
