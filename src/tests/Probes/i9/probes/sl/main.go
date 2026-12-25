package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func strlen(p uintptr) int {
	n := 0
	for {
		b := unsafe.Slice((*byte)(unsafe.Pointer(p)), 4096-p%4096)
		for i, c := range b {
			if c == 0 {
				return n + i
			}
		}
		n += len(b)
		p += uintptr(len(b))
	}
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

type T struct {
	n    int32
	name [12]byte
}

var g = [8]byte{'g', 'l', 'o', 'b'}

func main() {
	small := []byte("hello\x00zz")
	big := make([]byte, 16384)
	copy(big, "in a big buffer\x00")
	str := "constant\x00"
	t := &T{name: [12]byte{'n', 'a', 'm', 'e'}}
	local := [6]byte{'l', 'o', 'c'}
	k32 := syscall.NewLazyDLL("kernel32.dll")
	c, _, _ := k32.NewProc("VirtualAlloc").Call(0, 8192, 0x3000, 4)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(c)), 64), "c memory\x00")
	try("C memory", func() string { return fmt.Sprint(strlen(c)) })
	try("C memory, near the end", func() string { copy(unsafe.Slice((*byte)(unsafe.Pointer(c+8190-10)), 5), "tail\x00"); return fmt.Sprint(strlen(c + 8180)) })
	try("small slice", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&small[0])))) })
	try("big slice", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&big[0])))) })
	try("string constant", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(unsafe.StringData(str))))) })
	try("struct field", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&t.name)))) })
	try("struct field, element", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&t.name[0])))) })
	try("local array", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&local[0])))) })
	try("global array", func() string { return fmt.Sprint(strlen(uintptr(unsafe.Pointer(&g[0])))) })
}
