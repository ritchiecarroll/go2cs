package main

import (
	"fmt"
	"unsafe"

	spl "go/namedunsafeptr"
)

// Foreign2 is a defined type over another package's defined type over unsafe.Pointer.
type Foreign2 spl.Ptr

func foreignArm() {
	n := 5
	var z Foreign2
	f := Foreign2(unsafe.Pointer(&n))
	s := spl.Ptr(f)
	g := Foreign2(s)
	fmt.Println("foreign2", z == nil, f != nil, g == f, spl.ReadInt(s, 1), *(*int)(unsafe.Pointer(g)))
}
