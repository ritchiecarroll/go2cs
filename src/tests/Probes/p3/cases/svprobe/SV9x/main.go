package main

import (
	"fmt"
	"unsafe"

	"P3SV9x/lib"
)

func local(a *[25]uint64) {
	v := *a
	lib.Only(&v)
	*a = v
}

func main() {
	s := new(lib.State)
	s.Self()
	fmt.Println(s.A[8], s.A[16])
	var m [25]uint64
	lib.Mix(&m)
	lib.Only(&m)
	fmt.Println(m[1], m[0])
	lib.Mix((*[25]uint64)(unsafe.Pointer(&s.A)))
	fmt.Println(s.A[8], s.A[16])
	p := (*[25]uint64)(unsafe.Pointer(&s.A))
	v := *p
	lib.Only(&v)
	*p = v
	fmt.Println(s.A[0], s.A[8])
	local(p)
	fmt.Println(s.A[0])
	lib.Only(p)
	fmt.Println(s.A[0])
}
