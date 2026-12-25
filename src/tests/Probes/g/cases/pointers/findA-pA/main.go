package main

import (
	"fmt"
	"unsafe"
)

type Words [2]uint32

type st struct {
	k   int32
	arr [4]byte
	s   string
}

type flat struct {
	k   int32
	arr [4]byte
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	try("array", func() {
		var a [4]byte
		s := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)
		s[1] = 9
		a[2] = 8
		fmt.Println("array", a, s, len(s), cap(s), &s[0] == &a[0])
	})
	try("part", func() {
		var a [4]byte
		unsafe.Slice((*byte)(unsafe.Pointer(&a)), 2)[1] = 9
		fmt.Println("part", a)
	})
	try("window", func() {
		bs := []byte{1, 2, 3, 4}
		unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 2)[0] = 9
		fmt.Println("window", bs)
	})
	try("defined", func() {
		var w Words
		unsafe.Slice((*uint32)(unsafe.Pointer(&w)), 2)[1] = 9
		fmt.Println("defined", w)
	})
	try("field", func() {
		x := st{k: 1, s: "s"}
		unsafe.Slice((*byte)(unsafe.Pointer(&x.arr)), 4)[1] = 9
		fmt.Println("field in a struct with a string", x.arr)
	})
	try("flat field", func() {
		x := flat{k: 1}
		unsafe.Slice((*byte)(unsafe.Pointer(&x.arr)), 4)[1] = 9
		fmt.Println("field in a flat struct", x.arr)
	})
	try("element", func() {
		var g [2][4]byte
		unsafe.Slice((*byte)(unsafe.Pointer(&g[1])), 4)[1] = 9
		fmt.Println("array element", g)
	})
	try("bytes", func() {
		pair := [2]uint32{0, 0}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&pair)), 8)
		for i := range b {
			b[i] = 1
		}
		pair[1] = 0
		fmt.Println("bytes of words", pair, b[0], b[4])
	})
	try("words", func() {
		var b [8]byte
		unsafe.Slice((*uint32)(unsafe.Pointer(&b)), 2)[1] = 0x01010101
		fmt.Println("words of bytes", b)
	})
	try("scalar", func() {
		x := uint32(0)
		unsafe.Slice((*byte)(unsafe.Pointer(&x)), 4)[3] = 1
		fmt.Println("bytes of a scalar", x)
	})
	try("scalar1", func() {
		x := uint32(0)
		unsafe.Slice((*byte)(unsafe.Pointer(&x)), 1)[0] = 1
		fmt.Println("one byte of a scalar", x)
	})
	try("flat struct", func() {
		x := struct{ a, b uint32 }{}
		unsafe.Slice((*byte)(unsafe.Pointer(&x)), 8)[4] = 1
		fmt.Println("bytes of a struct", x)
	})
	try("elements", func() {
		us := []uint32{0, 0}
		unsafe.Slice((*byte)(unsafe.Pointer(&us[0])), 8)[4] = 1
		fmt.Println("bytes of elements", us)
	})
	try("strings", func() {
		ss := [2]string{"a", "b"}
		unsafe.Slice((*string)(unsafe.Pointer(&ss)), 2)[1] = "z"
		fmt.Println("strings", ss)
	})
}
