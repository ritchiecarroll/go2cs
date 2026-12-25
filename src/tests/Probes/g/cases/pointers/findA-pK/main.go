package main

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

type key struct {
	a uint64
	b uint32
	c uint16
	d [2]byte
}

type named struct {
	n int
	s string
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
	k := key{1, 2, 3, [2]byte{4, 5}}
	try("struct with an array", func() {
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), unsafe.Sizeof(k))
		fmt.Println("struct with an array", b)
	})
	try("array view of it", func() {
		b := (*[16]byte)(unsafe.Pointer(&k))[:]
		fmt.Println("array view of it", b)
	})
	try("slice of them", func() {
		ks := []key{k, k}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&ks[0])), 32)
		fmt.Println("slice of them", b[16:])
	})
	try("struct with a string", func() {
		x := named{1, "s"}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&x)), 8)
		fmt.Println("struct with a string", b)
	})
	try("pointer variable", func() {
		p := &k
		b := unsafe.Slice((*byte)(unsafe.Pointer(&p)), 8)
		fmt.Println("pointer variable", len(b))
	})
	try("write the fields", func() {
		var b [16]byte
		binary.LittleEndian.PutUint64(b[0:], k.a)
		binary.LittleEndian.PutUint32(b[8:], k.b)
		binary.LittleEndian.PutUint16(b[12:], k.c)
		copy(b[14:], k.d[:])
		fmt.Println("write the fields", b)
	})
	try("binary.Append", func() {
		b, err := binary.Append(nil, binary.LittleEndian, struct {
			A uint64
			B uint32
			C uint16
			D [2]byte
		}{k.a, k.b, k.c, k.d})
		fmt.Println("binary.Append", b, err)
	})
}
