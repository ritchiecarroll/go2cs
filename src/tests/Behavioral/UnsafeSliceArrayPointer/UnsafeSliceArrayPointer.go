// UnsafeSliceArrayPointer: unsafe.Slice over a pointer that names an array, or the bytes of a slice's elements or a variable. Go's slice is
// that storage. The converted one was a copy, so every write through it was lost with no panic. Each line writes
// through the slice and prints the variable.
package main

import (
	"bytes"
	"fmt"
	"runtime"
	"unsafe"
)

type Words [2]uint32

type mixed struct {
	k   int32
	arr [4]byte
	s   string
}

type flat struct {
	a, b uint32
}

func bytesAt(p unsafe.Pointer, n int) []byte { return unsafe.Slice((*byte)(p), n) }

func arrays() {
	var a [4]byte
	s := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)
	s[1] = 9
	a[2] = 8
	fmt.Println("array", a, s, len(s), cap(s), &s[0] == &a[0])
	bytesAt(unsafe.Pointer(&a), 2)[0] = 7
	fmt.Println("part, through a function", a)

	var w Words
	unsafe.Slice((*uint32)(unsafe.Pointer(&w)), 2)[1] = 9
	fmt.Println("defined array", w)

	x := mixed{k: 1, s: "s"}
	unsafe.Slice((*byte)(unsafe.Pointer(&x.arr)), 4)[1] = 9
	fmt.Println("array field", x)

	var g [2][4]byte
	unsafe.Slice((*byte)(unsafe.Pointer(&g[1])), 4)[1] = 9
	fmt.Println("array element", g)

	ss := [2]string{"a", "b"}
	unsafe.Slice((*string)(unsafe.Pointer(&ss)), 2)[1] = "z"
	fmt.Println("strings", ss)
}

type named struct{ S string }

// oneSize: an array read at its own element size is the array's storage, so it converts to an array pointer in turn.
func oneSize() {
	var a [8]byte
	i := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8)
	p := (*[4]int8)(i)
	p[0], i[7] = -1, -2
	fmt.Println("one size", a, *p)
	ss := [2]string{"a", "b"}
	unsafe.Slice((*named)(unsafe.Pointer(&ss)), 2)[1].S = "z"
	fmt.Println("strings as structs", ss)

	k := uint64(0x4847464544434241)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	b[:4:4][0] = 'Q'
	(*[4]byte)(unsafe.Pointer(&b[2]))[:][1] = 'R'
	v := [4]byte(b)
	v[1] = 'x'
	fmt.Println("array of a view", string(b), string(v[:]))
}

func windows() {
	bs := []byte{1, 2, 3, 4}
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 2)[0] = 9
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs[2:]))), 2)[1] = 8
	fmt.Println("windows", bs)
	// past the array, inside the slice it was made from
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 4)[2] = 7
	fmt.Println("past the window", bs)

	t := make([]byte, 10)
	bw := (*[4]byte)(t[4:])
	unsafe.Slice((*uint16)(unsafe.Pointer(bw)), 2)[1] = 0x0403
	unsafe.Slice((*uint16)(unsafe.Pointer(bw)), 3)[2] = 0x0605
	unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(bw), 3)), 3)[2] = 9
	fmt.Println("another type over a window", t)
	ints := []int{1, 2, 3, 4, 5, 6}
	unsafe.Slice((*int)(unsafe.Pointer((*[2]int)(ints[1:]))), 4)[3] = 66
	fmt.Println("one type over a window", ints)
}

func otherElements() {
	pair := [2]uint32{}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&pair)), 8)
	for i := range b {
		b[i] = 1
	}
	pair[1] = 0
	fmt.Println("bytes of words", pair, b[0], b[4])

	var eight [8]byte
	u := unsafe.Slice((*uint32)(unsafe.Pointer(&eight)), 2)
	u[1] = 0x01010101
	fmt.Println("words of bytes", eight)

	keys := [][8]byte{{}, {}}
	unsafe.Slice((*uint64)(unsafe.Pointer(&keys[1])), 1)[0] = 0x0202020202020202
	fmt.Println("a word of an array element", keys)

	x := uint32(0)
	unsafe.Slice((*byte)(unsafe.Pointer(&x)), 4)[3] = 1
	fmt.Println("bytes of a variable", x)

	f := flat{}
	unsafe.Slice((*byte)(unsafe.Pointer(&f)), 8)[4] = 1
	unsafe.Slice(&f.a, 2)[1]++
	fmt.Println("bytes of a struct", f)

	us := []uint32{0, 0}
	unsafe.Slice((*byte)(unsafe.Pointer(&us[0])), 8)[4] = 1
	fmt.Println("bytes of elements", us)

	unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&eight), 2)), 6)[0] = 3
	fmt.Println("from the middle", eight, len(unsafe.Slice((*byte)(unsafe.Pointer(&eight)), 0)))
}

