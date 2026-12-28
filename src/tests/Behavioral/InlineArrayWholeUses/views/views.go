// Package views makes slices, elements and copies of an array out of the address of one that a struct holds inline: a slice
// element's, a variable's, and one read over a Go slice's bytes. A write through each reaches the struct.
package views

import (
	"fmt"
	"unsafe"
)

type rec struct {
	Id uint32
	A  [4]uint32
}

type part struct{ x, y uint32 }

func at(b []byte) *rec { return (*rec)(unsafe.Pointer(&b[0])) }

func window(p unsafe.Pointer, n int) []uint32 { return (*[1 << 20]uint32)(p)[:n:n] }
func words(p *uint32, n int) []uint32         { return (*[1 << 20]uint32)(unsafe.Pointer(p))[:n:n] }
func load(p unsafe.Pointer, i int) uint32     { return (*[1 << 20]uint32)(p)[i] }
func store(p unsafe.Pointer, i int)           { (*[1 << 20]uint32)(p)[i] = 8 }
func whole(p unsafe.Pointer) [4]uint32        { return *(*[4]uint32)(p) }
func assign(p unsafe.Pointer, v [4]uint32)    { *(*[4]uint32)(p) = v }
func bytesOf(p *part) []byte                  { return (*(*[unsafe.Sizeof(part{})]byte)(unsafe.Pointer(p)))[:] }

func Run() {
	raw := make([]byte, 40)
	raw[24] = 3
	rs := make([]rec, 3)

	for i, r := range []*rec{&rs[1], new(rec), at(raw), at(raw[20:])} {
		s := window(unsafe.Pointer(&r.A), 4)
		s[2] = 5
		fmt.Println(i, s, r.A)

		s = window(unsafe.Pointer(&r.A[1]), 2)
		s[1] = 6
		fmt.Println(i, s, r.A)

		s = words(&r.A[0], 4)
		s[0] = 7
		store(unsafe.Pointer(&r.A), 3)
		fmt.Println(i, s, r.A, load(unsafe.Pointer(&r.A), 2), whole(unsafe.Pointer(&r.A)))

		assign(unsafe.Pointer(&r.A), [4]uint32{9, 8, 7, 6})
		q := (*part)(unsafe.Pointer(&r.A))
		q.y = 42
		b := bytesOf(q)
		b[0] = 1
		fmt.Println(i, r.A, *q, b)

		p := (*[0xffff]uint32)(unsafe.Pointer(&r.A[0]))
		t := p[1:3]
		t[0]++
		u := (*[4]uint32)(unsafe.Pointer(&r.A))[:3]
		u[2] = 11
		fmt.Println(i, t, u, r.A)
	}

	fmt.Println(rs, raw[24], raw[8])
}
