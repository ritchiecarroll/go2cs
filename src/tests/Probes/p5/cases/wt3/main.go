package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type rec struct {
	n int
	w uintptr
}

var sink []byte

func alloc() {
	for range 200 {
		sink = make([]byte, 4096)
	}
	runtime.GC()
}

func try(name string, f func(i int) (uintptr, uintptr)) {
	wrong, refused := 0, 0
	for i := range 200 {
		func() {
			defer func() {
				if recover() != nil {
					refused++
				}
			}()
			got, want := f(i)
			if got != want {
				wrong++
			}
		}()
	}
	fmt.Println(name, "wrong", wrong, "refused", refused)
}

func main() {
	try("element, address taken", func(i int) (uintptr, uintptr) {
		a := make([]uintptr, 64)
		a[3] = uintptr(i)
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), a[3]
	})
	try("element, pointer kept", func(i int) (uintptr, uintptr) {
		a := make([]uintptr, 64)
		a[3] = uintptr(i)
		p := &a[3]
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), *p
	})
	try("variable, address taken", func(i int) (uintptr, uintptr) {
		x := uintptr(i)
		u := uintptr(unsafe.Pointer(&x))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), x
	})
	try("variable, pointer kept", func(i int) (uintptr, uintptr) {
		p := new(uintptr)
		*p = uintptr(i)
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), *p
	})
	try("field, address taken", func(i int) (uintptr, uintptr) {
		r := &rec{w: uintptr(i)}
		u := uintptr(unsafe.Pointer(&r.w))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), r.w
	})
	try("field, struct's number and offset", func(i int) (uintptr, uintptr) {
		r := &rec{w: uintptr(i)}
		u := uintptr(unsafe.Pointer(r)) + unsafe.Offsetof(r.w)
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), r.w
	})
	try("pinned", func(i int) (uintptr, uintptr) {
		a := make([]uintptr, 64)
		a[3] = uintptr(i)
		var pin runtime.Pinner
		pin.Pin(&a[3])
		defer pin.Unpin()
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), a[3]
	})
	try("pinned variable", func(i int) (uintptr, uintptr) {
		p := new(uintptr)
		*p = uintptr(i)
		var pin runtime.Pinner
		pin.Pin(p)
		defer pin.Unpin()
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*uintptr)(unsafe.Pointer(u)), *p
	})
	try("pointer word", func(i int) (uintptr, uintptr) {
		a := make([]uintptr, 64)
		a[3] = uintptr(i)
		u := unsafe.Pointer(&a[3])
		alloc()
		return *(*uintptr)(u), a[3]
	})
	try("store", func(i int) (uintptr, uintptr) {
		a := make([]uintptr, 64)
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		*(*uintptr)(unsafe.Pointer(u)) = uintptr(i)
		return a[3], uintptr(i)
	})
	try("one expression", func(i int) (uintptr, uintptr) {
		r := &rec{w: uintptr(i)}
		q := (*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(r)) + unsafe.Offsetof(r.w)))
		alloc()
		return *q, r.w
	})
}
