package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	n   int
	arr [4]int
}

type O struct {
	in T
	s  string
}

// The elements of an array stay where they are through every whole store, so a pointer to one, and a map key made of it,
// name the same place after it.
func mk(v int) T { return T{v, [4]int{v, v, v, v}} }

func stores() {
	x := mk(1)
	p := &x.arr[1]
	u := unsafe.Pointer(&x.arr)
	x = mk(2)
	fmt.Println("var", *p, p == &x.arr[1], u == unsafe.Pointer(&x.arr), *(*[4]int)(u))

	h := &T{}
	p = &h.arr[1]
	*h = mk(3)
	fmt.Println("deref", *p, p == &h.arr[1])

	st := make([]T, 2)
	p = &st[1].arr[1]
	st[1] = mk(4)
	fmt.Println("elem", *p, p == &st[1].arr[1])
	copy(st, []T{mk(5), mk(6)})
	fmt.Println("copy", *p, p == &st[1].arr[1])
	st = append(st[:1], mk(7))
	fmt.Println("append", *p, p == &st[1].arr[1])
	clear(st)
	fmt.Println("clear", *p, p == &st[1].arr[1])

	var o O
	p = &o.in.arr[1]
	o.in = mk(8)
	fmt.Println("nested", *p, p == &o.in.arr[1])
	o = O{in: mk(9)}
	fmt.Println("outer", *p, p == &o.in.arr[1])
	y := O{in: mk(10)}
	o, y = y, o
	fmt.Println("swap", *p, p == &o.in.arr[1])

	xs := make([][3]int, 2)
	p = &xs[1][1]
	xs[1] = [3]int{1, 11, 1}
	fmt.Println("row", *p, p == &xs[1][1])
	copy(xs, [][3]int{{1, 2, 3}, {4, 12, 6}})
	fmt.Println("rows", *p, p == &xs[1][1])
	for i := range xs {
		xs[i] = [3]int{0, 13, 0}
	}
	fmt.Println("loop", *p, p == &xs[1][1])

	ch := make(chan T, 1)
	ch <- mk(14)
	p = &x.arr[1]
	x = <-ch
	fmt.Println("chan", *p, p == &x.arr[1])
	var z T
	p = &z.arr[1]
	z, _ = mk(15), 0
	fmt.Println("tuple", *p, p == &z.arr[1])
	func(q *T) { *q = *h }(&z)
	fmt.Println("param", *p, p == &z.arr[1])
	z.arr = [4]int{1, 16, 1, 1}
	fmt.Println("array", *p, p == &z.arr[1])
}
