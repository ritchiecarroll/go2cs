package r07offset

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

type S struct {
	k int
	p *T
}

func Run() string {
	s := &S{k: 4}
	*(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(s), unsafe.Offsetof(s.p))) = unsafe.Pointer(&T{3})
	return fmt.Sprint(s.p != nil && s.p.n == 3, s.k)
}
