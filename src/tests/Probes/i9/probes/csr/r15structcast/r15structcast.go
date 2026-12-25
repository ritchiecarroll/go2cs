package r15structcast

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

type S struct{ p *T }

func Run() string {
	s := S{}
	*(*unsafe.Pointer)(unsafe.Pointer(&s)) = unsafe.Pointer(&T{2})
	return fmt.Sprint(s.p != nil && s.p.n == 2)
}
