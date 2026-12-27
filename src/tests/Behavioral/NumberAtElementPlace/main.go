// A number read or written in place at an offset in bytes from an element of a slice or an array of numbers, as frame masks and
// hashes work through bytes a word at a time. It is a place in the array and needs no pointer; a form that keeps the pointer,
// or takes a defined type, goes through one, and both give what Go gives.
package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"
)

const wordSize = int(unsafe.Sizeof(uintptr(0)))

// maskBytes is gorilla/websocket's.
func maskBytes(key [4]byte, pos int, b []byte) int {
	if len(b) < 2*wordSize {
		for i := range b {
			b[i] ^= key[pos&3]
			pos++
		}
		return pos & 3
	}
	if n := int(uintptr(unsafe.Pointer(&b[0]))) % wordSize; n != 0 {
		n = wordSize - n
		for i := range b[:n] {
			b[i] ^= key[pos&3]
			pos++
		}
		b = b[n:]
	}
	var k [wordSize]byte
	for i := range k {
		k[i] = key[(pos+i)&3]
	}
	kw := *(*uintptr)(unsafe.Pointer(&k))
	n := (len(b) / wordSize) * wordSize
	for i := 0; i < n; i += wordSize {
		*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i))) ^= kw
	}
	b = b[n:]
	for i := range b {
		b[i] ^= key[pos&3]
		pos++
	}
	return pos & 3
}

type frame struct {
	head [16]byte
	body []byte
	nums [4]uint64
}

type word uint64
type bytesOf []byte

var trace []string

func log[T any](name string, x T) T { trace = append(trace, name); return x }

func reads(b []byte) {
	fmt.Println("read", *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 4)), *(*uint16)(unsafe.Add(unsafe.Pointer(&b[2]), 1)),
		*(*uint64)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[8])) + 0)), *(*int8)(unsafe.Add(unsafe.Pointer(&b[1]), -1)),
		*(*uint64)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[8])) - 8)) == binary.LittleEndian.Uint64(b))
	fmt.Println(math.Float64frombits(*(*uint64)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 8))) == *(*float64)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 8)))
}

func main() {
	b := make([]byte, 100)
	for i := range b {
		b[i] = byte(i * 7)
	}
	c := append([]byte(nil), b...)
	for pos := range 4 {
		p := maskBytes([4]byte{1, 2, 3, 4}, pos, b[pos:])
		q := pos
		for i := range c[pos:] {
			c[pos+i] ^= [4]byte{1, 2, 3, 4}[q&3]
			q++
		}
		fmt.Println("mask", p == q&3, string(b) == string(c))
	}
	reads(b)

	*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 4)) = 0x01020304
	*(*uint32)(unsafe.Add(unsafe.Pointer(&b[8]), 4)) = 5
	*(*uint32)(unsafe.Add(unsafe.Pointer(&b[8]), 4))++
	*(*int32)(unsafe.Add(unsafe.Pointer(&b[8]), 4)) -= 16
	fmt.Println("store", b[:16])

	x, y := 0, 8
	*(*uint64)(unsafe.Add(unsafe.Pointer(&b[0]), x)), *(*uint64)(unsafe.Add(unsafe.Pointer(&b[0]), y)) = *(*uint64)(unsafe.Add(unsafe.Pointer(&b[0]), y)), *(*uint64)(unsafe.Add(unsafe.Pointer(&b[0]), x))
	fmt.Println("swap", b[:16])

	f := &frame{body: b[16:32]}
	*(*uint64)(unsafe.Add(unsafe.Pointer(&f.head[0]), 8)) = math.MaxUint32
	*(*byte)(unsafe.Add(unsafe.Pointer(&f.nums[1]), 3)) = 1
	*(*uint16)(unsafe.Add(unsafe.Pointer(&f.body[2]), 2)) = 0xffff
	fmt.Println("fields", f.head, f.nums, f.body, b[16:22])

	var local [4]int32
	*(*int64)(unsafe.Add(unsafe.Pointer(&local[1]), 4)) = -1
	other := local
	*(*int64)(unsafe.Add(unsafe.Pointer(&other[0]), 0)) = 3
	fmt.Println("arrays", local, other)

	short := b[40:44:60]
	fmt.Println("past the length", *(*uint64)(unsafe.Add(unsafe.Pointer(&short[0]), 4)) == binary.LittleEndian.Uint64(b[44:]))

	fs := []float64{1.5, 2.5}
	fmt.Println("floats", *(*uint64)(unsafe.Add(unsafe.Pointer(&fs[0]), 8)), *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&fs[1])) + 4)))

	*(*word)(unsafe.Add(unsafe.Pointer(&b[0]), 8)) = 9
	d := bytesOf(b)
	*(*uint32)(unsafe.Add(unsafe.Pointer(&d[0]), 8)) = 10
	fmt.Println("defined", b[8:16])

	*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&log("s", b)[log("i", 4)])) + uintptr(log("n", 4)))) = log("v", uint32(77))
	fmt.Println("order", trace, b[8])

	func() {
		defer func() { fmt.Println("panic", recover()) }()
		var none []byte
		i := 3
		fmt.Println(*(*uint32)(unsafe.Add(unsafe.Pointer(&none[i]), 4)))
	}()
	g := func(i int) uint32 { return *(*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), i)) }
	h := make(chan uint32, 1)
	go func() { h <- g(4) }()
	fmt.Println("closure", <-h == g(4))
	p := (*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), 4))
	*p = 6
	q := &*(*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), 4))
	*q++
	fmt.Println("pointer kept", b[4], g(4))
	sum := uint32(0)
	for i := 0; i+4 <= len(b); i += 4 {
		sum += *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i)))
	}
	fmt.Println("sum", sum)
}
