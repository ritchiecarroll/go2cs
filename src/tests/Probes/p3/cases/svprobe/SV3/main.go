package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

var g *[25]uint64

func gm(a *[25]uint64) uint64 {
	a[0] += 5
	return a[0]
}

func main() {
	var m [25]uint64
	g = &m
	fmt.Println(gm(g), m[0])
	d := new(state)
	g = (*[25]uint64)(unsafe.Pointer(&d.a))
	fmt.Println(gm(g), d.a[0])
}
