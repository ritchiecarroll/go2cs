package main

import (
	"fmt"
	"unsafe"
)

type Handle uintptr
type Console Handle

type box struct {
	pad int32
	h   Handle
}

func word(p unsafe.Pointer) uintptr { return uintptr(p) }

func param(h Handle) uintptr { return word(*(*unsafe.Pointer)(unsafe.Pointer(&h))) }

func through(h *Handle) uintptr { return word(*(*unsafe.Pointer)(unsafe.Pointer(h))) }

func main() {
	var u uintptr = 41
	fmt.Println("uintptr", word(*(*unsafe.Pointer)(unsafe.Pointer(&u))))

	var h Handle = 42
	p := *(*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println("variable", uintptr(p), word(p) == 42)

	b := &box{1, 43}
	v := box{2, 44}
	fmt.Println("field", word(*(*unsafe.Pointer)(unsafe.Pointer(&b.h))), word(*(*unsafe.Pointer)(unsafe.Pointer(&v.h))))

	s := []Handle{45, 46}
	a := [2]Handle{47, 48}
	fmt.Println("element", word(*(*unsafe.Pointer)(unsafe.Pointer(&s[1]))), word(*(*unsafe.Pointer)(unsafe.Pointer(&a[1]))))

	fmt.Println("pointer", through(&h), through(&b.h), through(&s[0]))
	fmt.Println("parameter", param(49))

	var c Console = 50
	fmt.Println("defined over defined", word(*(*unsafe.Pointer)(unsafe.Pointer(&c))))

	h = 0
	fmt.Println("zero is nil", *(*unsafe.Pointer)(unsafe.Pointer(&h)) == nil)

	// The way back.
	h = 51
	p = *(*unsafe.Pointer)(unsafe.Pointer(&h))
	fmt.Println("back", *(*Handle)(unsafe.Pointer(&p)), *(*uintptr)(unsafe.Pointer(&p)), *(*Console)(unsafe.Pointer(&p)))
}
