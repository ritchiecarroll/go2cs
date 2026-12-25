package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

func deferCAS(y *int) (ip *int) {
	defer atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), nil, unsafe.Pointer(y))
	return nil
}

func deferStore(y *int) (ip *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(y))
	return nil
}

func goStore(p **int, x *int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done() }()
	go atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(x))
	wg.Wait()
}

func forPost(y *int) *int {
	var ip *int
	for i := 0; i < 1; *(*unsafe.Pointer)(unsafe.Pointer(&ip)) = unsafe.Pointer(y) {
		i++
	}
	return ip
}

func main() {
	x, y := 1, 2
	fmt.Println("defer CAS:", deferCAS(&y) == &y)
	fmt.Println("defer Store:", deferStore(&y) == &y)
	var p *int
	goStore(&p, &x)
	for atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p))) == nil {
	}
	fmt.Println("go Store:", p == &x)
	fmt.Println("for post:", forPost(&y) == &y)
}
