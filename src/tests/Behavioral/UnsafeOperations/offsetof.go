package main

import (
	"fmt"
	"unsafe"
)

type offBase struct {
	b byte
	n int32
	s string
}

type offMid struct {
	x int16
	offBase
}

type offBox[K any] struct {
	k K
	offMid
	z byte
}

type offPair[A, B any] struct {
	a A
	b B
	c byte
}

// In generic code Offsetof is not a constant. A promoted field's offset counts from the struct named in the operand,
// not from the embedded struct that declares it.
func showBox[K any](d *offBox[K]) {
	fmt.Println(unsafe.Offsetof(d.k), unsafe.Offsetof(d.offMid), unsafe.Offsetof(d.offBase), unsafe.Offsetof(d.n), unsafe.Offsetof(d.s), unsafe.Offsetof(d.z))
	fmt.Println(unsafe.Offsetof(d.offMid.n), unsafe.Offsetof((d.offMid.offBase.s)), 2*unsafe.Offsetof(d.n))
}

func showPair[A, B any](p offPair[A, B]) {
	fmt.Println(unsafe.Offsetof(p.a), unsafe.Offsetof(p.b), unsafe.Offsetof(p.c))
}

func offsets() {
	showBox(&offBox[int]{})
	showBox(&offBox[byte]{})
	showBox(&offBox[string]{})
	showPair(offPair[byte, string]{})
	showPair(offPair[int32, []int]{})
	showPair(offPair[bool, int64]{})
}
