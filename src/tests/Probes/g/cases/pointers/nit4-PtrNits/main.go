package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type P *int

type holder struct {
	named P
	plain *int
}

func main() {
	x, f := 1, 2.0
	var h holder
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&h.named)), unsafe.Pointer(&x))
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&h.plain)), unsafe.Pointer(&f))
	fmt.Println(h.named == P(&x), unsafe.Pointer(h.plain) == unsafe.Pointer(&f))
}
