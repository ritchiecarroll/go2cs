package main

import "fmt"
import (
	"sync/atomic"
	"unsafe"
)

type N struct{ v int }

func main() {
	a, b := &N{1}, &N{2}
	p := a
	*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(b)
	fmt.Println(p.v)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(a))
	fmt.Println(p.v)
	fmt.Println(atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(a), unsafe.Pointer(b)), p.v)
}
