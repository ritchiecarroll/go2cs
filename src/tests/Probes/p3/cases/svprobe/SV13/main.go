package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func last(a *[25]uint64) (int, uint64) {
	var i int
	var x uint64
	for i, x = range a {
		if x > 100 {
			break
		}
		a[i+1] += x + 60
	}
	return i, x
}

func funcs(a *[25]uint64) []func() uint64 {
	var fs []func() uint64
	for i, x := range a {
		if i < 3 {
			fs = append(fs, func() uint64 { return x + uint64(i) })
		}
		a[i]++
	}
	return fs
}

func run(tag string, a *[25]uint64) {
	a[0] = 1
	fmt.Println(last(a))
	for _, f := range funcs(a) {
		fmt.Println(tag, f())
	}
	fmt.Println(a[0], a[1], a[2], a[3])
}

func main() {
	var m [25]uint64
	run("plain", &m)
	d := new(state)
	run("view", (*[25]uint64)(unsafe.Pointer(&d.a)))
	fmt.Println(d.a[0], d.a[8], d.a[16])
}
