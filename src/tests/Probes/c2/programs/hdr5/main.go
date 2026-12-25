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

type count struct{ n, m int }

type wide struct{ a, b int }

func main() {
	var v any = 1
	c := count{5, 6}
	(*iface)(unsafe.Pointer(&v)).data = unsafe.Pointer(&c)
	fmt.Println("int over struct", v)

	var w any = first{1}
	p := &pair{first{5}, 6}
	(*iface)(unsafe.Pointer(&w)).data = unsafe.Pointer(p)
	fmt.Println("struct over outer, pointer", w)

	var u any = first{1}
	(*iface)(unsafe.Pointer(&u)).data = unsafe.Pointer(&c)
	fmt.Println("struct over other struct", u)

	var x any = wide{1, 2}
	(*iface)(unsafe.Pointer(&x)).data = unsafe.Pointer(&c)
	fmt.Println("same layout", x)

	two := [2]int32{0, 1 << 30}
	var f any = 1.5
	f = *(*float64)(unsafe.Pointer(&two))
	fmt.Println(f)
	n := uint8(1)
	f = *(*bool)(unsafe.Pointer(&n))
	fmt.Println(f)
}
