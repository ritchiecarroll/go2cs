package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

var hide = noescape

type first struct {
	p unsafe.Pointer
	w uintptr
}
type later struct {
	w uintptr
	p unsafe.Pointer
}
type plain struct{ a, b, c uintptr }
type arrIn struct {
	b [16]byte
	w uintptr
}
type words [3]uintptr
type ptrs [2]unsafe.Pointer
type rec struct {
	n    uintptr
	next *rec
}

func try(name string, f func() uintptr, want uintptr) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 100 {
				s = s[:100]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	if got := f(); got == want {
		fmt.Println(name, "right")
	} else {
		fmt.Println(name, "WRONG")
	}
}

func at(p unsafe.Pointer, off uintptr) uintptr {
	return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(hide(p)) + off)))
}

func main() {
	n := 7
	x := unsafe.Pointer(&n)
	xw := uintptr(x)
	for i := range 2 {
		fmt.Println("round", i)
		b := [32]byte{0: 1, 8: 2, 16: 3}
		try("bytes 0", func() uintptr { return at(unsafe.Pointer(&b), 0) }, 1)
		try("bytes 8", func() uintptr { return at(unsafe.Pointer(&b), 8) }, 2)
		try("bytes elem", func() uintptr { return at(unsafe.Pointer(&b[8]), 0) }, 2)
		try("bytes elem step", func() uintptr { return at(unsafe.Pointer(&b[8]), 8) }, 3)
		w := [4]uintptr{4, 5, 6, 7}
		try("words 0", func() uintptr { return at(unsafe.Pointer(&w), 0) }, 4)
		try("words 8", func() uintptr { return at(unsafe.Pointer(&w), 8) }, 5)
		nw := words{4, 5, 6}
		try("named words 0", func() uintptr { return at(unsafe.Pointer(&nw), 0) }, 4)
		try("named words 8", func() uintptr { return at(unsafe.Pointer(&nw), 8) }, 5)
		pw := new([4]uintptr)
		pw[0], pw[1] = 8, 9
		try("new words 0", func() uintptr { return at(unsafe.Pointer(pw), 0) }, 8)
		try("new words 8", func() uintptr { return at(unsafe.Pointer(pw), 8) }, 9)
		a := [3]unsafe.Pointer{x, x, x}
		try("pointers 0", func() uintptr { return at(unsafe.Pointer(&a), 0) }, xw)
		try("pointers 8", func() uintptr { return at(unsafe.Pointer(&a), 8) }, xw)
		na := ptrs{x, x}
		try("named pointers 0", func() uintptr { return at(unsafe.Pointer(&na), 0) }, xw)
		try("named pointers 8", func() uintptr { return at(unsafe.Pointer(&na), 8) }, xw)
		f := first{x, 3}
		try("first 0", func() uintptr { return at(unsafe.Pointer(&f), 0) }, xw)
		try("first 8", func() uintptr { return at(unsafe.Pointer(&f), 8) }, 3)
		try("first w", func() uintptr { return at(unsafe.Pointer(&f.w), 0) }, 3)
		try("first w back", func() uintptr { return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(hide(unsafe.Pointer(&f.w))) - 8))) }, xw)
		l := later{3, x}
		try("later 0", func() uintptr { return at(unsafe.Pointer(&l), 0) }, 3)
		try("later 8", func() uintptr { return at(unsafe.Pointer(&l), 8) }, xw)
		try("later w", func() uintptr { return at(unsafe.Pointer(&l.w), 0) }, 3)
		try("later w step", func() uintptr { return at(unsafe.Pointer(&l.w), 8) }, xw)
		p := plain{1, 2, 3}
		try("plain 0", func() uintptr { return at(unsafe.Pointer(&p), 0) }, 1)
		try("plain 16", func() uintptr { return at(unsafe.Pointer(&p), 16) }, 3)
		try("plain c", func() uintptr { return at(unsafe.Pointer(&p.c), 0) }, 3)
		ai := arrIn{w: 5}
		ai.b[8] = 6
		try("array in struct 8", func() uintptr { return at(unsafe.Pointer(&ai), 8) }, 6)
		try("array in struct 16", func() uintptr { return at(unsafe.Pointer(&ai), 16) }, 5)
		try("array in struct elem", func() uintptr { return at(unsafe.Pointer(&ai.b[8]), 0) }, 6)
		try("array in struct field", func() uintptr { return at(unsafe.Pointer(&ai.b), 8) }, 6)
		r := &rec{n: 4}
		r.next = r
		try("rec n", func() uintptr { return at(unsafe.Pointer(&r.n), 0) }, 4)
		try("rec next", func() uintptr { return at(unsafe.Pointer(&r.next), 0) }, uintptr(unsafe.Pointer(r)))
		try("rec 0", func() uintptr { return at(unsafe.Pointer(r), 0) }, 4)
		rs := []rec{{n: 1}, {n: 2}}
		try("rec elem n", func() uintptr { return at(unsafe.Pointer(&rs[1].n), 0) }, 2)
		try("rec elem 0", func() uintptr { return at(unsafe.Pointer(&rs[1]), 0) }, 2)
		us := make([]uintptr, 100)
		for j := range us {
			us[j] = uintptr(j)
		}
		try("slice step", func() uintptr { return at(unsafe.Pointer(&us[0]), 8*50) }, 50)
		ps := []plain{{1, 2, 3}, {4, 5, 6}}
		try("plain elem step", func() uintptr { return at(unsafe.Pointer(&ps[0]), 32) }, 5)
		runtime.GC()
	}
}
