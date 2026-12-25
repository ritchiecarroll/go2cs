package main

import (
	"fmt"
	"unsafe"
)

type Handle uintptr

type box struct{ h Handle }

func value(p unsafe.Pointer) uintptr { return uintptr(p) }

func main() {
	var h uintptr = 42
	p := *(*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println("local uintptr", uintptr(p))

	var d Handle = 43
	fmt.Println("argument, defined type", value(*(*unsafe.Pointer)(unsafe.Pointer(&d))))

	b := &box{44}
	fmt.Println("field", value(*(*unsafe.Pointer)(unsafe.Pointer(&b.h))))

	s := []uintptr{45, 46}
	fmt.Println("element", value(*(*unsafe.Pointer)(unsafe.Pointer(&s[1]))))

	q := (*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println("in two steps", value(*q))

	fmt.Println("as uintptr", *(*uintptr)(unsafe.Pointer(&d)))
}
