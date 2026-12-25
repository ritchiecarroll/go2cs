package main

import (
	"fmt"
	"unsafe"
)

type sliceHdr struct {
	p    unsafe.Pointer
	n, c int
}
type stringHdr struct {
	p unsafe.Pointer
	n int
}
type Base struct{ id, k int }
type a1 struct {
	Base
	p *int
}
type a2 struct {
	Base
	p *int
}
type b1 struct {
	Base
	p *int
}
type b2 struct {
	Base
	p *int
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

func main() {
	try("slice len, named", func() string { s := []int{1, 2, 3}; h := (*sliceHdr)(unsafe.Pointer(&s)); h.n = 1; return fmt.Sprint(s) })
	try("slice len, inline", func() string { s := []int{1, 2, 3}; (*sliceHdr)(unsafe.Pointer(&s)).n = 1; return fmt.Sprint(s) })
	try("slice data, named", func() string {
		s, u := []int{1, 2, 3}, []int{4, 5, 6}
		h := (*sliceHdr)(unsafe.Pointer(&s))
		h.p = unsafe.Pointer(&u[0])
		return fmt.Sprint(s)
	})
	try("slice data, inline", func() string {
		s, u := []int{1, 2, 3}, []int{4, 5, 6}
		(*sliceHdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&u[0])
		return fmt.Sprint(s)
	})
	try("string len, named", func() string { s := "hello"; h := (*stringHdr)(unsafe.Pointer(&s)); h.n = 2; return s })
	try("string len, inline", func() string { s := "hello"; (*stringHdr)(unsafe.Pointer(&s)).n = 2; return s })
	try("string build, named", func() string {
		b := []byte("abc")
		var s string
		h := (*stringHdr)(unsafe.Pointer(&s))
		h.p = unsafe.Pointer(&b[0])
		h.n = 3
		return s
	})
	try("string build, inline", func() string {
		b := []byte("abc")
		var s string
		(*stringHdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&b[0])
		(*stringHdr)(unsafe.Pointer(&s)).n = 3
		return s
	})
	x := &a1{Base{1, 2}, nil}
	y := &b1{Base{1, 2}, nil}
	v := (*b2)(unsafe.Pointer(y))
	fmt.Println((*a2)(unsafe.Pointer(x)).id, v.id)
}
