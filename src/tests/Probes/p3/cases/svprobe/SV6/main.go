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
	var m [25]uint64
	fmt.Println(gsum(&m, 1), gsum[string](&m, "x"), two[int, string](&m, 1, "s"), two(&m, 1, 2))
	d := new(state)
	fmt.Println(gsum((*[25]uint64)(unsafe.Pointer(&d.a)), 1), d.a[0])
	fmt.Println(gsum[string]((*[25]uint64)(unsafe.Pointer(&d.a)), "x"), d.a[0])
	fmt.Println(two((*[25]uint64)(unsafe.Pointer(&d.a)), 1, "s"), d.a[16])
	fmt.Println(two[int, string]((*[25]uint64)(unsafe.Pointer(&d.a)), 1, "s"), d.a[16])
}
