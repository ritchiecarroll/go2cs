package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func gsum[T any](a *[25]uint64, t T) uint64 {
	a[0]++
	return a[0]
}

func two[T, U any](a *[25]uint64, t T, u U) uint64 {
	a[2]++
	return a[2]
}

func main() {
	d := new(state)
	fmt.Println(gsum[string]((*[25]uint64)(unsafe.Pointer(&d.a)), "x"), d.a[0])
	fmt.Println(two[int, string]((*[25]uint64)(unsafe.Pointer(&d.a)), 1, "s"), d.a[16])
}
