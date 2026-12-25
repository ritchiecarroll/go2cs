package main

import (
	"fmt"
	"unsafe"
)

type iface struct{ typ, data unsafe.Pointer }

func main() {
	page := []float64{2.5, 3.5}
	var v any = 1.5
	h := (*iface)(unsafe.Pointer(&v))
	h.data = unsafe.Pointer(&page[0])
	fmt.Println(v)
	page[0] = 9.5
	fmt.Println(v)
	fmt.Println(h.data == unsafe.Pointer(&page[0]))
}
