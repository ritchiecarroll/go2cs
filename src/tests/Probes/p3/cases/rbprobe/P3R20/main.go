// Review probe: which forms are warned at conversion (GO2CS2029). Every form loses the store.
package main

import (
	"fmt"
	"unsafe"
)

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

func (h *sliceHeader) set(v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }

func (h *sliceHeader) view() *[]byte { return (*[]byte)(unsafe.Pointer(h)) }

func viaHeader(h *sliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }

var setter = viaHeader

var src = []byte("hello world")

func rep(h *sliceHeader) string { return fmt.Sprint(h.len, " ", h.cap) }

func main() {
	{ // A: plain assignment to a declared variable
		var h sliceHeader
		var p *[]byte
		p = (*[]byte)(unsafe.Pointer(&h))
		*p = src[:1]
		fmt.Println("A", rep(&h))
	}
	{ // B: reassigned from another pointer
		var h sliceHeader
		var other []byte
		p := &other
		p = (*[]byte)(unsafe.Pointer(&h))
		*p = src[:2]
		fmt.Println("B", rep(&h))
	}
	{ // C: a method of the header type stores
		var h sliceHeader
		h.set(src[:3])
		fmt.Println("C", rep(&h))
	}
	{ // D: a method of the header type returns the pointer
		var h sliceHeader
		*h.view() = src[:4]
		fmt.Println("D", rep(&h))
	}
	{ // E: a func literal called at once
		var h sliceHeader
		func(hp *sliceHeader) { *(*[]byte)(unsafe.Pointer(hp)) = src[:5] }(&h)
		fmt.Println("E", rep(&h))
	}
	{ // F: a package variable that holds the function
		var h sliceHeader
		setter(&h, src[:6])
		fmt.Println("F", rep(&h))
	}
	{ // G: a method value
		var h sliceHeader
		f := h.set
		f(src[:7])
		fmt.Println("G", rep(&h))
	}
	{ // H: two results
		var h sliceHeader
		p, n := (*[]byte)(unsafe.Pointer(&h)), 8
		*p = src[:n]
		fmt.Println("H", rep(&h))
	}
	{ // I: the header's address kept first
		var h sliceHeader
		hp := &h
		p := (*[]byte)(unsafe.Pointer(hp))
		*p = src[:9]
		fmt.Println("I", rep(&h))
	}
}
