package main

import (
	"fmt"
	"unsafe"
)

type key struct {
	A int
	B string
}
type level float64
type mp map[string]any

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}
func plain(p unsafe.Pointer) unsafe.Pointer { return p }

type face struct{ typ, ptr unsafe.Pointer }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func inline(f func(unsafe.Pointer), hide func(unsafe.Pointer) unsafe.Pointer) func(unsafe.Pointer) {
	return func(p unsafe.Pointer) { f(hide(unsafe.Pointer(&p))) }
}

func main() {
	n := 7
	l := level(2.5)
	for i, h := range []func(unsafe.Pointer) unsafe.Pointer{plain, noescape} {
		at := func(what string, v any, f func(unsafe.Pointer)) {
			try(fmt.Sprint(what, " ", i), func() { inline(f, h)((*face)(unsafe.Pointer(&v)).ptr) })
		}
		at("map", map[string]any{"x": 1, "y": 2}, func(p unsafe.Pointer) { m := *(*map[string]any)(p); fmt.Println("map", len(m), m["x"]) })
		at("named map", mp{"x": 1}, func(p unsafe.Pointer) { m := *(*mp)(p); fmt.Println("named map", len(m), m["x"]) })
		at("*int", &n, func(p unsafe.Pointer) { fmt.Println("*int", **(**int)(p)) })
		at("*level", &l, func(p unsafe.Pointer) { fmt.Println("*level", **(**level)(p)) })
		at("*key", &key{1, "b"}, func(p unsafe.Pointer) { fmt.Println("*key", (*(**key)(p)).B) })
		at("func", func() int { return 5 }, func(p unsafe.Pointer) { fmt.Println("func", (*(*func() int)(p))()) })
		at("chan", make(chan int, 3), func(p unsafe.Pointer) { fmt.Println("chan", cap(*(*chan int)(p))) })
		at("pointer", &n, func(p unsafe.Pointer) { fmt.Println("pointer", *(*int)(*(*unsafe.Pointer)(p))) })
	}
}
