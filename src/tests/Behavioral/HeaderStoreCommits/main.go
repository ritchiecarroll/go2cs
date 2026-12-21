package main

// A slice or a string built or resized by storing its HEADER through a reinterpreted pointer: whole (`*h = o`) and a
// field at a time (`h.Len = n`), through reflect's header types and a program's own. Every arm must change the variable
// the header views. The store may be written at the conversion, through a pointer variable, a parameter, a receiver, a
// captured pointer or a struct field, and the pointer may reach a function as an unsafe.Pointer from a variable's
// address, a struct field's address or an interface's data word, which is how json-iterator's reflect2 stores a []byte
// field. Each arm recovers, so a failing arm prints its panic and the arms after it still run.

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

type stringHeader struct {
	Data unsafe.Pointer
	Len  int
}

// reflect.SliceHeader's shape, declared by the program.
type numHeader struct {
	Data uintptr
	Len  int
	Cap  int
}

type eface struct{ rtype, data unsafe.Pointer }

type first struct{ B []byte }

type second struct {
	N int64
	B []byte
}

type holder struct{ h *sliceHeader }

var greeting = "good day"

// The zero-copy conversion many packages carry: Data is stored first, while the header still says Len 0 and Cap 0.
func stringBytes(s *string) (b []byte) {
	sh := (*reflect.StringHeader)(unsafe.Pointer(s))
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	bh.Data = sh.Data
	bh.Len = sh.Len
	bh.Cap = sh.Len
	return b
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func header(b *[]byte) *sliceHeader { return (*sliceHeader)(unsafe.Pointer(b)) }

func dataWord(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).data }

func add(p unsafe.Pointer, offset uintptr) unsafe.Pointer { return unsafe.Pointer(uintptr(p) + offset) }

// reflect2's UnsafeSliceType.UnsafeSet.
func unsafeSet(ptr, val unsafe.Pointer) { *(*sliceHeader)(ptr) = *(*sliceHeader)(val) }

func setWhole(h *sliceHeader, o sliceHeader) { *h = o }

func setThenTrim(h *sliceHeader, o sliceHeader) {
	*h = o
	h.Len--
}

func setLen(h *sliceHeader, n int) { h.Len = n }

func setNumLen(h *reflect.SliceHeader, n int) { h.Len = n }

func forward(h *sliceHeader, o sliceHeader) { setWhole(h, o) }

func setPointed(h **sliceHeader, o sliceHeader) { **h = o }

func swap(a, b *sliceHeader) { *a, *b = *b, *a }

func setInLiterals(h *sliceHeader, o sliceHeader) {
	func() { *h = o }()
	func() { h.Len = 1 }()
}

func setDeferred(h *sliceHeader, o sliceHeader) { defer func() { *h = o }() }

func readLen(h *sliceHeader) int { return h.Len }

func (h *sliceHeader) set(o sliceHeader) { *h = o }

func (h *sliceHeader) trim(n int) { h.Len = n }

func (h *stringHeader) set(o stringHeader) { *h = o }

