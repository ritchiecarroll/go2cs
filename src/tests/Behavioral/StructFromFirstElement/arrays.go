package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type cell struct {
	w int32
	t any
}
type line struct {
	c [3]cell
	n int
}
type grid [2][1]line
type event struct {
	kind int
	who  string
}
type envelope struct {
	e    event
	next *envelope
}

var table [2]grid

// An array's own pointer, made from what its first element begins with, one step in or more.
func arrays() {
	try("step", func() {
		t := &line{n: 1}
		p := (*[3]cell)(unsafe.Pointer(&t.c[0].w))
		p[2].w = 5
		fmt.Println("step", p == &t.c, t.c[2].w, (*[3]cell)(ptr(unsafe.Pointer(&t.c[0].w))) == &t.c, (*line)(unsafe.Pointer(&t.c[0].w)) == t)
		v := new([2][1]line)
		q := (*[2][1]line)(unsafe.Pointer(&v[0][0].c[0].w))
		q[1][0].n = 6
		fmt.Println(q == v, v[1][0].n, (*[1]line)(unsafe.Pointer(&v[0][0])) == &v[0], (*[1]line)(unsafe.Pointer(&v[0][0].c)) == &v[0])
	})
	try("defined", func() {
		v := &table
		w := &v[0][0][0].c[0].w
		g := (*grid)(unsafe.Pointer(w))
		g[1][0].n = 7
		fmt.Println("defined", g == &v[0], table[0][1][0].n, (*[2]grid)(unsafe.Pointer(w)) == v, as[grid](w) == &v[0])
		fmt.Println((*grid)(unsafe.Pointer(uintptr(unsafe.Pointer(w)))) == &v[0], (*grid)(reflect.ValueOf(w).UnsafePointer()) == &v[0])
		fmt.Println((*[2]grid)(unsafe.Pointer(uintptr(unsafe.Pointer(&v[0][0])))) == v, (*[1]line)(reflect.ValueOf(&v[0][0][0].c).UnsafePointer()) == &v[0][0])
		u := &v[1][0][0].c[0].w
		fmt.Println((*grid)(unsafe.Pointer(u)) == &v[1], (*[1]line)(unsafe.Pointer(u)) == &v[1][0], (*grid)(unsafe.Pointer(u)) == &v[0])
	})
	// Moved by nothing, or back to where the array starts.
	try("moved", func() {
		v := &table
		w := unsafe.Pointer(&v[0][0][0].c[0].w)
		fmt.Println("moved", (*grid)(unsafe.Add(w, 0)) == &v[0], (*[1]line)(unsafe.Add(w, 0)) == &v[0][0], (*line)(unsafe.Add(w, 0)) == &v[0][0][0])
		(*[1]line)(unsafe.Add(w, 0))[0].n = 8
		fmt.Println(table[0][0][0].n)
	})
	// A struct out of a first field that is no array, from a function.
	try("field", func() {
		e := &event{kind: 1, who: "a"}
		p := (*event)(ptr(unsafe.Pointer(&e.kind)))
		p.who = "b"
		fmt.Println("field", p == e, *e, (*event)(unsafe.Add(unsafe.Pointer(&e.kind), 0)).who)
		o := &envelope{event{kind: 2}, nil}
		(*envelope)(ptr(unsafe.Pointer(&o.e.kind))).next = o
		fmt.Println(o.next == o, *(*event)(ptr(unsafe.Pointer(&o.e.kind))))
	})
}
