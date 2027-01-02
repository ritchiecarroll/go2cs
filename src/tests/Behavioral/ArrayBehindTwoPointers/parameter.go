package main

import (
	"fmt"
	"unsafe"
)

// A function that returns its parameter's address is how C code translated to Go in 2026 names a variable:
// `**(**int32)(address(bp + 8))` is `*(*int32)(unsafe.Pointer(bp + 8))`, and is converted as that. Each read boxed the parameter,
// numbered the box and looked the number up, and took 40 times as long.

type rec struct {
	a int32
	n [3]int16
	p uintptr
}

type holder struct {
	s    string
	next *holder
}

func address(n uintptr) unsafe.Pointer { return unsafe.Pointer(&n) }

func ofPointer(p unsafe.Pointer) unsafe.Pointer { return unsafe.Pointer(&p) }

var calls int

func next(p uintptr) uintptr { calls++; return p + uintptr(calls)*4 }

func parameter() {
	bp := mem + 4096
	for i := uintptr(0); i < 8; i++ {
		**(**int32)(address(bp + i*4)) = int32(i * 3)
	}
	**(**int32)(address(bp + 4)) += 100
	**(**int32)(address(bp))++
	try("read", func() any { return **(**int32)(address(bp + 4)) })
	try("inc", func() any { return **(**int32)(address(bp)) })
	try("once", func() any { **(**int32)(address(next(bp))) += 1; return calls })
	**(**int32)(address(next(bp))), **(**int32)(address(next(bp))) = **(**int32)(address(next(bp))), 9
	fmt.Println(calls, *(*[32]byte)(unsafe.Pointer(bp)))
	**(**uintptr)(address(bp + 64)) = bp
	try("chain", func() any { return **(**int32)(address(**(**uintptr)(address(bp + 64)) + 4)) })
	(**(**rec)(address(bp + 96))).n[1] = 7
	**(**rec)(address(bp + 128)) = **(**rec)(address(bp + 96))
	(**(**rec)(address(bp + 128))).p = bp + 96
	try("rec", func() any { return **(**rec)(address((**(**rec)(address(bp + 128))).p)) })
	q := *(**rec)(address(bp + 96))
	q.a = 11
	try("kept", func() any { return **(**rec)(address(bp + 96)) })
	try("nil", func() any { return *(**rec)(address(0)) == nil })
	try("nil read", func() any { return **(**int32)(address(0)) })
	var z uintptr
	try("nil var", func() any { return **(**int32)(address(z)) })
	h := &holder{s: "h"}
	h.next = h
	try("go memory", func() any { return (*(**holder)(ofPointer(unsafe.Pointer(h)))).next.s })
	(**(**holder)(ofPointer(unsafe.Pointer(h)))).s = "i"
	try("same", func() any { return *(**holder)(ofPointer(unsafe.Pointer(h))) == h })
	try("number", func() any { return (*(**holder)(address(uintptr(unsafe.Pointer(h))))).s })
	*(**holder)(ofPointer(unsafe.Pointer(h))) = nil
	fmt.Println(h.s)
	f := **(**func() string)(ofPointer(unsafe.Pointer(&struct{ f func() string }{func() string { return "called" }})))
	fmt.Println(f())
	order(bp)
}

var place uintptr

func move() int32 { place += 4; return 1 }

func widen(n int32) int64 { return int64(n) }

func moveAndWiden(n int32) int64 { place += 4; return int64(n) }

// Go reads the argument of address when it calls address, before a call that follows in the statement and changes it.
func order(bp uintptr) {
	for i := uintptr(0); i < 16; i++ {
		**(**int32)(address(bp + i*4)) = int32(i * 10)
	}
	place = bp
	fmt.Println(**(**int32)(address(place)), move(), **(**int32)(address(place)), move())
	sum := **(**int32)(address(place))*100 + move()
	fmt.Println(sum, move()+**(**int32)(address(place)))
	place = bp + 4
	fmt.Println(widen(**(**int32)(address(place)))<<8 | widen(**(**int32)(address(place + 4))))
	fmt.Println(widen(**(**int32)(address(place)))<<8 | moveAndWiden(**(**int32)(address(place + 4))))
	fmt.Println(**(**int32)(address(place)) > 0 && move() > 0 && **(**int32)(address(place)) > 20)
	local := bp
	step := func() int32 { local += 8; return 2 }
	a, b := **(**int32)(address(local)), step()
	fmt.Println(a, b, **(**int32)(address(local + 4)), step())
	**(**int32)(address(local)) = step()
	fmt.Println(*(*[7]int32)(unsafe.Pointer(bp)))
	r := &rec{p: bp + 8}
	grow := func() int32 { r.p += 4; return 3 }
	fmt.Println(**(**int32)(address(r.p)), grow(), **(**int32)(address(bp + 12)), grow())
	other := bp + 16
	pointer := &other
	set := func() int32 { *pointer = bp; return 4 }
	fmt.Println(**(**int32)(address(other)), set(), **(**int32)(address(other)))
}
