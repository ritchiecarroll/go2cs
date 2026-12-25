package r03first

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

type S struct {
	p *T
	k int
}

func Run() string {
	s := &S{k: 4}
	*(*unsafe.Pointer)(unsafe.Pointer(s)) = unsafe.Pointer(&T{3})
	return fmt.Sprint(s.p != nil && s.p.n == 3, s.k)
}
