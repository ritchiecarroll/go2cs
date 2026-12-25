package r01named

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

type P *T

func Run() string {
	a := &T{1}
	var p P
	*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(a)
	return fmt.Sprint(p != nil && (*T)(p).n == 1)
}
