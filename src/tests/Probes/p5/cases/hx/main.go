package main

import (
	"fmt"
	"unsafe"
)

type rec struct {
	a int
	s string
}

func readMap(p unsafe.Pointer) map[string]int { return *(*map[string]int)(p) }
func readPtr(p unsafe.Pointer) *rec           { return *(**rec)(p) }

func main() {
	m := map[string]int{"k": 3}
	mw := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	rw := unsafe.Pointer(&rec{7, "x"})
	e := []unsafe.Pointer{rw, mw, mw}
	fmt.Println(readMap(unsafe.Pointer(&e[2]))["k"])
	fmt.Println(readPtr(unsafe.Pointer(&e[0])).a)
	fmt.Println(readMap(unsafe.Pointer(&e[1]))["k"])
}
