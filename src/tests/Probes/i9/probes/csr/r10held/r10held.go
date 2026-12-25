package r10held

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var p *T
	w := (*unsafe.Pointer)(unsafe.Pointer(&p))
	*w = unsafe.Pointer(&T{3})
	return fmt.Sprint(p != nil && p.n == 3, *w != nil)
}
