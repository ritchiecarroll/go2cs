package r14nil

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	s, m, f, q := "x", []int{1}, func() {}, struct{ p *T }{&T{1}}
	*(*unsafe.Pointer)(unsafe.Pointer(&f)) = nil
	_, _, _ = s, m, q
	return fmt.Sprint(f == nil)
}
