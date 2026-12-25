package r05bytes

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	buf := make([]uintptr, 4)
	k := 6
	*(*unsafe.Pointer)(unsafe.Pointer(&buf[1])) = unsafe.Pointer(&k)
	return fmt.Sprint(buf[1] == uintptr(unsafe.Pointer(&k)), **(**int)(unsafe.Pointer(&buf[1])))
}
