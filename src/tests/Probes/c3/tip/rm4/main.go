package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"unsafe"
)

type rgb struct{ r, g, b uint8 }
type pair struct{ lo, hi uint32 }
type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

func bytesOf[T any](s []T) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), len(s)*int(unsafe.Sizeof(s[0])))
}

func cast[D, S any](s []S) []D {
	var d D
	return unsafe.Slice((*D)(unsafe.Pointer(unsafe.SliceData(s))), len(bytesOf(s))/int(unsafe.Sizeof(d)))
}

func main() {
	f := []float32{1, -2, 0.5, 3}
	u := cast[uint32](f)
	u[1] ^= 1 << 31
	fmt.Println(f, len(u), u[2] == math.Float32bits(0.5))
	w := cast[uint64](f)
	w[1] = 0
	fmt.Println(f, len(w))
	px := []rgb{{1, 2, 3}, {4, 5, 6}}
	raw := bytesOf(px)
	raw[4] = 50
	fmt.Println(px, raw)
	runtime.GC()
	ps := cast[pair]([]uint64{1<<32 | 7, 9})
	ps[1].hi = 3
	fmt.Println(ps, cast[uint64](ps))

	// The header written as a struct.
	i := []int32{10, 20, 30, 40}
	h := (*sliceHeader)(unsafe.Pointer(&i))
	fmt.Println(h.len, h.cap, *(*int32)(h.data))
	h.len = 2
	fmt.Println(i, len(i), cap(i))
	i = i[:4]
	fmt.Println(i)

	// A view outlives the slice it was made from.
	view := func() []uint16 {
		s := make([]uint32, 8)
		for k := range s {
			s[k] = uint32(k) * 0x10001
		}
		return cast[uint16](s)
	}()
	for range 5 {
		runtime.GC()
		_ = make([]byte, 1<<16)
	}
	fmt.Println(view)
	slices.Reverse(view)
	fmt.Println(view[:4], cap(view))
	view = append(view, 99)
	fmt.Println(len(view), view[16])

	// Arrays: a pointer to one of another length and type in the same memory.
	var a [16]byte
	q := (*[4]uint32)(unsafe.Pointer(&a))
	q[1] = 0x04030201
	x := (*[2][8]byte)(unsafe.Pointer(&a[0]))
	x[1][7] = 9
	fmt.Println(a, len(q))
	e := &q[3]
	*e++
	fmt.Println(a[12:], uintptr(unsafe.Pointer(e))-uintptr(unsafe.Pointer(&a)))
	s := "hello, world"
	fmt.Println(string(unsafe.Slice(unsafe.StringData(s), 5)), unsafe.String(&a[4], 4) == "\x01\x02\x03\x04")
}
