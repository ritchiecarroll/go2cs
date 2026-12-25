package main

import (
	"fmt"
	"unsafe"
)

type two struct{ a, b uintptr }

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f()
}

func main() {
	x := 5
	var i any = &x
	p := uintptr(unsafe.Pointer(&x))
	try("typeword", func() { fmt.Println("typeword", *(*uintptr)(unsafe.Pointer(&i)) != 0) })
	try("second", func() { fmt.Println("second", *(*uintptr)(unsafe.Add(unsafe.Pointer(&i), 8)) == p) })
	try("struct", func() { fmt.Println("struct", (*two)(unsafe.Pointer(&i)).b == p) })
	try("u64", func() { fmt.Println("u64", (*[2]uint64)(unsafe.Pointer(&i))[1] == uint64(p)) })
	try("int", func() { fmt.Println("int", (*[2]int)(unsafe.Pointer(&i))[1] == int(p)) })
	try("kept", func() { h := (*[2]uintptr)(unsafe.Pointer(&i)); fmt.Println("kept", h[1] == p) })
	try("keptv", func() { h := (*[2]uintptr)(unsafe.Pointer(&i)); for _, w := range h { fmt.Println("keptv", w != 0) } })
	try("keptp", func() { q := unsafe.Pointer(&i); fmt.Println("keptp", (*[2]uintptr)(q)[1] == p) })
	try("one", func() { fmt.Println("one", (*[1]uintptr)(unsafe.Pointer(&i))[0] != 0) })
	try("slice", func() { fmt.Println("slice", (*[2]uintptr)(unsafe.Pointer(&i))[:][1] == p) })
	try("star", func() { fmt.Println("star", (*(*[2]uintptr)(unsafe.Pointer(&i)))[1] == p) })
	try("addr", func() { fmt.Println("addr", *&(*[2]uintptr)(unsafe.Pointer(&i))[1] == p) })
	try("range", func() { for _, w := range (*[2]uintptr)(unsafe.Pointer(&i)) { fmt.Println("range", w != 0) } })
	try("ptrs", func() { fmt.Println("ptrs", (*[2]unsafe.Pointer)(unsafe.Pointer(&i))[1] == unsafe.Pointer(&x)) })
	try("number", func() { n := uintptr(unsafe.Pointer(&i)); fmt.Println("number", (*[2]uintptr)(unsafe.Pointer(n))[1] == p) })
	try("store", func() { (*[2]uintptr)(unsafe.Pointer(&i))[1] = 0; fmt.Println("store", i == nil, i.(*int) == nil) })
}
