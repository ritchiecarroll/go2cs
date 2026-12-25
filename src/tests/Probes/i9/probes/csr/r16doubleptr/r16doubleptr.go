package r16doubleptr

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var p *T
	pp := &p
	**(**unsafe.Pointer)(unsafe.Pointer(&pp)) = unsafe.Pointer(&T{2})
	return fmt.Sprint(p != nil && p.n == 2)
}
