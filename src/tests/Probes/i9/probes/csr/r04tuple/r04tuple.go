package r04tuple

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var p *T
	var k int
	*(*unsafe.Pointer)(unsafe.Pointer(&p)), k = unsafe.Pointer(&T{3}), 1
	return fmt.Sprint(p != nil, k)
}
