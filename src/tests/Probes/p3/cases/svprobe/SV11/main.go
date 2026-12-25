package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func star(a *[25]uint64) {
	(*a)[1] = 5
	(*a)[2] += (*a)[1]
	x := (*a)[2]
	n := len(*a) + cap(*a)
	for i := range *a {
		(*a)[i]++
		if i > 2 {
			break
		}
	}
	s := (*a)[3:5]
	s[0] = 77
	(*a)[6], (*a)[7] = (*a)[1], (*a)[2]
	fmt.Println(x, n, a[0], a[1], a[2], a[3], s, a[6], a[7])
}

func main() {
	var m [25]uint64
	star(&m)
	fmt.Println(m[0], m[3])
	d := new(state)
	star((*[25]uint64)(unsafe.Pointer(&d.a)))
	fmt.Println(d.a[0], d.a[8], d.a[24])
}
