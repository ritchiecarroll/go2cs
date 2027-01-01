// The first bytes of a struct that holds a reference, through `(*[N]byte)(unsafe.Pointer(p))`: numbers that lie together in it are seen in place,
// read and written. The view was a copy where the first field is of the view's element type, with other bytes behind that field, and a panic by
// name otherwise.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type s2 struct {
	A, B uint32
	S    string
	C    uint64
}
type s4 struct {
	A uint64
	P *int
}
type s5 struct {
	In struct{ X, Y uint32 }
	S  []int
}
type s6 struct {
	A [8]byte
	P *int
}

type s7 struct {
	_ [0]func()
	A uint16
	B uint16
	E error
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func main() {
	try("two numbers", func() {
		h := &s2{A: 1, B: 2, C: 3}
		b := (*[8]byte)(unsafe.Pointer(h))[:]
		fmt.Print(b)
		b[0], b[4] = 5, 6
		fmt.Println(h.A, h.B)
	})
	try("first number", func() {
		h := &s2{A: 1, B: 2, C: 3}
		b := (*[4]byte)(unsafe.Pointer(h))[:]
		fmt.Print(b)
		b[0] = 5
		h.A |= 0x100
		fmt.Println(h.A, b)
	})
	try("number and pointer", func() {
		h := &s4{A: 1}
		b := (*[8]byte)(unsafe.Pointer(h))[:]
		b[0] = 5
		fmt.Println(h.A, b)
	})
	try("nested", func() {
		h := &s5{}
		h.In.Y = 4
		b := (*[8]byte)(unsafe.Pointer(h))[:]
		b[0] = 5
		fmt.Println(h.In, b)
	})
	try("array first", func() {
		h := &s6{}
		b := (*[8]byte)(unsafe.Pointer(h))[:]
		b[0] = 5
		fmt.Println(h.A, b)
	})
	try("words", func() {
		h := &s2{A: 1, B: 2}
		b := (*[2]uint32)(unsafe.Pointer(h))[:]
		b[0] = 5
		fmt.Println(h.A, b)
	})
	try("load", func() { h := &s2{A: 1, B: 2}; fmt.Println(*(*[8]byte)(unsafe.Pointer(h))) })
	try("load field", func() { h := &s2{C: 7}; fmt.Println(*(*[8]byte)(unsafe.Pointer(&h.C))) })
	try("elem", func() { h := &s2{A: 1, B: 2}; fmt.Println((*[8]byte)(unsafe.Pointer(h))[4]) })
	try("range", func() {
		h := &s2{A: 1, B: 2}
		for i, x := range (*[8]byte)(unsafe.Pointer(h)) {
			fmt.Print(i, x, " ")
		}
		fmt.Println()
	})
	try("copy from", func() {
		h := &s2{A: 1, B: 2}
		b := make([]byte, 8)
		copy(b, (*[8]byte)(unsafe.Pointer(h))[:])
		fmt.Println(b)
	})
	try("append from", func() { h := &s2{A: 1, B: 2}; fmt.Println(append([]byte(nil), (*[8]byte)(unsafe.Pointer(h))[:]...)) })
	try("an element of a slice", func() {
		hs := make([]s2, 3)
		b := (*[8]byte)(unsafe.Pointer(&hs[1]))[:]
		runtime.GC()
		b[4] = 3
		hs[1].A = 4
		c := unsafe.Slice((*uint32)(unsafe.Pointer(&hs[1])), 2)
		c[1]++
		fmt.Println(hs, b, c)
	})
	try("no size", func() {
		h := &s7{A: 1}
		b := (*[4]byte)(unsafe.Pointer(h))[:]
		b[1] = 1
		fmt.Println(h.A, b)
	})
	try("kept", func() {
		var bs [][]byte
		for i := range 50 {
			h := &s2{A: uint32(i)}
			h.S = fmt.Sprint(i)
			bs = append(bs, (*[4]byte)(unsafe.Pointer(h))[:])
		}
		runtime.GC()
		sum := 0
		for _, b := range bs {
			sum += int(b[0])
		}
		fmt.Println(sum)
	})
	try("string from", func() { h := &s2{A: 65, B: 66}; fmt.Printf("%q\n", string((*[8]byte)(unsafe.Pointer(h))[:])) })
}
