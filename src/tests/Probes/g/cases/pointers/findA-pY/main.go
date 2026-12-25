package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

func churn(n int) {
	var keep [][]byte
	for i := 0; i < n; i++ {
		b := make([]byte, 700)
		if i%5 == 0 {
			keep = append(keep, b)
		}
	}
	runtime.GC()
	runtime.GC()
	runtime.KeepAlive(keep)
}

// aligned is the usual way to get memory at a 64-byte boundary: go vet accepts it, and unsafe's rules name &^.
func aligned(n int) ([]byte, unsafe.Pointer) {
	buf := make([]byte, n+63)
	return buf, unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)
}

func main() {
	a := [4]int{1, 2, 3, 4}
	p := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 9) &^ 7))
	q := (*int)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	fmt.Println("rounded", *p, p == q, map[*int]int{q: 1}[p], p == &a[1], map[*int]int{&a[1]: 1}[p])

	wrong := 0
	for i := 0; i < 200; i++ {
		for j := 0; j < i%7; j++ {
			_ = make([]byte, 300)
		}
		buf, at := aligned(256)
		churn(50)
		w := (*[256]byte)(at)
		for k := range w {
			w[k] = byte(k + i)
		}
		churn(50)
		off := -1
		for k := range buf {
			if uintptr(unsafe.Pointer(&buf[k]))&63 == 0 {
				off = k
				break
			}
		}
		sum := 0
		for k := 0; k < 256; k++ {
			if off < 0 || off+k >= len(buf) || buf[off+k] != byte(k+i) {
				sum++
			}
		}
		if sum != 0 {
			wrong++
		}
	}
	fmt.Println("aligned buffers written wrong", wrong)
}
