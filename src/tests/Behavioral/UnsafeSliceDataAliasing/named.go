// The functions of package unsafe over named types: a slice, a pointer and a length whose type Go declares, and a type
// parameter. C# has to be told the element and the length, where it infers them from an unnamed type.
package main

import (
	"fmt"
	"unsafe"
)

type units []uint16
type bytesT []byte
type alias = []int32
type name string
type size int
type usize uint8
type ptrB *byte
type ints []int
type deep ints
type rec struct{ a, b int }
type recs []rec
type gen[T any] []T

func data[S ~[]E, E any](s S) *E { return unsafe.SliceData(s) }
func str[S ~string](s S) *byte   { return unsafe.StringData(string(s)) }
func sl[T any, N ~int | ~uint8](p *T, n N) []T {
	return unsafe.Slice(p, n)
}

func slp[P ~*E, E any](p P, n int) []E                  { return unsafe.Slice((*E)(p), n) }
func off[N ~int8 | ~uint64](p unsafe.Pointer, n N) byte { return *(*byte)(unsafe.Add(p, n)) }
func st[N ~int64](p *byte, n N) string                  { return unsafe.String(p, n) }

type word uintptr
type uptr unsafe.Pointer
type dur int64

const two size = 2

func refused(f func()) {
	defer func() { fmt.Println(recover()) }()
	f()
}

func get() units { return units{7, 8} }

type holder struct {
	u units
	n size
}

func named() {
	d := units{1, 2, 3}
	p := unsafe.SliceData(d)
	fmt.Println(*p, p == &d[0])
	*p = 9
	fmt.Println(d)
	fmt.Println(*unsafe.SliceData(d[1:]), *unsafe.SliceData(get()), *unsafe.SliceData(units{4}))
	fmt.Println(*unsafe.SliceData(deep{5}), *unsafe.SliceData(alias{6}), unsafe.SliceData(recs{{1, 2}}).b)
	fmt.Println(*unsafe.SliceData(gen[string]{"g"}), *data(d), *data([]int{3}))
	h := holder{u: d, n: 2}
	hp := &h
	fmt.Println(*unsafe.SliceData(h.u), *unsafe.SliceData(hp.u))
	var none units
	fmt.Println(unsafe.SliceData(none) == nil)
	var vp unsafe.Pointer = unsafe.Pointer(unsafe.SliceData(d))
	fmt.Println(*(*uint16)(vp))

	b := bytesT("hello")
	fmt.Println(unsafe.String(unsafe.SliceData(b), len(b)))
	fmt.Println(unsafe.String(unsafe.SliceData(b), size(3)), unsafe.String(&b[0], usize(4)))
	var q ptrB = &b[1]
	fmt.Println(unsafe.String(q, 2), len(unsafe.Slice(q, 3)))

	s := name("world")
	fmt.Println(*unsafe.StringData(string(s)), *str(s))

	fmt.Println(unsafe.Slice(&d[0], size(2)), unsafe.Slice(&d[0], usize(3)), unsafe.Slice(p, h.n), unsafe.Slice(p, 2))
	fmt.Println(sl(&d[0], size(2)), sl(&d[0], usize(1)))
	up := uptr(unsafe.Pointer(&b[0]))
	fmt.Println(off(unsafe.Pointer(&b[2]), int8(-1)), off(unsafe.Pointer(&b[0]), uint64(4)), st(&b[0], dur(2)))
	fmt.Println(unsafe.Slice(&b[0], word(3)), unsafe.String(&b[0], word(2)), *(*byte)(unsafe.Add(unsafe.Pointer(up), word(1))), unsafe.Slice(&b[0], two))
	fmt.Println(slp(q, 2), len(unsafe.Slice(q, two)))
	refused(func() { _ = unsafe.Slice(&b[0], h.n-9) })
	refused(func() { _ = unsafe.String(&b[0], h.n-9) })
	refused(func() { _ = sl(&d[0], h.n-9) })
	refused(func() { _ = st(&b[0], dur(-1)) })
	u := units(unsafe.Slice(unsafe.SliceData(d), len(d)))
	u[2] = 77
	fmt.Println(d, *(*uint16)(unsafe.Add(unsafe.Pointer(p), size(4))))
}
