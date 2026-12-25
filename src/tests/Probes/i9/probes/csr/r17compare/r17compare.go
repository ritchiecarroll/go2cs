package r17compare

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var p *T
	a := &T{2}
	for atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p))) == nil {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(a))
	}
	if w := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p))); w != nil && (*T)(w) == a {
		return fmt.Sprint((*T)(w).n, uintptr(w) != 0)
	}
	return "no"
}
