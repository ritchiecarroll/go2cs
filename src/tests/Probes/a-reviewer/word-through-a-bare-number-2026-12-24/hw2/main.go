// Loads and stores of one word through a bare number, after the program has taken the number of a pointer variable.
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type S struct {
	a, b, c uintptr
}

type SP struct {
	a uintptr
	p unsafe.Pointer
	c uintptr
}

var hide = func(x uintptr) uintptr { return x ^ 0 }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func word(n uintptr) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(n)) }

func main() {
	x := 42
	keep := make([]uintptr, 8)

	try("01 numbers-before-any-note load", func() string {
		w := make([]uintptr, 4)
		w[1] = 0x1000
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		return fmt.Sprint(uintptr(*word(n + 8)))
	})
	try("02 the find: load", func() string {
		pv := unsafe.Pointer(&x)
		n := hide(uintptr(unsafe.Pointer(&pv)))
		return fmt.Sprint(*(*int)(*word(n)))
	})
	try("03 the find: store", func() string {
		pv := unsafe.Pointer(&x)
		y := 7
		n := hide(uintptr(unsafe.Pointer(&pv)))
		*word(n) = unsafe.Pointer(&y)
		return fmt.Sprint(*(*int)(pv))
	})
	try("04 slice of numbers: load", func() string {
		w := make([]uintptr, 4)
		w[1] = 0x1000
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		return fmt.Sprint(uintptr(*word(n + 8)))
	})
	try("05 slice of numbers: store nil", func() string {
		w := []uintptr{1, 2, 3, 4}
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		*word(n + 16) = nil
		return fmt.Sprint(w)
	})
	try("06 struct of numbers, interior: load", func() string {
		s := &S{0x100, 0x200, 0x300}
		n := hide(uintptr(unsafe.Pointer(s)))
		return fmt.Sprint(uintptr(*word(n + unsafe.Offsetof(s.b))))
	})
	try("07 struct with a pointer, number field: load", func() string {
		s := &SP{a: 0x100, p: unsafe.Pointer(&x), c: 0x300}
		n := hide(uintptr(unsafe.Pointer(&s.c)))
		return fmt.Sprint(uintptr(*word(n)))
	})
	try("08 struct with a pointer, pointer field: load", func() string {
		s := &SP{a: 0x100, p: unsafe.Pointer(&x), c: 0x300}
		n := hide(uintptr(unsafe.Pointer(&s.p)))
		return fmt.Sprint(*(*int)(*word(n)))
	})
	try("09 pinned slice of numbers: load", func() string {
		w := make([]uintptr, 4)
		w[2] = 0x2000
		var pin runtime.Pinner
		pin.Pin(&w[0])
		defer pin.Unpin()
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		return fmt.Sprint(uintptr(*word(n + 16)))
	})
	try("10 pinned slice of numbers: store nil", func() string {
		w := []uintptr{1, 2, 3, 4}
		var pin runtime.Pinner
		pin.Pin(&w[0])
		defer pin.Unpin()
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		*word(n + 8) = nil
		return fmt.Sprint(w)
	})
	try("11 atomic load through the number of numbers", func() string {
		w := make([]uintptr, 4)
		w[1] = 0x3000
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		return fmt.Sprint(uintptr(atomic.LoadPointer(word(n + 8))))
	})
	try("12 atomic store through the number of numbers", func() string {
		w := []uintptr{1, 2, 3, 4}
		n := hide(uintptr(unsafe.Pointer(&w[0])))
		atomic.StorePointer(word(n+8), nil)
		return fmt.Sprint(w)
	})
	try("13 array of bytes, word inside: load", func() string {
		var b [32]byte
		b[8] = 0x10
		n := hide(uintptr(unsafe.Pointer(&b[0])))
		return fmt.Sprint(uintptr(*word(n + 8)))
	})
	try("14 slice of pointers, element: load", func() string {
		ps := []unsafe.Pointer{nil, unsafe.Pointer(&x), nil}
		n := hide(uintptr(unsafe.Pointer(&ps[0])))
		return fmt.Sprint(*(*int)(*word(n + 8)))
	})
	try("15 the typed way stays: pointer variable", func() string {
		pv := unsafe.Pointer(&x)
		q := (*unsafe.Pointer)(unsafe.Pointer(&pv))
		return fmt.Sprint(*(*int)(*q))
	})
	try("16 one expression, no stored number: slice of numbers", func() string {
		w := []uintptr{1, 0x4000, 3}
		q := (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&w[0]), 8))
		return fmt.Sprint(uintptr(*q))
	})
	try("17 global word: load", func() string {
		n := hide(uintptr(unsafe.Pointer(&gw[0])))
		return fmt.Sprint(uintptr(*word(n + 8)))
	})
	try("18 uintptr variable: load", func() string {
		v := uintptr(0x5000)
		n := hide(uintptr(unsafe.Pointer(&v)))
		return fmt.Sprint(uintptr(*word(n)))
	})
	try("19 one expression, uintptr spelling: slice of numbers", func() string {
		w := []uintptr{1, 0x7000, 3}
		q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&w[0])) + 8))
		return fmt.Sprint(uintptr(*q))
	})
	try("20 one expression, uintptr spelling: struct of numbers", func() string {
		s := &S{0x100, 0x200, 0x300}
		q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.c)))
		return fmt.Sprint(uintptr(*q))
	})
	try("21 one expression, uintptr spelling: store", func() string {
		w := []uintptr{1, 2, 3}
		*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&w[0])) + 8)) = nil
		return fmt.Sprint(w)
	})
	try("22 two statements, no function between: slice of numbers", func() string {
		w := []uintptr{1, 0x8000, 3}
		n := uintptr(unsafe.Pointer(&w[0]))
		q := (*unsafe.Pointer)(unsafe.Pointer(n + 8))
		return fmt.Sprint(uintptr(*q))
	})
	try("23 a loop over the words of a buffer by number", func() string {
		w := []uintptr{0x10, 0x20, 0x30, 0x40}
		base := uintptr(unsafe.Pointer(&w[0]))
		sum := uintptr(0)
		for i := uintptr(0); i < 4; i++ {
			sum += uintptr(*(*unsafe.Pointer)(unsafe.Pointer(base + i*8)))
		}
		return fmt.Sprint(sum)
	})
	runtime.KeepAlive(keep)
}

var gw = [4]uintptr{1, 0x6000, 3, 4}
