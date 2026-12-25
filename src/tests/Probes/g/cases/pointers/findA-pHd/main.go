package main

import (
	"fmt"
	"unsafe"
)

type Hdr struct {
	tag byte
	pad [3]byte
	n   int32
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
}

func main() {
	hd := &Hdr{tag: 7, n: 5}
	b := &hd.pad[2]
	try("rounded down", func() {
		start := (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(b)) &^ 3))
		fmt.Println("rounded down", start == hd, start.tag)
		fmt.Println("its later field", start.n)
	})
	var m [3][4]int
	for i := range m {
		for j := range m[i] {
			m[i][j] = 10*i + j
		}
	}
	try("flat", func() {
		s := 0
		for i := 0; i < 12; i++ {
			s += *(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), i*8))
		}
		fmt.Println("flat", s)
	})
	try("row by row", func() {
		s := 0
		for i := range m {
			p := unsafe.Pointer(&m[i][0])
			for j := 0; j < len(m[i]); j++ {
				s += *(*int)(unsafe.Add(p, j*8))
			}
		}
		fmt.Println("row by row", s)
	})
	try("one array", func() {
		var f [3 * 4]int
		for i := range f {
			*(*int)(unsafe.Add(unsafe.Pointer(&f[0]), i*8)) = i
		}
		fmt.Println("one array", f[1*4+2])
	})
}