func wholeStores(data []byte) {
	from := *header(&data)

	try("whole, cast", func() any {
		var b []byte
		*(*sliceHeader)(unsafe.Pointer(&b)) = *(*sliceHeader)(unsafe.Pointer(&data))
		return string(b)
	})
	try("whole, literal", func() any {
		b := []byte("abc")
		*(*sliceHeader)(unsafe.Pointer(&b)) = sliceHeader{unsafe.Pointer(&data[0]), 2, 2}
		return string(b)
	})
	try("whole, variable", func() any { var b []byte; h := header(&b); *h = from; return string(b) })
	try("whole, reflect.SliceHeader", func() any {
		var b []byte
		*(*reflect.SliceHeader)(unsafe.Pointer(&b)) = *(*reflect.SliceHeader)(unsafe.Pointer(&data))
		runtime.GC()
		return string(b)
	})
	try("whole, reflect.StringHeader", func() any {
		s, t := "", "yo"
		*(*reflect.StringHeader)(unsafe.Pointer(&s)) = *(*reflect.StringHeader)(unsafe.Pointer(&t))
		runtime.GC()
		return s
	})
	try("whole, string", func() any {
		var s string
		*(*stringHeader)(unsafe.Pointer(&s)) = stringHeader{unsafe.Pointer(&data[0]), 2}
		return s
	})
	try("whole, ints", func() any {
		var b []int
		e := []int{1, 2}
		unsafeSet(unsafe.Pointer(&b), unsafe.Pointer(&e))
		return b
	})
	try("whole, field address", func() any { var v second; unsafeSet(unsafe.Pointer(&v.B), unsafe.Pointer(&data)); return string(v.B) })
	try("whole, first field", func() any { v := &first{}; unsafeSet(dataWord(v), unsafe.Pointer(&data)); return string(v.B) })
	try("whole, data word", func() any { v := &second{}; unsafeSet(add(dataWord(v), 8), unsafe.Pointer(&data)); return string(v.B) })
	try("whole, reflect.New", func() any {
		p := reflect.New(reflect.TypeOf(second{}))
		unsafeSet(add(p.UnsafePointer(), 8), unsafe.Pointer(&data))
		return string(p.Elem().Interface().(second).B)
	})
	try("whole, parameter", func() any { var b []byte; setWhole(header(&b), from); return string(b) })
	try("whole, parameter then field", func() any { var b []byte; setThenTrim(header(&b), from); return string(b) })
	try("whole, forwarded", func() any { var b []byte; h := header(&b); forward(h, from); return string(b) })
	try("whole, pointer to pointer", func() any { var b []byte; h := header(&b); setPointed(&h, from); return string(b) })
	try("whole, receiver", func() any { var b []byte; header(&b).set(from); return string(b) })
	try("whole, string receiver", func() any {
		s := "abc"
		(*stringHeader)(unsafe.Pointer(&s)).set(stringHeader{unsafe.Pointer(&data[0]), 2})
		return s
	})
	try("whole, struct field", func() any { var b []byte; v := holder{header(&b)}; *v.h = from; return string(b) })
	try("whole, captured", func() any { var b []byte; h := header(&b); func() { *h = from }(); return string(b) })
	try("whole, captured parameter", func() any { var b []byte; setInLiterals(header(&b), from); return string(b) })
	try("whole, deferred", func() any { var b []byte; setDeferred(header(&b), from); return string(b) })
	try("whole, swap", func() any {
		a, b := []byte("abc"), []byte("de")
		swap(header(&a), header(&b))
		return string(a) + string(b)
	})
	try("whole, pair", func() any {
		a, b := []byte("abc"), []byte("de")
		*header(&a), *header(&b) = from, sliceHeader{}
		return fmt.Sprint(string(a), b == nil)
	})
	try("whole, comma ok", func() any {
		var b []byte
		var ok bool
		m := map[int]sliceHeader{1: from}
		*header(&b), ok = m[1]
		return fmt.Sprint(string(b), ok)
	})
	try("whole, for post", func() any {
		var b []byte
		for h, i := header(&b), 0; i < 1; *h = from {
			i++
		}
		return string(b)
	})
	try("whole, zero", func() any { b := []byte("abc"); *header(&b) = sliceHeader{}; return b == nil })
	try("whole, shared", func() any { var b []byte; c := []byte("xyz"); *header(&b) = *header(&c); b[0] = 'X'; return string(c) })
	try("whole, no view", func() any { h, g := new(sliceHeader), new(sliceHeader); *h = from; *g = *h; return g.Len })
}

func fieldStores(data []byte) {
	from := *header(&data)

	try("field, variable", func() any { b := []byte("abc"); h := header(&b); h.Len = 2; return string(b) })
	try("field, cast", func() any { b := []byte("abc"); (*sliceHeader)(unsafe.Pointer(&b)).Len = 2; return string(b) })
	try("field, dereferenced", func() any { b := []byte("abc"); h := header(&b); (*h).Len = 2; return string(b) })
	try("field, parameter", func() any { b := []byte("abc"); h := header(&b); setLen(h, 2); return string(b) })
	try("field, receiver", func() any { b := []byte("abc"); h := header(&b); h.trim(2); return string(b) })
	try("field, struct field", func() any { b := []byte("abc"); v := &holder{header(&b)}; v.h.Len -= 1; return string(b) })
	try("field, read", func() any { b := []byte("abc"); h := header(&b); return readLen(h) })
	try("field, tuple", func() any { var b []byte; h := header(&b); h.Data, h.Len, h.Cap = from.Data, 2, 2; return string(b) })
	try("field, reflect.SliceHeader", func() any {
		b := []byte("abc")
		h := (*reflect.SliceHeader)(unsafe.Pointer(&b))
		h.Len = 2
		return string(b)
	})
	try("field, reflect cast", func() any { b := []byte("abc"); (*reflect.SliceHeader)(unsafe.Pointer(&b)).Len--; return string(b) })
	try("field, reflect parameter", func() any {
		b := []byte("abc")
		setNumLen((*reflect.SliceHeader)(unsafe.Pointer(&b)), 2)
		return string(b)
	})
	try("field, own number header", func() any {
		b := []byte("abc")
		h := (*numHeader)(unsafe.Pointer(&b))
		h.Len = 2
		h.Cap = 2
		return fmt.Sprint(string(b), cap(b))
	})
	try("field, bytes to string", func() any {
		b := []byte("abc")
		var s string
		bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
		sh := (*reflect.StringHeader)(unsafe.Pointer(&s))
		sh.Data = bh.Data
		sh.Len = bh.Len
		return s
	})
	try("field, string to bytes", func() any { s := fmt.Sprint("abc", len(data)); return string(stringBytes(&s)) })
	try("field, literal to bytes", func() any { s := "abc"; return string(stringBytes(&s)) })
	try("field, package string to bytes", func() any { return string(stringBytes(&greeting)) })
	try("field, no view", func() any { h := &numHeader{}; p := &h.Len; *p = 4; h.Cap++; return *h })
}

func main() {
	data := []byte("hi there")
	wholeStores(data)
	fieldStores(data)
}
