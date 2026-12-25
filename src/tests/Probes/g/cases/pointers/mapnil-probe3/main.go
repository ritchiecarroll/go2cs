package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

//go:noinline
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

func main() {
	m := map[string]int{"a": 1}
	m2 := m
	fmt.Println("map word stable:", load(unsafe.Pointer(&m)) == load(unsafe.Pointer(&m)))
	fmt.Println("map copy same word:", load(unsafe.Pointer(&m)) == load(unsafe.Pointer(&m2)))
	c := make(chan int)
	fmt.Println("chan word stable:", load(unsafe.Pointer(&c)) == load(unsafe.Pointer(&c)))
	old := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&m)))
	fmt.Println("cas map->nil:", atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&m)), old, nil), m == nil)
}
