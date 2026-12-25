package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

var keep [][]byte

func aligned(n int) unsafe.Pointer {
	buf := make([]byte, n+63)
	return unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)
}

func main() {
	bad := 0
	for i := range 200 {
		for range 50 {
			_ = make([]byte, 1000)
		}
		at := aligned(256)
		p := (*[256]byte)(at)
		for j := range p {
			p[j] = byte(i)
		}
		runtime.GC()
		for k := range 100 {
			q := make([]byte, 300)
			for j := range q {
				q[j] = byte(k + 100)
			}
			keep = append(keep, q)
		}
		for j := range p {
			if p[j] != byte(i) {
				bad++
				break
			}
		}
	}
	fmt.Println("bad", bad)
}
