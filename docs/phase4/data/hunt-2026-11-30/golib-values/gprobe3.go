package main

import (
	"os"
	"unsafe"
)

type pt struct{ X, Y int }
type E struct{}
type fn func()
type iface interface{ M() }
type impl struct{}

func (impl) M() {}

func try(v any) {
	defer func() { recover() }()
	func() {
		defer func() {
			// print the way the runtime would: re-panic in a child is not possible; use print of the value kind
		}()
	}()
	_ = v
}

func main() {
	which := os.Args[1]
	switch which {
	case "struct":
		panic(pt{1, 2})
	case "ptr":
		panic(&pt{1, 2})
	case "slice":
		panic([]int{1})
	case "map":
		panic(map[string]int{"a": 1})
	case "array":
		panic([2]int{1, 2})
	case "chan":
		panic(make(chan int))
	case "func":
		panic(func() {})
	case "namedfunc":
		panic(fn(func() {}))
	case "unsafe":
		x := 1
		panic(unsafe.Pointer(&x))
	case "empty":
		panic(E{})
	case "nilptr":
		panic((*pt)(nil))
	case "nilslice":
		panic([]int(nil))
	case "nilmap":
		panic(map[string]int(nil))
	case "uintptr":
		panic(uintptr(5))
	case "anon":
		panic(struct{ A int }{1})
	case "iface":
		var i iface = impl{}
		panic(i)
	}
}
