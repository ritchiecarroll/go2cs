package r09iface

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func Run() string {
	var i any
	j := any(5)
	*(*unsafe.Pointer)(unsafe.Pointer(&i)) = *(*unsafe.Pointer)(unsafe.Pointer(&j))
	return fmt.Sprint(i != nil)
}
