package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

type H = reflect.SliceHeader

func setP[P ~*H](p P, n int)      { (*p).Len = n }
func setG[T any](p *T, v T)       { *p = v }

type header struct {
	Data uintptr
	Len  int
	Cap  int
}
type inner struct {
	id int
	b  []byte
}
type outer struct {
	id int
	header
}
type outer2 struct {
	id int
	h  header
}
type Enum int32
type pf struct {
	n int
	e *Enum
	l []*Enum
}

func hdr(b *[]byte) *H { return (*H)(unsafe.Pointer(b)) }
func mk() []byte       { return []byte("abcdef") }
func main() {
	try("h.Len", func() any { b := mk(); h := hdr(&b); h.Len = 2; return len(b) })
	try("*h", func() any { b := mk(); c := []byte("xy"); *hdr(&b) = *hdr(&c); return string(b) })
	try("&h.Len", func() any { b := mk(); h := hdr(&b); p := &h.Len; *p = 2; return len(b) })
	try("&h.Len next", func() any { b := mk(); h := hdr(&b); p := &h.Len; *p = 2; return h.Len + len(b) })
	try("setP", func() any { b := mk(); setP(hdr(&b), 2); return len(b) })
	try("setG", func() any { b := mk(); h := hdr(&b); c := *h; c.Len = 2; setG(h, c); return len(b) })
	try("refl", func() any { b := mk(); h := hdr(&b); reflect.ValueOf(h).Elem().Field(1).SetInt(2); return len(b) })
	try("outer", func() any { v := inner{1, mk()}; (*outer)(unsafe.Pointer(&v)).Len = 2; return len(v.b) })
	try("outer2", func() any { v := inner{1, mk()}; (*outer2)(unsafe.Pointer(&v)).h.Len = 2; return len(v.b) })
	try("own header", func() any {
		b := mk()
		h := H{}
		p := (*[]byte)(unsafe.Pointer(&h))
		*p = b
		return h.Len
	})
	try("new cast each", func() any {
		var b []byte
		c := mk()
		(*H)(unsafe.Pointer(&b)).Data = uintptr(unsafe.Pointer(&c[0]))
		(*H)(unsafe.Pointer(&b)).Len = 3
		(*H)(unsafe.Pointer(&b)).Cap = 3
		return string(b)
	})
	try("twenty", func() any {
		var bs [20][]byte
		c := mk()
		for i := range bs { (*H)(unsafe.Pointer(&bs[i])).Data = uintptr(unsafe.Pointer(&c[0])) }
		for i := range bs { (*H)(unsafe.Pointer(&bs[i])).Len = 3 }
		for i := range bs { (*H)(unsafe.Pointer(&bs[i])).Cap = 3 }
		n := 0
		for i := range bs { if string(bs[i]) == "abc" { n++ } }
		return n
	})
	field := func(v *pf) unsafe.Pointer { return unsafe.Add(unsafe.Pointer(v), unsafe.Offsetof(v.e)) }
	try("enum store", func() any { v := new(pf); vp := (**int32)(field(v)); *vp = new(int32); **vp = 3; return *v.e })
	try("enum range", func() any { v := new(pf); vp := (**int32)(field(v)); x := int32(4); for _, *vp = range []*int32{&x} {}; return v.e != nil })
	try("enum setG", func() any { v := new(pf); vp := (**int32)(field(v)); setG(vp, new(int32)); return v.e != nil })
	try("enum refl", func() any { v := new(pf); vp := (**int32)(field(v)); reflect.ValueOf(vp).Elem().Set(reflect.ValueOf(new(int32))); return v.e != nil })
	try("list append", func() any { v := new(pf); sp := (*[]unsafe.Pointer)(unsafe.Add(unsafe.Pointer(v), unsafe.Offsetof(v.l))); e := Enum(5); *sp = append(*sp, unsafe.Pointer(&e)); return *v.l[0] })
	try("list elem", func() any { a, e := Enum(1), Enum(5); v := &pf{l: []*Enum{&a}}; sp := (*[]unsafe.Pointer)(unsafe.Add(unsafe.Pointer(v), unsafe.Offsetof(v.l))); (*sp)[0] = unsafe.Pointer(&e); return *v.l[0] })
	try("first word", func() any { v := &pf{}; p := unsafe.Pointer(&v.l); return *(*unsafe.Pointer)(p) == nil })
}
