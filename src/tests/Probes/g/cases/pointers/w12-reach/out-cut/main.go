package main

import (
	"fmt"
	"unsafe"
)

type A [4]byte
type P unsafe.Pointer

var pkgArr [8]byte
var pkgView = (*[8]byte)(unsafe.Pointer(&pkgArr))[1:3]

func main() {
	var a A
	q := &[4]byte{1, 2, 3, 4}
	s1 := (*[4]byte)(&a)[1:3]
	s2 := (*[4]byte)(q)[1:3]
	s3 := (*[4]byte)(unsafe.Pointer(&a))[1:3]
	s4 := (*A)(q)[0:2]
	s1[0], s2[0], s3[1], s4[1] = 9, 8, 7, 6
	var words [2]unsafe.Pointer
	m := (*[2]unsafe.Pointer)(P(unsafe.Pointer(&words)))[:1]
	_ = m
	fmt.Println(a, *q, len(pkgView))
}
