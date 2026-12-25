package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type T = int

type rec struct {
	n int
	w T
}

var sink []byte

func alloc() {
	for range 200 {
		sink = make([]byte, 4096)
	}
	runtime.GC()
}

func try(name string, f func(i int) (T, T)) {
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
	try("element, address taken", func(i int) (T, T) {
		a := make([]T, 64)
		a[3] = T(i)
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		return *(*T)(unsafe.Pointer(u)), a[3]
	})
	try("element, pointer kept", func(i int) (T, T) {
		a := make([]T, 64)
		a[3] = T(i)
		p := &a[3]
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*T)(unsafe.Pointer(u)), *p
	})
	try("variable, address taken", func(i int) (T, T) {
		x := T(i)
		u := uintptr(unsafe.Pointer(&x))
		alloc()
		return *(*T)(unsafe.Pointer(u)), x
	})
	try("variable, pointer kept", func(i int) (T, T) {
		p := new(T)
		*p = T(i)
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*T)(unsafe.Pointer(u)), *p
	})
	try("field, address taken", func(i int) (T, T) {
		r := &rec{w: T(i)}
		u := uintptr(unsafe.Pointer(&r.w))
		alloc()
		return *(*T)(unsafe.Pointer(u)), r.w
	})
	try("field, struct's number and offset", func(i int) (T, T) {
		r := &rec{w: T(i)}
		u := uintptr(unsafe.Pointer(r)) + unsafe.Offsetof(r.w)
		alloc()
		return *(*T)(unsafe.Pointer(u)), r.w
	})
	try("pinned", func(i int) (T, T) {
		a := make([]T, 64)
		a[3] = T(i)
		var pin runtime.Pinner
		pin.Pin(&a[3])
		defer pin.Unpin()
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		return *(*T)(unsafe.Pointer(u)), a[3]
	})
	try("pinned variable", func(i int) (T, T) {
		p := new(T)
		*p = T(i)
		var pin runtime.Pinner
		pin.Pin(p)
		defer pin.Unpin()
		u := uintptr(unsafe.Pointer(p))
		alloc()
		return *(*T)(unsafe.Pointer(u)), *p
	})
	try("pointer word", func(i int) (T, T) {
		a := make([]T, 64)
		a[3] = T(i)
		u := unsafe.Pointer(&a[3])
		alloc()
		return *(*T)(u), a[3]
	})
	try("store", func(i int) (T, T) {
		a := make([]T, 64)
		u := uintptr(unsafe.Pointer(&a[3]))
		alloc()
		*(*T)(unsafe.Pointer(u)) = T(i)
		return a[3], T(i)
	})
	try("range of numbers", func(i int) (T, T) {
		a := make([]T, 64)
		a[5] = T(i)
		u := uintptr(unsafe.Pointer(&a[0]))
		alloc()
		return *(*T)(unsafe.Pointer(u + 5*unsafe.Sizeof(a[0]))), a[5]
	})
	try("one expression", func(i int) (T, T) {
		r := &rec{w: T(i)}
		q := (*T)(unsafe.Pointer(uintptr(unsafe.Pointer(r)) + unsafe.Offsetof(r.w)))
		alloc()
		return *q, r.w
	})
}
