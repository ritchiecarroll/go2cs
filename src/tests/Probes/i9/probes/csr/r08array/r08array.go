package r08array

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var a [2]*T
	*(*unsafe.Pointer)(unsafe.Pointer(&a)) = unsafe.Pointer(&T{3})
	return fmt.Sprint(a[0] != nil, a[1] == nil)
}