type Point struct{ X, Y int32 }

func bytesOf[T any](s []T) []byte {
	var z T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*int(unsafe.Sizeof(z)))
}

// elements: a slice of numbers or structs viewed as bytes, which is how Go code fills and serializes buffers.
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

type record struct {
	n    int32
	name [12]byte
	tail int32
}

const text = "a string constant\x00and more\x00"

// strlen is modernc.org/libc's: a view to the end of the page, read up to the NUL.
func strlen(s uintptr) uintptr {
	p := s
	for {
		chunk := 4096 - p%4096
		b := unsafe.Slice((*byte)(unsafe.Pointer(p)), chunk)
		if i := bytes.IndexByte(b, 0); i >= 0 {
			return p + uintptr(i) - s
		}
		p += chunk
	}
}

func goString(s uintptr) string {
	n := strlen(s)
	return string((*[1 << 30]byte)(unsafe.Pointer(s))[:n:n])
}

func goString2(s uintptr) string { return unsafe.String((*byte)(unsafe.Pointer(s)), strlen(s)) }

func attempt(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
}

// numbers: a pointer made from a number may name a length past its object, as C code does (modernc.org/libc).
func numbers() {
	attempt("constant", func() {
		p := uintptr(unsafe.Pointer(unsafe.StringData(text)))
		fmt.Println("constant", strlen(p), goString(p), goString2(p), strlen(p+2), goString(p+18))
	})
	attempt("bytes", func() {
		b := []byte("hello\x00world\x00")
		p := uintptr(unsafe.Pointer(&b[0]))
		fmt.Println("bytes", strlen(p), goString(p), strlen(p+6), goString2(p+6))
		w := unsafe.Slice((*byte)(unsafe.Pointer(p)), 4096-p%4096)
		w[1] = 'E'
		b[2] = 'L'
		fmt.Println("shared", string(b[:5]), string(w[:5]))
		x := (*int8)(unsafe.Pointer(p))
		y := unsafe.Slice((*byte)(unsafe.Pointer(x)), 4096-p%4096)
		y[0] = 'H'
		fmt.Println("through int8", string(b[:5]))
		runtime.KeepAlive(b)
	})
	attempt("field", func() {
		r := &record{n: 1, tail: 7}
		copy(r.name[:], "field\x00")
		p := uintptr(unsafe.Pointer(&r.name[0]))
		fmt.Println("field", strlen(p), goString(p))
		q := uintptr(unsafe.Pointer(&r.name))
		fmt.Println("field array", strlen(q), goString2(q))
		runtime.KeepAlive(r)
	})
	attempt("words", func() {
		k := uint64(0x0000000044434241)
		p := uintptr(unsafe.Pointer(&k))
		fmt.Println("words", strlen(p), goString(p))
		runtime.KeepAlive(&k)
	})
	attempt("kept array", func() {
		b := []byte("kept\x00")
		p := uintptr(unsafe.Pointer(&b[0]))
		x := (*[1 << 30]byte)(unsafe.Pointer(p))
		fmt.Println("kept array", string(x[:4:4]))
		fmt.Println("kept array", x[1])
		runtime.KeepAlive(b)
	})
	attempt("words over bytes", func() {
		b := make([]byte, 16)
		p := uintptr(unsafe.Pointer(&b[0]))
		u := unsafe.Slice((*uint32)(unsafe.Pointer(p)), 1024)
		u[1] = 0x01020304
		q := (*uint32)(unsafe.Pointer(p))
		z := unsafe.Slice((*uint16)(unsafe.Pointer(q)), 1024)
		fmt.Println("words over bytes", b, z[2])
		runtime.KeepAlive(b)
	})
	attempt("last bytes of a page", func() {
		b := make([]byte, 3*4096)
		p := uintptr(unsafe.Pointer(&b[0]))
		end := (p+4095)&^4095 + 4096
		i := int(end - p)
		copy(b[i-3:], "xyz-over\x00")
		s := uintptr(unsafe.Pointer(&b[i-3]))
		fmt.Println("page", s%4096, strlen(s), goString(s))
		runtime.KeepAlive(b)
	})
}

func main() {
	elements()
	arrays()
	oneSize()
	windows()
	otherElements()
	numbers()
}
