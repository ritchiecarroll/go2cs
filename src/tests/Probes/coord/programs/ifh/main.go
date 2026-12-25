package main

import (
	"fmt"
	"strconv"
	"unsafe"
)

type iface struct{ itab, word unsafe.Pointer }

type value interface{ String() string }

type number float64

func (n number) String() string { return strconv.FormatFloat(float64(n), 'g', -1, 64) }

type allocator struct {
	page    []float64
	scratch value
	header  *iface
}

func newAllocator() *allocator {
	al := &allocator{}
	al.scratch = number(0)
	al.header = (*iface)(unsafe.Pointer(&al.scratch))
	return al
}

func (al *allocator) box(v float64) value {
	if cap(al.page) == len(al.page) {
		al.page = make([]float64, 0, 32)
	}
	al.page = append(al.page, v)
	al.header.word = unsafe.Pointer(&al.page[len(al.page)-1])
	return al.scratch
}

func main() {
	al := newAllocator()
	a, b := al.box(144), al.box(2584)
	fmt.Println(a, b)
	var s value = number(0)
	for i := range 100 {
		s = al.box(float64(s.(number)) + float64(i+1))
	}
	fmt.Println(s, a, b)
}
