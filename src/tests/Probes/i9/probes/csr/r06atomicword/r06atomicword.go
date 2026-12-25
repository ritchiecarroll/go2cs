package r06atomicword

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var u uintptr
	k := 6
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u)), unsafe.Pointer(&k))
	return fmt.Sprint(u == uintptr(unsafe.Pointer(&k)))
}
