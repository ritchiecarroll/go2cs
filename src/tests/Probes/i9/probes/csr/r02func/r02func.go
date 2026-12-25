package r02func

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	f, g := func() int { return 1 }, func() int { return 2 }
	*(*unsafe.Pointer)(unsafe.Pointer(&f)) = *(*unsafe.Pointer)(unsafe.Pointer(&g))
	return fmt.Sprint(f())
}
