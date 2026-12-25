package r13namedload

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type T struct{ n int }

type P *T

type S struct{ p P }

func Run() string {
	s := S{&T{8}}
	w := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&s.p)))
	return fmt.Sprint((*T)(w).n)
}
