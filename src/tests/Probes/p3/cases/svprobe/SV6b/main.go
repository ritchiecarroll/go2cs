package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

type G[T any] struct{ t T }

func (g *G[T]) m(a *[25]uint64) uint64 {
	a[1]++
	return a[1]
}

func main() {
	var m [25]uint64
	g := &G[int]{}
	fmt.Println(g.m(&m), m[1])
	d := new(state)
	fmt.Println(g.m((*[25]uint64)(unsafe.Pointer(&d.a))), d.a[8])
}
