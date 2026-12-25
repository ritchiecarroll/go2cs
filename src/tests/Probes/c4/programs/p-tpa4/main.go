package main

import (
	"fmt"
	"unsafe"
)

type s struct {
	n int
	a [4]int
	b [4]int
}

func sum(p *[4]int) int {
	t := 0
	for _, v := range p {
		t += v
	}
	p[0]++
	return t
}

type box struct{ v *[4]int }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

type w struct{ a, b, c, d int }
type A2 [2]int
type pp struct{ A, B int }

func main() {
	x := &w{1, 2, 3, 4}
	var v *[4]int
	func() { v = (*[4]int)(unsafe.Pointer(&x.a)) }()
	try("closure", func() any { return sum(v) })
	b := box{(*[4]int)(unsafe.Pointer(&x.a))}
	try("field", func() any { return sum(b.v) })
	g := sum
	try("func value", func() any { return g((*[4]int)(unsafe.Pointer(&x.a))) })
	p := &pp{1, 2}
	try("named expr", func() any { return (*A2)(unsafe.Pointer(&p.A))[1] })
	try("named var", func() any { q := (*A2)(unsafe.Pointer(&p.A)); return q[1] })
}
