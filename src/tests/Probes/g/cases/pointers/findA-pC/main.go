package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type Point struct{ X, Y int32 }

func bytesOf[T any](s []T) []byte {
	var z T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*int(unsafe.Sizeof(z)))
}

func elements() {
	pts := []Point{{1, 2}, {3, 4}}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), 16)
	b[0] = 9
	fmt.Println("struct as bytes", pts, b[0])
	unsafe.Slice((*byte)(unsafe.Pointer(&pts[1])), 8)[4] = 7
	unsafe.Slice((*int32)(unsafe.Pointer(&pts[0])), 4)[1] = 8
	fmt.Println("struct as int32", pts)
	unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(pts))), 16)[8] = 6
	fmt.Println("SliceData", pts)
	pts[0].X = 5
	fmt.Println("read back", b[0], len(b), cap(b))

	u16 := []uint16{1, 2, 3}
	unsafe.Slice((*byte)(unsafe.Pointer(&u16[1])), 4)[2] = 9
	f32 := []float32{1, 2}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&f32[0])), 8)[4:], []byte{0, 0, 0x40, 0x40})
	ints := []int{1, 2}
	unsafe.Slice((*byte)(unsafe.Pointer(&ints[0])), 16)[8] = 9
	bools := []bool{false, false}
	unsafe.Slice((*byte)(unsafe.Pointer(&bools[0])), 2)[1] = 1
	c64 := []complex64{1 + 2i, 3 + 4i}
	unsafe.Slice((*float32)(unsafe.Pointer(&c64[0])), 4)[3] = 9
	fmt.Println("others", u16, f32, ints, bools, c64)

	raw := []byte{1, 0, 2, 0, 3, 0, 4, 0}
	unsafe.Slice((*uint16)(unsafe.Pointer(&raw[2])), 3)[0] = 0x0909
	fmt.Println("bytes as uint16", raw)

	g := make([]int32, 3, 8)
	copy(bytesOf(g[1:]), []byte{1, 0, 0, 0, 2})
	fmt.Println("generic", g)
	runtime.GC()
	fmt.Println("after a collection", b[0], b[8], pts)
}

func main() { elements() }
