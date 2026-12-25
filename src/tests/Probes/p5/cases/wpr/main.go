package main

import (
	"fmt"
	"time"
	"unsafe"
)

var sink uintptr
var hit int

func timed(name string, f func(n int)) {
	best := int64(1 << 62)
	for range 7 {
		t := time.Now()
		f(20000)
		if d := time.Since(t).Nanoseconds(); d < best {
			best = d
		}
	}
	println(name, best/2000, "tenths of ns")
}

func number(b []byte) uintptr { return uintptr(unsafe.Pointer(&b[0])) }

func anyOverlap(x, y []byte) bool {
	return len(x) > 0 && len(y) > 0 &&
		uintptr(unsafe.Pointer(&x[0])) <= uintptr(unsafe.Pointer(&y[len(y)-1])) &&
		uintptr(unsafe.Pointer(&y[0])) <= uintptr(unsafe.Pointer(&x[len(x)-1]))
}

func main() {
	buf := make([]byte, 4096)
	big := make([]byte, 1<<20)
	other := make([]byte, 4096)
	words := make([]uint64, 512)
	timed("one element", func(n int) {
		for range n {
			sink += uintptr(unsafe.Pointer(&buf[7]))
		}
	})
	timed("elements in turn", func(n int) {
		for i := range n {
			sink += uintptr(unsafe.Pointer(&buf[i&4095]))
		}
	})
	timed("elements of 1 MB", func(n int) {
		for i := range n {
			sink += uintptr(unsafe.Pointer(&big[i*37&(1<<20-1)]))
		}
	})
	timed("uint64 elements", func(n int) {
		for i := range n {
			sink += uintptr(unsafe.Pointer(&words[i&511]))
		}
	})
	timed("by a function", func(n int) {
		for range n {
			sink += number(buf)
		}
	})
	timed("returned pointer", func(n int) {
		for i := range n {
			p := unsafe.Pointer(&buf[i&4095])
			sink += uintptr(p)
		}
	})
	timed("overlap check", func(n int) {
		for range n {
			if anyOverlap(buf, other) {
				hit++
			}
		}
	})
	timed("new buffer each", func(n int) {
		for range n {
			b := make([]byte, 64)
			sink += uintptr(unsafe.Pointer(&b[0]))
		}
	})
	timed("sum in one expression", func(n int) {
		for i := range n {
			sink += uintptr(*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(i&4095))))
		}
	})
	fmt.Println("done", hit)
}
