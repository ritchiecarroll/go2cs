// A pointer to a field of a struct that is an element of an array in a struct laid out as in Go, `&h.S[1].Y`, is a place like any other: it equals
// the pointer moved there, finds the same map entry, and unsafe.Slice and an array view start at it. It named no address of its own, so
// unsafe.Slice refused it, and over a byte slice a map kept two entries for one pointer.
package main

import (
	"fmt"
	"unsafe"
)

type in struct{ X, Y uint32 }
type box struct {
	A uint64
	S [2]in
	N struct{ T [2]in }
	F [4]uint16
	Z uint64
}

func at[T any](p unsafe.Pointer, o uintptr) *T { return (*T)(unsafe.Add(p, o)) }
func find(ps []*uint32, p *uint32) int {
	for i, q := range ps {
		if p == q {
			return i
		}
	}
	return -1
}

func places(name string, h *box) {
	b := unsafe.Pointer(h)
	q := at[uint32](b, 20)
	r := &h.S[1].Y
	s := &h.S[1]
	fmt.Println(name, q == r, r == &h.S[1].Y, r == &s.Y, at[in](b, 16) == s, q == &s.Y, q == &at[in](b, 16).Y)
	fmt.Println(uintptr(unsafe.Pointer(q)) == uintptr(unsafe.Pointer(r)), unsafe.Pointer(q) == unsafe.Pointer(r), any(q) == any(r))
	m := map[*uint32]int{r: 1}
	m[q]++
	fmt.Println(len(m), m[r], find([]*uint32{&h.S[0].Y, r, q}, q))
	*q = 5
	*r++
	fmt.Println(h.S, *q, at[uint32](b, 28) == &h.N.T[0].Y, unsafe.Add(unsafe.Pointer(&h.S[0].X), 12) == unsafe.Pointer(r))
	e := (*[4]uint32)(unsafe.Pointer(&h.S))
	fmt.Println(&e[3] == r, &e[3] == q)
	t := unsafe.Slice(&h.S[0].X, 4)
	fmt.Println(&t[3] == r, &t[3] == q, &t[2] == &h.S[1].X)
}

func pointers() {
	places("new", &box{})
	var v box
	places("var", &v)
	vs := make([]box, 2)
	places("slice", &vs[1])
	raw := make([]byte, 72)
	places("bytes", (*box)(unsafe.Pointer(&raw[8])))
}

type flat struct {
	A, B uint32
	C    uint64
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func slices(h *box) {
	try("elem field, same type", func() { t := unsafe.Slice(&h.S[0].X, 4); t[3] = 7; fmt.Println(t, h.S) })
	try("elem field, one", func() { t := unsafe.Slice(&h.S[1].Y, 1); t[0]++; fmt.Println(t, h.S) })
	try("elem field as bytes", func() { t := unsafe.Slice((*byte)(unsafe.Pointer(&h.S[1].X)), 8); t[0] = 9; fmt.Println(t, h.S) })
	try("elem", func() { t := unsafe.Slice(&h.S[0], 2); t[1].X = 1; fmt.Println(t, h.S) })
	try("elem as bytes", func() { t := unsafe.Slice((*byte)(unsafe.Pointer(&h.S[1])), 8); t[4] = 3; fmt.Println(t, h.S) })
	try("nested elem field", func() { t := unsafe.Slice(&h.N.T[0].Y, 2); t[1] = 2; fmt.Println(t, h.N) })
	try("field", func() { t := unsafe.Slice(&h.Z, 1); t[0] = 2; fmt.Println(t, h.Z) })
	try("field as bytes", func() { t := unsafe.Slice((*byte)(unsafe.Pointer(&h.Z)), 8); t[1] = 2; fmt.Println(t, h.Z) })
	try("whole as bytes", func() { t := unsafe.Slice((*byte)(unsafe.Pointer(h)), 56); t[8] = 5; fmt.Println(t, h.S) })
	try("array elem", func() { t := unsafe.Slice(&h.F[1], 3); t[2] = 5; fmt.Println(t, h.F) })
	try("array of field cast", func() { t := (*[2]uint32)(unsafe.Pointer(&h.S[1].X)); t[1] = 8; fmt.Println(*t, h.S) })
	try("string", func() { s := unsafe.String((*byte)(unsafe.Pointer(&h.S[1].X)), 4); fmt.Println(len(s), s[0]) })
}

func cuts() {
	fmt.Println("new")
	slices(&box{})
	fmt.Println("var")
	var v box
	slices(&v)
	fmt.Println("slice")
	vs := make([]box, 2)
	slices(&vs[1])
	fmt.Println("bytes")
	raw := make([]byte, 72)
	slices((*box)(unsafe.Pointer(&raw[8])))
	fmt.Println("flat")
	f := &flat{1, 2, 3}
	try("flat field", func() { t := unsafe.Slice(&f.A, 2); t[1] = 9; fmt.Println(t, *f) })
	fs := make([]flat, 2)
	try("flat slice", func() { t := unsafe.Slice(&fs[0].A, 4); t[1] = 9; fmt.Println(t, fs[0]) })
	fa := [3]flat{}
	try("flat array", func() { t := unsafe.Slice(&fa[1].A, 4); t[1] = 9; fmt.Println(t, fa) })
}

func main() {
	pointers()
	cuts()
}
