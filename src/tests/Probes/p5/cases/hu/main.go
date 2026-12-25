package main

import (
	"fmt"
	"unsafe"
)

type H uintptr
type P *int
type two struct {
	p *int
	s string
}
type node struct {
	name  string
	p     *int
	u     uintptr
	h     H
	d     P
	m, m2 map[string]int
	c, c2 chan int
	f, f2 func() int
	i, i2 any
	s, s2 string
	b, b2 []int
	t, t2 two
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	f()
}

func main() {
	z := new(int)
	x := &node{p: z, u: 5, h: 6, d: z, m: map[string]int{"a": 1}, c: make(chan int, 1), f: func() int { return *z + 3 }, i: 7, s: "abc", b: []int{4, 5}, t: two{z, "t"}}
	_, _ = x.name, x.t2
	try("p", func() {
		q := unsafe.Pointer(&x.p)
		w := (*unsafe.Pointer)(q)
		fmt.Println("p", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.p)))
	})
	try("u", func() {
		q := unsafe.Pointer(&x.u)
		w := (*unsafe.Pointer)(q)
		fmt.Println("u", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.u)))
	})
	try("h", func() {
		q := unsafe.Pointer(&x.h)
		w := (*unsafe.Pointer)(q)
		fmt.Println("h", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.h)))
	})
	try("d", func() {
		q := unsafe.Pointer(&x.d)
		w := (*unsafe.Pointer)(q)
		fmt.Println("d", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.d)))
	})
	try("m", func() {
		q := unsafe.Pointer(&x.m)
		w := (*unsafe.Pointer)(q)
		fmt.Println("m", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.m)))
		q2 := unsafe.Pointer(&x.m2)
		w2 := (*unsafe.Pointer)(q2)
		*w2 = *w
		fmt.Println(x.m2["a"])
	})
	try("c", func() {
		q := unsafe.Pointer(&x.c)
		w := (*unsafe.Pointer)(q)
		fmt.Println("c", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.c)))
		q2 := unsafe.Pointer(&x.c2)
		w2 := (*unsafe.Pointer)(q2)
		*w2 = *w
		fmt.Println(cap(x.c2))
	})
	try("f", func() {
		q := unsafe.Pointer(&x.f)
		w := (*unsafe.Pointer)(q)
		fmt.Println("f", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.f)))
		q2 := unsafe.Pointer(&x.f2)
		w2 := (*unsafe.Pointer)(q2)
		*w2 = *w
		fmt.Println(x.f2 != nil)
	})
	try("i", func() {
		q := unsafe.Pointer(&x.i)
		w := (*unsafe.Pointer)(q)
		fmt.Println("i", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.i)))
	})
	try("s", func() {
		q := unsafe.Pointer(&x.s)
		w := (*unsafe.Pointer)(q)
		fmt.Println("s", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.s)))
	})
	try("b", func() {
		q := unsafe.Pointer(&x.b)
		w := (*unsafe.Pointer)(q)
		fmt.Println("b", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.b)))
	})
	try("t", func() {
		q := unsafe.Pointer(&x.t)
		w := (*unsafe.Pointer)(q)
		fmt.Println("t", *w == nil, *w == *(*unsafe.Pointer)(unsafe.Pointer(&x.t)))
	})
}
