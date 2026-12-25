package main

import (
	"fmt"
	"unsafe"
)

type iface struct{ typ, data unsafe.Pointer }

type first struct{ n int }

type pair struct {
	f first
	m int
}

func main() {
	var v any = first{1}
	p := pair{first{5}, 6}
	(*iface)(unsafe.Pointer(&v)).data = unsafe.Pointer(&p)
	fmt.Println(v)
}
