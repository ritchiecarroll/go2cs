package main

// A defined pointer type over a header-shaped struct, and a header type another package declares.

import (
	"fmt"
	"unsafe"

	"go2cs/P3H4/lib"
)

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

type span struct {
	p unsafe.Pointer
	n int
}

type spanPointer *span

type headerPointer *sliceHeader

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func header(b *[]byte) *sliceHeader { return (*sliceHeader)(unsafe.Pointer(b)) }

func setForeign(h *lib.Header, n int) { h.Len = n }

func main() {
	data := []byte("hi there")

	try("defined pointer, plain", func() any {
		var sp spanPointer = &span{}
		sp.n = 2
		sp.n++
		return sp.n
	})
	try("defined pointer, plain whole", func() any {
		var sp spanPointer = &span{}
		*sp = span{nil, 4}
		return sp.n
	})
	try("defined pointer, view", func() any {
		b := []byte("abcd")
		var p headerPointer = header(&b)
		p.Len = 2
		return string(b)
	})
	try("defined pointer, view whole", func() any {
		var b []byte
		var p headerPointer = header(&b)
		*p = *header(&data)
		return string(b)
	})
	try("foreign field", func() any { b := []byte("abcd"); h := lib.View(&b); h.Len = 2; return string(b) })
	try("foreign cast", func() any { b := []byte("abcd"); (*lib.Header)(unsafe.Pointer(&b)).Len = 2; return string(b) })
	try("foreign whole", func() any {
		var b []byte
		*(*lib.Header)(unsafe.Pointer(&b)) = *lib.View(&data)
		return string(b)
	})
	try("foreign setter", func() any { b := []byte("abcd"); lib.SetLen(lib.View(&b), 2); return string(b) })
	try("foreign parameter", func() any { b := []byte("abcd"); setForeign(lib.View(&b), 2); return string(b) })
	try("foreign number", func() any {
		b := []byte("abcd")
		h := (*lib.Num)(unsafe.Pointer(&b))
		h.Len = 2
		h.Cap--
		return fmt.Sprint(string(b), cap(b))
	})
	try("foreign plain", func() any {
		h := &lib.Header{}
		h.Len = 3
		lib.SetLen(h, h.Len+1)
		h.Len++
		return h.Len
	})
}
