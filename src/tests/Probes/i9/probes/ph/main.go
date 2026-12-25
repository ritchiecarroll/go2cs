package main

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

type D [4]byte
type P struct{ X, Y int32 }
type Hdr struct {
	Magic uint32
	Len   uint32
	Data  [8]byte
	Tail  uint64
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			var re runtime.Error
			e, _ := r.(error)
			fmt.Println(name+": PANIC", errors.As(e, &re), r)
		}
	}()
	fmt.Println(name + ": " + f())
}

func held() (*uint64, []byte) {
	k := new(uint64)
	*k = 0x6867666564636261
	return k, unsafe.Slice((*byte)(unsafe.Pointer(k)), 8)
}

//go:noinline
func far() *[4]byte {
	_, b := held()
	return (*[4]byte)(unsafe.Pointer(&b[2]))
}

func advice() {
	try("s[:4:4] shares", func() string { k, b := held(); s := b[:4:4]; s[0] = 'Q'; return fmt.Sprintf("%s %d %d %x", s, len(s), cap(s), *k) })
	try("s[:4:4] at an offset", func() string { k, b := held(); s := b[4:][:4:4]; s[3] = 'Q'; s = append(s, '!'); s[0] = '?'; return fmt.Sprintf("%s %x", s, *k) })
	try("s[:4:4] ranged", func() string { _, b := held(); t := 0; for _, c := range b[:4:4] { t += int(c) }; return fmt.Sprint(t) })
	try("[4]uint8(s) copies", func() string { k, b := held(); a := [4]uint8(b); a[0] = 'Q'; return fmt.Sprintf("%s %x", a, *k) })
	try("D(s) copies", func() string { k, b := held(); a := D(b); a[0] = 'Q'; return fmt.Sprintf("%s %x", a, *k) })
	try("[2]int32(s)", func() string { p := P{1, 2}; v := unsafe.Slice((*int32)(unsafe.Pointer(&p)), 2); a := [2]int32(v); return fmt.Sprint(a, v[:2:2]) })
	try("p[:] shares", func() string { k, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); s := p[:]; s[0] = 'Q'; return fmt.Sprintf("%s %d %d %x", s, len(s), cap(s), *k) })
	try("p[1:3]", func() string { _, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); s := p[1:3]; return fmt.Sprintf("%s %d %d", s, len(s), cap(s)) })
	try("p len and element", func() string { k, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); p[0] = 'Z'; p[3]++; return fmt.Sprintf("%d %c %c %x", len(p), p[0], p[3], *k) })
	try("p range index", func() string { _, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); t := 0; for i := range p { t += int(p[i]) }; return fmt.Sprint(t) })
	try("p[:] after collection", func() string {
		t := 0
		for i := 0; i < 60; i++ {
			p := far()
			runtime.GC()
			_ = make([]uint64, 1<<12)
			runtime.GC()
			if string(p[:]) == "cdef" {
				t++
			}
		}
		return fmt.Sprint(t)
	})
}

func refused() {
	try("REFUSED conversion", func() string { _, b := held(); return fmt.Sprint(len((*[4]byte)(b))) })
	try("REFUSED defined", func() string { _, b := held(); return fmt.Sprint(len((*D)(b))) })
	try("REFUSED range", func() string { _, b := held(); t := 0; for _, c := range (*[4]byte)(b) { t += int(c) }; return fmt.Sprint(t) })
	try("REFUSED too long", func() string { _, b := held(); return fmt.Sprint(len((*[9]byte)(b))) })
	try("REFUSED value read", func() string { _, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); a := *p; return fmt.Sprintf("%s", a) })
	try("REFUSED value range", func() string { _, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); t := 0; for _, c := range p { t += int(c) }; return fmt.Sprint(t) })
	try("REFUSED value store", func() string { k, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); *p = [4]byte{'1', '2', '3', '4'}; return fmt.Sprintf("%x", *k) })
	try("zero length", func() string { _, b := held(); return fmt.Sprint((*[0]byte)(b) != nil) })
}

