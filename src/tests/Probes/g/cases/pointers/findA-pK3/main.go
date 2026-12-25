package main

import (
	"fmt"
	"unsafe"
)

type pkgKey struct {
	a uint64
	b uint32
	c uint16
	d [2]byte
}

type genKey struct {
	a uint64
	b uint32
	c uint16
	d [2]byte
}

type valKey struct {
	a uint64
	b uint32
	c uint16
	d [2]byte
}

type nested struct {
	k valKey
	n int
}

func bytesOf[T any](p *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
}

func use(d [2]byte) int { return int(d[0]) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
}

func main() {
	try("local", func() {
		type key struct {
			hi, lo uint64
			tag    [4]byte
		}
		k := key{1, 2, [4]byte{3, 4, 5, 6}}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 20)
		fmt.Println("local", b[16:], k.tag[1])
	})
	try("package level, direct cast, indexed", func() {
		k := pkgKey{1, 2, 3, [2]byte{4, 5}}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 16)
		fmt.Println("package level", b[12:], k.d[1])
	})
	try("generic helper only", func() {
		k := genKey{1, 2, 3, [2]byte{4, 5}}
		fmt.Println("generic", bytesOf(&k)[12:], k.d[1])
	})
	try("array used as a value", func() {
		k := valKey{1, 2, 3, [2]byte{4, 5}}
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 16)
		fmt.Println("value", b[12:], use(k.d))
	})
}
