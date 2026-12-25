package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type H uintptr
type P *int
type two struct {
	p *int
	s string
}
type node struct {
	l   int64
	fl  float64
	arr [2]uintptr
	pa  [2]*int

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
	x := &node{p: z, u: 5, h: 6, d: z, m: map[string]int{"a": 1}, c: make(chan int, 1), i: 7, s: "abc", b: []int{4, 5}, t: two{z, "t"}, l: 9, fl: 1}
	_, _, _ = x.name, x.t2, x.f
	try("i", func() {
		q := unsafe.Pointer(&x.i)
		w := (*unsafe.Pointer)(q)
		fmt.Println("i", *w == nil)
		*w = nil
		fmt.Println(x.i == nil)
		atomic.StorePointer(w, nil)
	})
	try("s", func() {
		q := unsafe.Pointer(&x.s)
		w := (*unsafe.Pointer)(q)
		fmt.Println("s", *w == nil)
		*w = nil
		fmt.Println(len(x.s))
		atomic.StorePointer(w, nil)
	})
	try("b", func() {
		q := unsafe.Pointer(&x.b)
		w := (*unsafe.Pointer)(q)
		fmt.Println("b", *w == nil)
		*w = nil
		fmt.Println(x.b == nil)
		atomic.StorePointer(w, nil)
	})
	try("t", func() {
		q := unsafe.Pointer(&x.t)
		w := (*unsafe.Pointer)(q)
		fmt.Println("t", *w == nil)
		*w = nil
		fmt.Println(x.t.p == nil)
		atomic.StorePointer(w, nil)
	})
	try("l", func() {
		q := unsafe.Pointer(&x.l)
		w := (*unsafe.Pointer)(q)
		fmt.Println("l", *w == nil)
		*w = nil
		fmt.Println(x.l)
		atomic.StorePointer(w, nil)
	})
	try("fl", func() {
		q := unsafe.Pointer(&x.fl)
		w := (*unsafe.Pointer)(q)
		fmt.Println("fl", *w == nil)
		*w = nil
		fmt.Println(x.fl)
		atomic.StorePointer(w, nil)
	})
	try("arr", func() {
		q := unsafe.Pointer(&x.arr)
		w := (*unsafe.Pointer)(q)
		fmt.Println("arr", *w == nil)
		*w = nil
		fmt.Println(x.arr[0])
		atomic.StorePointer(w, nil)
	})
	try("pa", func() {
		q := unsafe.Pointer(&x.pa)
		w := (*unsafe.Pointer)(q)
		fmt.Println("pa", *w == nil)
		*w = nil
		fmt.Println(x.pa[0] == nil)
		atomic.StorePointer(w, nil)
	})
	try("d", func() {
		q := unsafe.Pointer(&x.d)
		w := (*unsafe.Pointer)(q)
		fmt.Println("d", *w == nil)
		*w = nil
		fmt.Println(x.d == nil)
		atomic.StorePointer(w, nil)
	})
}
