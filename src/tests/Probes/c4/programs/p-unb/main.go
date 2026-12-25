package main

import (
	"fmt"
	"math"
	"unsafe"
)

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

const maxUintptr = 1 << 63

func main() {
	var p [10]byte
	p1 := unsafe.Pointer(&p[1])
	neg, big := -1, uint64(math.MaxUint64)
	try("add", func() any { return unsafe.Add(p1, 1) == unsafe.Pointer(&p[2]) })
	try("add neg", func() any { return unsafe.Add(p1, -1) == unsafe.Pointer(&p[0]) })
	s := unsafe.Slice(&p[0], len(p))
	try("slice", func() any { return &s[0] == &p[0] && len(s) == 10 && cap(s) == 10 })
	try("slice nil", func() any { return unsafe.Slice((*int)(nil), 0) == nil })
	try("slice nil 1", func() any { return len(unsafe.Slice((*int)(nil), 1)) })
	try("slice neg", func() any { return len(unsafe.Slice(new(byte), neg)) })
	try("slice big", func() any { return len(unsafe.Slice(new(byte), big)) })
	try("slice max/8", func() any { return len(unsafe.Slice(new(uint64), uint64(maxUintptr/4))) })
	last := (*byte)(unsafe.Pointer(^uintptr(0)))
	try("last 1", func() any { return len(unsafe.Slice(last, 1)) })
	try("last 2", func() any { return len(unsafe.Slice(last, 2)) })
	try("string", func() any { return unsafe.String(&p[0], len(p)) == string(p[:]) })
	try("string empty", func() any { return unsafe.String(nil, 0) == "" })
	try("string nil 1", func() any { return len(unsafe.String(nil, 1)) })
	try("string neg", func() any { return len(unsafe.String(new(byte), neg)) })
	try("string big", func() any { return len(unsafe.String(new(byte), big)) })
	try("string last 1", func() any { return len(unsafe.String(last, 1)) })
	try("string last 2", func() any { return len(unsafe.String(last, 2)) })
	str, b := "string", []byte("slice")
	try("stringdata", func() any { return string(unsafe.Slice(unsafe.StringData(str), len(str))) == str })
	try("slicedata", func() any { return unsafe.String(unsafe.SliceData(b), len(b)) == string(b) })
}
