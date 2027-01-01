package main

import (
	"fmt"
	"unsafe"
)

type M struct {
	d D
	n int
}

func (d *D) all() []int { return d[:] }

func sliceOf(p *[4]int) []int { return p[:] }

func sliceOfStar(p *[4]int) []int { return (&*p)[1:3] }

func addressOf(p *[4]int) []int { s := (*p)[:]; return s }

func typed[P *[4]int](p P) []int { return p[:] }

func pointers() {
	t := &T{n: 7}
	p := &t.arr
	s := p[:]
	fmt.Println("variable", first(s) == t, first(s).n)
	t = &T{n: 7}
	fmt.Println("parameter", first(sliceOf(&t.arr)) == t, first(sliceOf(&t.arr)).n)
	t = &T{n: 7}
	s = sliceOfStar(&t.arr)
	fmt.Println("star", (*T)(unsafe.Add(unsafe.Pointer(&s[0]), -8)) == t)
	t = &T{n: 7}
	fmt.Println("address", first(addressOf(&t.arr)) == t, first(addressOf(&t.arr)).n)
	x := &M{n: 8}
	fmt.Println("method", (*M)(unsafe.Pointer(&x.d.all()[0])) == x, (*M)(unsafe.Pointer(&x.d.all()[0])).n)
	t = &T{n: 7}
	fmt.Println("typed", first(typed(&t.arr)) == t)
	t = &T{n: 7}
	q := &t.arr
	r := (*q)[:]
	fmt.Println("dereferenced", first(r) == t)
	ps := []*[4]int{&(&T{n: 9}).arr}
	fmt.Println("element", first(ps[0][:]).n)
	for i := range p[:] {
		fmt.Print(i)
	}
	fmt.Println()
	nilPointer()
	pointerTypes()
	typeParameters()
	literals()
}

func nilPointer() {
	defer func() { fmt.Println("nil", recover()) }()
	var p *[4]int
	fmt.Println(len(p[:]))
}

type P *[4]int

func (x *M) rest() []int { return x.d.all()[1:] }

func pointerTypes() {
	t := &T{n: 11}
	var p P = &t.arr
	fmt.Println("defined pointer", first(p[:]).n)
	t = &T{n: 21}
	r := (*[4]int)(unsafe.Pointer(t))
	fmt.Println("converted, kept", first(r[:]).n)
	t = &T{n: 22}
	fmt.Println("converted", first((*[4]int)(unsafe.Pointer(t))[:]).n)
	t = &T{n: 24}
	fmt.Println("converted from an element", first((*[2]int)(unsafe.Pointer(&t.arr[0]))[:]).n)
	t = &T{n: 23}
	fmt.Println("converted to its own type", first((*[4]int)(unsafe.Pointer(&t.arr))[:2]).n)
	a := [4]int{1, 2}
	fmt.Println("alone", len(sliceOf(&a)), sliceOf(&a)[1])
	x := &M{n: 12}
	s := x.rest()
	fmt.Println("rest", (*M)(unsafe.Add(unsafe.Pointer(&s[0]), -8)).n)
}

func every[E any](p *[4]E) []E { return p[:] }

func tilde[Q ~*[4]E, E any](q Q) []E { return q[:3] }

func temp() *T { return &T{n: 15} }

func typeParameters() {
	t := &T{n: 13}
	fmt.Println("every", first(every(&t.arr)).n)
	t = &T{n: 14}
	fmt.Println("tilde", first(tilde[P](&t.arr)).n, first(tilde(&t.arr)).n)
	p := &temp().arr
	fmt.Println("temp", first(p[:]).n)
	p = &(&T{n: 16}).arr
	fmt.Println("literal", first(p[:]).n)
}

func literals() {
	v := T{n: 17}
	q := &(&v).arr
	q[2] = 5
	m := &(&T{arr: [4]int{1, 2}, n: 18}).n
	u := (*T)(unsafe.Add(unsafe.Pointer(m), -32))
	u.arr[1]++
	fmt.Println("through an address", v.arr, first(q[:]).n, *m, u.arr)
}
