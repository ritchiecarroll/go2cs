package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

var sink []byte

func alloc() {
	for range 200 {
		sink = make([]byte, 4096)
	}
	runtime.GC()
}

type lock struct {
	name string
	n    int
}

func try(name string, f func() bool) {
	bad := 0
	for range 200 {
		if !f() {
			bad++
		}
	}
	fmt.Println(name, "bad", bad)
}

func main() {
	try("numbers, plain", func() bool {
		x := new(int)
		a := uintptr(unsafe.Pointer(x))
		alloc()
		return a == uintptr(unsafe.Pointer(x))
	})
	try("numbers, struct with a string", func() bool {
		x := &lock{name: "a"}
		a := uintptr(unsafe.Pointer(x))
		alloc()
		return a == uintptr(unsafe.Pointer(x))
	})
	try("pointers, plain", func() bool {
		x := new(int)
		a := unsafe.Pointer(x)
		alloc()
		return a == unsafe.Pointer(x)
	})
	try("pointers, struct with a string", func() bool {
		x := &lock{name: "a"}
		a := unsafe.Pointer(x)
		alloc()
		return a == unsafe.Pointer(x)
	})
	try("map of pointers", func() bool {
		x := &lock{name: "a"}
		s := make([]int, 9)
		m := map[unsafe.Pointer]int{unsafe.Pointer(x): 1, unsafe.Pointer(&s[3]): 2}
		alloc()
		return m[unsafe.Pointer(x)] == 1 && m[unsafe.Pointer(&s[3])] == 2
	})
	try("numbers pinned", func() bool {
		x := new(int)
		var p runtime.Pinner
		p.Pin(x)
		defer p.Unpin()
		a := uintptr(unsafe.Pointer(x))
		alloc()
		return a == uintptr(unsafe.Pointer(x))
	})
	try("numbers pinned, struct with a string", func() bool {
		x := &lock{name: "a"}
		var p runtime.Pinner
		p.Pin(x)
		defer p.Unpin()
		a := uintptr(unsafe.Pointer(x))
		alloc()
		return a == uintptr(unsafe.Pointer(x))
	})
}
