package main

import (
	"fmt"
	"runtime"

	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type node struct {
	n    int
	next *node
	w    uintptr
	any  any
	p    unsafe.Pointer
	name string
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 200 {
				s = s[:200]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	f()
}

func gc() {
	for range 3 {
		runtime.GC()
	}
}

func num(p unsafe.Pointer) uintptr { return uintptr(p) }

type inner struct {
	x, y uint32
	f    float64
	b    [8]byte
}
type outer struct {
	name string
	n    int
	in   inner
	u    uintptr
	arr  [3]int32
	flag bool
	b    byte
}

func main() {
	o := &outer{name: "o", n: 0x0102030405060708, in: inner{3, 4, 1.5, [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}, u: 77, arr: [3]int32{7, 8, 9}, flag: true, b: 9}
	os := []outer{{name: "z"}, *o}
	for _, d := range []struct {
		name string
		f    func(unsafe.Pointer) unsafe.Pointer
		o    *outer
	}{{"direct", func(p unsafe.Pointer) unsafe.Pointer { return p }, o}, {"number", noescape, o}, {"direct elem", func(p unsafe.Pointer) unsafe.Pointer { return p }, &os[1]}, {"number elem", noescape, &os[1]}} {
		f, o := d.f, d.o
		row := func(name string, g func()) {
			try(d.name+" "+name, func() { fmt.Print(d.name, " ", name, " "); g(); fmt.Println() })
		}
		row("word", func() { fmt.Print(uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&o.u))))) })
		row("word store", func() { *(*unsafe.Pointer)(f(unsafe.Pointer(&o.u))) = nil; fmt.Print(o.u); o.u = 77 })
		row("int as uint64", func() { fmt.Print(*(*uint64)(f(unsafe.Pointer(&o.n)))) })
		row("int as float64", func() { fmt.Print(*(*float64)(f(unsafe.Pointer(&o.n)))) })
		row("int as uint32", func() { fmt.Print(*(*uint32)(f(unsafe.Pointer(&o.n)))) })
		row("int as byte", func() { fmt.Print(*(*byte)(f(unsafe.Pointer(&o.n)))) })
		row("int as [8]byte", func() { fmt.Print(*(*[8]byte)(f(unsafe.Pointer(&o.n)))) })
		row("int as [2]uint32", func() { fmt.Print((*[2]uint32)(f(unsafe.Pointer(&o.n)))[1]) })
		row("int bytes", func() { fmt.Print(unsafe.Slice((*byte)(f(unsafe.Pointer(&o.n))), 8)) })
		row("int string", func() { fmt.Print([]byte(unsafe.String((*byte)(f(unsafe.Pointer(&o.n))), 8))) })
		row("byte+1", func() { fmt.Print(*(*byte)(unsafe.Pointer(num(unsafe.Pointer(&o.n)) + 1))) })
		row("inner", func() { fmt.Print((*inner)(f(unsafe.Pointer(&o.in))).y) })
		row("inner first", func() { fmt.Print(*(*uint32)(f(unsafe.Pointer(&o.in)))) })
		row("inner y", func() { fmt.Print(*(*uint32)(f(unsafe.Pointer(&o.in.y)))) })
		row("inner 2 in 1", func() { fmt.Print(*(*uint64)(f(unsafe.Pointer(&o.in)))) })
		row("inner f bits", func() { fmt.Print(*(*uint64)(f(unsafe.Pointer(&o.in.f)))) })
		row("inner store", func() { *(*uint64)(f(unsafe.Pointer(&o.in.f))) = 4; fmt.Print(o.in.f); o.in.f = 1.5 })
		row("inner array", func() { fmt.Print(*(*[8]byte)(f(unsafe.Pointer(&o.in.b)))) })
		row("inner array elem", func() { fmt.Print(*(*byte)(f(unsafe.Pointer(&o.in.b[3])))) })
		row("inner array word", func() { fmt.Print(*(*uint64)(f(unsafe.Pointer(&o.in.b)))) })
		row("array", func() { fmt.Print(*(*[3]int32)(f(unsafe.Pointer(&o.arr)))) })
		row("array elem", func() { fmt.Print(*(*int32)(f(unsafe.Pointer(&o.arr[1])))) })
		row("array step", func() { fmt.Print(*(*int32)(unsafe.Pointer(num(unsafe.Pointer(&o.arr[0])) + 4))) })
		row("flag", func() { fmt.Print(*(*byte)(f(unsafe.Pointer(&o.flag))), *(*bool)(f(unsafe.Pointer(&o.flag)))) })
		row("next field", func() { fmt.Print(*(*byte)(unsafe.Pointer(num(unsafe.Pointer(&o.flag)) + 1))) })
		row("whole from field", func() { fmt.Print((*outer)(unsafe.Pointer(num(unsafe.Pointer(&o.n)) - unsafe.Offsetof(o.n))).name) })
		row("after gc", func() { x := num(unsafe.Pointer(&o.arr)); gc(); fmt.Print((*[3]int32)(unsafe.Pointer(x))[2]) })
		row("same number", func() {
			fmt.Print(num(unsafe.Pointer(&o.n)) == uintptr(unsafe.Pointer(&o.n)), fmt.Sprintf("%p", &o.n) == fmt.Sprintf("%#x", num(unsafe.Pointer(&o.n))))
		})
	}
	runtime.KeepAlive(o)
}
