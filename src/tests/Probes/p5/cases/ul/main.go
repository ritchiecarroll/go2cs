package main

import (
	"fmt"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func readMap(p unsafe.Pointer)  { m := *(*map[string]any)(p); fmt.Println("map", len(m), m["x"]) }
func readChan(p unsafe.Pointer) { fmt.Println("chan", cap(*(*chan int)(p))) }
func storeMap(p unsafe.Pointer) { *(*map[string]any)(p) = map[string]any{"q": 1, "r": 2, "s": 3} }

func main() {
	f := noescape
	m := map[string]any{"x": 1, "y": 2}
	c := make(chan int, 3)
	readMap(noescape(unsafe.Pointer(&m)))
	readMap(f(unsafe.Pointer(&m)))
	readChan(noescape(unsafe.Pointer(&c)))
	readChan(f(unsafe.Pointer(&c)))
	storeMap(f(unsafe.Pointer(&m)))
	fmt.Println(len(m), len(c))
	s := struct {
		N int
		M map[string]any
	}{1, m}
	readMap(f(unsafe.Pointer(&s.M)))
}
