package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type D [4]byte
type Named struct{ S string }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func fill(p *[4]byte) { p[1] = 'z' }

func main() {
	k := uint64(0x4847464544434241)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	try("slice to array", func() {
		p := (*[4]byte)(b)
		p[0] = 'Q'
		q := (*[4]byte)(b[4:])
		q[3] = 'R'
		fmt.Println("slice to array", string(b), len(p), *q, &p[0] == &b[0])
	})
	try("defined", func() {
		d := (*D)(b)
		d[1] = 'S'
		fmt.Println("defined", string(b), *d)
	})
	try("range", func() {
		n := 0
		for i, x := range (*[4]byte)(b) {
			n += i * int(x)
		}
		for range (*[4]byte)(b) {
			n++
		}
		fmt.Println("range", n, [4]byte(b))
	})
	try("element", func() {
		p := (*[4]byte)(unsafe.Pointer(&b[2]))
		p[0] = 'T'
		fmt.Println("element", string(b), *p, p[1:3])
	})
	try("whole", func() {
		p := (*[4]byte)(b)
		*p = [4]byte{'1', '2', '3', '4'}
		v := *p
		v[0] = 'x'
		s := p[1:3]
		s[0] = '5'
		fill(p)
		copy(p[2:], "yz")
		fmt.Println("whole", string(b), v, s, len(s), cap(s), *p == [4]byte{'1', 'z', 'y', 'z'})
	})
	try("array int8", func() {
		var a [8]byte
		i := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8)
		p := (*[4]int8)(i)
		p[0] = -1
		fmt.Println("array int8", a)
	})
	try("strings", func() {
		a := [2]string{"a", "b"}
		n := unsafe.Slice((*Named)(unsafe.Pointer(&a)), 2)
		n[1].S = "z"
		fmt.Println("strings", a)
	})
	try("gc", func() {
		p := (*[4]byte)(unsafe.Slice((*byte)(unsafe.Pointer(new(uint64))), 8))
		p[3] = 7
		runtime.GC()
		_ = make([]byte, 1<<20)
		runtime.GC()
		fmt.Println("gc", *p, uintptr(unsafe.Pointer(p))%8)
	})
}
