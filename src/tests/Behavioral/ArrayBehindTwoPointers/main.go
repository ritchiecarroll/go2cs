// Guards an array, and a struct that holds one, read through a pointer to a pointer: `**(**[70]int8)(p)`. C code translated to
// Go (modernc.org/sqlite, modernc.org/libc) reads each of its variables so, with p the address of a word that holds the
// variable's address in C memory. The converted pointer to a pointer had no place for the array's length, and the struct
// kept its array outside itself, so the first read panicked with "cannot view native memory as array" or "cannot read
// native memory as struct".
//
// The words of the second half hold pointers of the program's own: what is read is that very pointer.
//
// PLATFORM-EXCLUSIVE: [GoPlatformExclusive("linux")], following NativeViewPointerEquality. syscall.Mmap with MAP_ANON is
// not on Windows.
package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type Ts struct {
	Sec, Nsec int64
}
type Tstat = struct {
	Dev    uint64
	Mode   uint32
	Atim   Ts
	Unused [3]int64
}
type Named struct {
	A    uint8
	Name [5]int8
	In   struct{ K [2]int32 }
}
type Plain struct {
	X int32
	Y int64
}
type Arr [4]int32

type Held struct {
	s string
	a [2]int
	n *Named
}

// of reads a word as a pointer to an array of two T.
func of[T any](p unsafe.Pointer) *[2]T { return *(**[2]T)(p) }

func word(p unsafe.Pointer) unsafe.Pointer { return p }

// up is kept from being read as the address of its argument, which parameter.go is about.
func up(n uintptr) unsafe.Pointer {
	p := unsafe.Pointer(&n)
	return p
}

var mem uintptr

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panics:", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	b, err := syscall.Mmap(-1, 0, 65536, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		panic(err)
	}
	mem = uintptr(unsafe.Pointer(&b[0]))
	bp := mem
	try("plain", func() any { (**(**Plain)(up(bp))).Y = 9; return (**(**Plain)(up(bp))).Y })
	try("byte array store", func() any { (**(**[70]int8)(up(bp + 64)))[3] = 7; return (**(**[70]int8)(up(bp + 64)))[3] })
	try("byte array var index", func() any { i := 3; return (**(**[70]int8)(up(bp + 64)))[i] })
	try("array len", func() any { return len(**(**[70]int8)(up(bp + 64))) })
	try("array whole", func() any { (**(**[2]int32)(up(bp + 200))) = [2]int32{4, 5}; return **(**[2]int32)(up(bp + 200)) })
	try("array addr", func() any { p := &(**(**[2]int32)(up(bp + 200)))[1]; *p = 6; return **(**[2]int32)(up(bp + 200)) })
	try("array op", func() any {
		(**(**[2]int32)(up(bp + 200)))[0] += 3
		(**(**[2]int32)(up(bp + 200)))[1]++
		return **(**[2]int32)(up(bp + 200))
	})
	try("array slice", func() any { s := (**(**[70]int8)(up(bp + 64)))[2:5]; return s })
	try("array range", func() any {
		n := 0
		for _, v := range **(**[70]int8)(up(bp + 64)) {
			n += int(v)
		}
		return n
	})
	try("array pointer", func() any { p := *(**[70]int8)(up(bp + 64)); p[4] = 1; return fmt.Sprint(len(p), p[3], p[4]) })
	try("array of array", func() any { (**(**[2][3]int16)(up(bp + 300)))[1][2] = 8; return (**(**[2][3]int16)(up(bp + 300))) })
	try("array of struct", func() any { (**(**[2]Plain)(up(bp + 400)))[1].Y = 8; return (**(**[2]Plain)(up(bp + 400)))[1] })
	try("stat store", func() any { (**(**Tstat)(up(bp + 512))).Dev = 11; return (**(**Tstat)(up(bp + 512))).Dev })
	try("stat nested", func() any { (**(**Tstat)(up(bp + 512))).Atim.Nsec = 12; return (**(**Tstat)(up(bp + 512))).Atim })
	try("stat array", func() any { (**(**Tstat)(up(bp + 512))).Unused[2] = 13; return (**(**Tstat)(up(bp + 512))).Unused[2] })
	try("stat whole", func() any {
		v := **(**Tstat)(up(bp + 512))
		return fmt.Sprint(v.Dev, v.Atim, v.Unused[2], len(v.Unused))
	})
	try("named", func() any {
		(**(**Named)(up(bp + 700))).Name[1] = 3
		(**(**Named)(up(bp + 700))).In.K[1] = 4
		return **(**Named)(up(bp + 700))
	})
	try("arr", func() any { (**(**Arr)(up(bp + 800)))[2] = 5; return **(**Arr)(up(bp + 800)) })
	try("local word", func() any {
		q := bp + 900
		(**(**[4]uint16)(unsafe.Pointer(&q)))[1] = 2
		return (**(**[4]uint16)(unsafe.Pointer(&q)))[1]
	})
	try("field word", func() any {
		type h struct{ p uintptr }
		x := h{bp + 64}
		return (**(**[70]int8)(unsafe.Pointer(&x.p)))[3]
	})
	// Words that hold a pointer of the program's own.
	q := &[4]int{1, 2, 3, 4}
	try("managed array", func() any {
		r := *(**[4]int)(unsafe.Pointer(&q))
		(**(**[4]int)(unsafe.Pointer(&q)))[2] = 30
		return fmt.Sprint(r == q, q[2], (**(**[4]int)(word(unsafe.Pointer(&q))))[1], *(**[4]int)(word(unsafe.Pointer(&q))) == q)
	})
	try("managed store", func() any {
		n := &[4]int{9}
		*(**[4]int)(word(unsafe.Pointer(&q))) = n
		return fmt.Sprint(q == n, q[0])
	})
	h := &Held{s: "x", n: &Named{A: 2}}
	try("managed struct", func() any {
		r := *(**Named)(word(unsafe.Pointer(&h.n)))
		r.Name[4] = 6
		return fmt.Sprint(r == h.n, h.n.Name[4], (**(**Named)(word(unsafe.Pointer(&h.n)))).A)
	})
	try("copy", func() any {
		n := copy((**(**[70]int8)(up(bp + 64)))[10:], []int8{1, 2, 3})
		return fmt.Sprint(n, (**(**[70]int8)(up(bp + 64)))[9:14])
	})
	try("generic", func() any { return fmt.Sprint(*of[int32](up(bp + 200)), *of[uint16](up(bp + 200))) })
	try("same place", func() any {
		return *(**[2]int32)(up(bp + 200)) == (*[2]int32)(unsafe.Pointer(bp+200))
	})
	hp := &h
	try("struct with a string", func() any {
		r := *(**Held)(word(unsafe.Pointer(hp)))
		r.a[1] = 5
		return fmt.Sprint(r == h, r.s, h.a[1], (**(**Held)(word(unsafe.Pointer(hp)))).s)
	})
	try("nil", func() any {
		var z *[4]int
		return *(**[4]int)(word(unsafe.Pointer(&z))) == nil
	})
	try("slots", func() any {
		ps := []*[4]int{q, {5, 6}}
		base := unsafe.Pointer(&ps[0])
		return fmt.Sprint((**(**[4]int)(unsafe.Add(base, 8)))[1], *(**[4]int)(unsafe.Add(base, 8)) == ps[1])
	})
	try("bytes", func() any { return fmt.Sprint(b[67], b[204], b[512], b[700+2]) })
	parameter()
}
