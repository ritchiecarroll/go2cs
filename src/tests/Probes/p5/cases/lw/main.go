package main

import (
	"fmt"
	"unsafe"
)

type iface struct{ itab, word unsafe.Pointer }

type value interface{ String() string }

type number float64

func (n number) String() string { return fmt.Sprint(float64(n)) }

type words struct {
	page    []float64
	scratch value
	header  *iface
}

func (w *words) box(n number) value {
	w.page = append(w.page, float64(n))
	w.header.word = unsafe.Pointer(&w.page[len(w.page)-1])
	return w.scratch
}

func main() {
	w := &words{page: make([]float64, 0, 8), scratch: number(0)}
	w.header = (*iface)(unsafe.Pointer(&w.scratch))
	a, b := w.box(144), w.box(2584)
	fmt.Println(a, b)
}
