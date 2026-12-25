package main

import (
	"fmt"
	"unsafe"
)

type pair struct{ x, y uint32 }

type st struct {
	a [32]byte
	n int
}

func ps(a *[4]pair) {
	a[1].x = 5
	a[2].y += 3
	p := &a[3]
	p.x = 9
	e := a[1]
	e.x = 100
	for i, e := range a {
		fmt.Println(i, e.x, e.y)
	}
}

func main() {
	var m [4]pair
	ps(&m)
	fmt.Println(m[1], m[3])
	d := new(st)
	ps((*[4]pair)(unsafe.Pointer(&d.a)))
	fmt.Println(d.a[8], d.a[20], d.a[24])
}