func legit() {
	try("wide to the end", func() string { b := make([]byte, 24); for i := range b { b[i] = byte(i) }; v := unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), 3); w := unsafe.Slice((*uint32)(unsafe.Pointer(&b[20])), 1); w[0] = 7; return fmt.Sprintf("%x %x", v, b[20:]) })
	try("wide inside a window", func() string { b := make([]byte, 32); s := b[8:16]; v := unsafe.Slice((*uint32)(unsafe.Pointer(&s[0])), 2); v[1] = 9; return fmt.Sprint(b[8:16]) })
	try("wide past the window, inside storage", func() string { b := make([]byte, 32); s := b[8:12:12]; v := unsafe.Slice((*uint32)(unsafe.Pointer(&s[0])), 4); v[3] = 9; return fmt.Sprint(b[16:24]) })
	try("wide over a string", func() string { s := strings.Repeat("ab", 8)[4:]; v := unsafe.Slice((*uint16)(unsafe.Pointer(unsafe.StringData(s))), len(s)/2); return fmt.Sprintf("%x %d", v[0], len(v)) })
	try("wide over a literal", func() string { s := "abcdefgh"; v := unsafe.Slice((*uint32)(unsafe.Pointer(unsafe.StringData(s))), 2); return fmt.Sprintf("%x", v) })
	try("wide after Add", func() string { b := make([]byte, 32); q := unsafe.Add(unsafe.Pointer(&b[0]), 8); v := unsafe.Slice((*uint64)(q), 3); v[2] = 5; return fmt.Sprint(b[24:]) })
	try("wide after Add of a cast", func() string { b := make([]byte, 32); q := (*uint64)(unsafe.Pointer(&b[0])); v := unsafe.Slice((*uint64)(unsafe.Add(unsafe.Pointer(q), 16)), 2); v[1] = 6; return fmt.Sprint(b[24:]) })
	try("wide back down", func() string { b := make([]byte, 32); q := unsafe.Pointer(&b[24]); v := unsafe.Slice((*uint64)(unsafe.Add(q, -24)), 4); v[3] = 8; return fmt.Sprint(b[24:]) })
	try("buffer bytes", func() string { var bb bytes.Buffer; bb.WriteString("0123456789abcdef"); x := bb.Bytes(); v := unsafe.Slice((*uint32)(unsafe.Pointer(&x[4])), 3); v[0] = 0; return fmt.Sprintf("%q", bb.String()) })
	try("header walk", func() string {
		b := make([]byte, 48)
		h := (*Hdr)(unsafe.Pointer(&b[0]))
		h.Len = 3
		d := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(h), 24)), h.Len)
		copy(d, "xyz")
		w := unsafe.Slice((*uint32)(unsafe.Pointer(&h.Len)), 1)
		return fmt.Sprintf("%s %d", b[24:27], w[0])
	})
	try("struct array as words", func() string { ps := [3]P{{1, 2}, {3, 4}, {5, 6}}; v := unsafe.Slice((*int32)(unsafe.Pointer(&ps)), 6); v[5] = 9; w := unsafe.Slice((*int32)(unsafe.Pointer(&ps[1])), 4); w[0] = 8; return fmt.Sprint(ps, v) })
	try("grown append", func() string { s := make([]uint32, 2, 8); v := unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), 32); v[31] = 1; return fmt.Sprint(s[:8]) })
	try("&a both ways", func() string {
		a := [8]byte{1}
		s := [2]string{"a", "b"}
		type N struct{ s string }
		x, y := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8), unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 8)
		x[1], y[2] = -1, -2
		n := unsafe.Slice((*N)(unsafe.Pointer(&s)), 2)
		n[1].s = "z"
		p := (*[4]int8)(x)
		p[3] = 7
		return fmt.Sprint(a, x, s, &x[0] == &y[0])
	})
	try("loop over one variable", func() string {
		k, t := uint32(1), 0
		for i := 0; i < 50000; i++ {
			v := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 4)
			t += int(v[0])
			k = k*5 + 1
		}
		return fmt.Sprint(t, k)
	})
}

func main() { advice(); legit(); refused() }
