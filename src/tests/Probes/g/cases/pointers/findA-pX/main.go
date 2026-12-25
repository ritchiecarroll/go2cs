package main

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	try("live", func() {
		x, y := 1, 2
		ptrs := []*int{&x, &y, nil}
		q := &ptrs[0]
		p := uintptr(unsafe.Pointer(q))
		s := unsafe.Slice((**int)(unsafe.Pointer(p)), 3)
		s[2] = &x
		*s[1] = 20
		fmt.Println("live", *ptrs[2], y, len(s))
		runtime.KeepAlive(q)
	})
	try("strings", func() {
		ss := []string{"a", "b"}
		p := uintptr(unsafe.Pointer(&ss[0]))
		s := unsafe.Slice((*string)(unsafe.Pointer(p)), 2)
		s[1] = "c"
		fmt.Println("strings", ss)
	})
	if len(os.Args) > 1 {
		x, y := 1, 2
		ptrs := []*int{&x, &y, nil}
		p := uintptr(unsafe.Pointer(&ptrs[0]))
		if os.Args[1] == "gc" {
			runtime.GC()
		}
		fmt.Printf("number tagged %v\n", p>>63 == 1)
		s := unsafe.Slice((**int)(unsafe.Pointer(p)), 3)
		fmt.Println("window", s[1] == nil)
		s[2] = &x
		*s[1] = 20
		runtime.GC()
		fmt.Println("crash shape", ptrs[2] == &x, y)
	}
}
