package main

import (
	"fmt"
	"unsafe"
)

type iface struct{ typ, data unsafe.Pointer }

func main() {
	var v any = 1.5
	h := (*iface)(unsafe.Pointer(&v))
	pair := [2]int32{0, 1 << 30}
	h.data = unsafe.Pointer(&pair[0])
	fmt.Println(v)
	var b any = false
	n := uint8(1)
	(*iface)(unsafe.Pointer(&b)).data = unsafe.Pointer(&n)
	fmt.Println(b)
}
