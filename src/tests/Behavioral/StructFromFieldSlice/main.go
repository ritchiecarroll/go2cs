// A struct is found from a slice of an array in it, by the address of one of its elements: `s := t.arr[:]` and then
// `(*T)(unsafe.Pointer(&s[0]))` is t. This is how a program keeps a header beside its buffer and gives the buffer away.
package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	arr [4]int
	n   int
}
type W struct {
	t T
	k int
}
type D [4]int
type N struct {
	d D
	s string
}

func first(s []int) *T { return (*T)(unsafe.Pointer(&s[0])) }

func main() {
	t := &T{n: 7}
	try("local slice eq", func() { s := t.arr[:]; fmt.Println("local slice eq", (*T)(unsafe.Pointer(&s[0])) == t) })
	try("local slice n", func() { s := t.arr[:]; fmt.Println("local slice n", (*T)(unsafe.Pointer(&s[0])).n) })
	try("store", func() { s := t.arr[:]; (*T)(unsafe.Pointer(&s[0])).n = 8; fmt.Println("store", t.n) })
	try("param", func() { fmt.Println("param", first(t.arr[:]) == t, first(t.arr[:]).n) })
	try("part", func() { fmt.Println("part", first(t.arr[:2]) == t, first(t.arr[0:1]).n) })
	try("slicedata", func() {
		s := t.arr[:]
		p := (*T)(unsafe.Pointer(unsafe.SliceData(s)))
		fmt.Println("slicedata", p == t, p.n)
	})
	try("moved back", func() {
		s := t.arr[:]
		p := (*T)(unsafe.Add(unsafe.Pointer(&s[2]), -16))
		fmt.Println("moved back", p == t, p.n)
	})
	try("resliced", func() {
		s := t.arr[2:]
		p := (*T)(unsafe.Add(unsafe.Pointer(&s[0]), -16))
		fmt.Println("resliced", p == t, p.n)
	})
	try("element", func() {
		p := (*T)(unsafe.Add(unsafe.Pointer(&t.arr[1]), -8))
		fmt.Println("element", p == t, p.n)
	})
	try("nested", func() {
		w := &W{k: 3}
		w.t.n = 4
		s := w.t.arr[:]
		p := (*W)(unsafe.Pointer(&s[0]))
		fmt.Println("nested", p == w, p.k, p.t.n, (*T)(unsafe.Pointer(&s[0])) == &w.t)
	})
	try("var", func() {
		var v T
		v.n = 5
		s := v.arr[:]
		p := (*T)(unsafe.Pointer(&s[0]))
		p.n++
		fmt.Println("var", v.n, p == &v)
	})
	try("defined", func() {
		x := &N{s: "hi"}
		s := x.d[:]
		p := (*N)(unsafe.Pointer(&s[0]))
		fmt.Println("defined", p == x, p.s)
	})
	try("slice of structs", func() {
		ts := make([]T, 3)
		ts[1].n = 6
		s := ts[1].arr[:]
		p := (*T)(unsafe.Pointer(&s[0]))
		fmt.Println("slice of structs", p == &ts[1], p.n)
	})
	try("appended", func() {
		s := append(t.arr[:0], 1, 2)
		p := (*T)(unsafe.Pointer(&s[0]))
		fmt.Println("appended", p == t, p.n, t.arr)
	})

	pointers()
	structs()
}
