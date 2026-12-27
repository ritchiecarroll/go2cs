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

// A defined pointer type, and one over a header-shaped struct that views nothing.
type headerPointer *sliceHeader

type numPointer *numHeader

// The header's fields promoted through an embedded pointer.
type embedded struct{ *sliceHeader }

type nested struct{ embedded }

// A header that is a field of a struct laid over another struct.
type record struct {
	id int
	b  []byte
	n  int
}

type recordView struct {
	id int
	h  sliceHeader
	n  int
}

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

func setThrough(h **sliceHeader, n int) { (*h).Len = n }

func setDefined(h headerPointer, n int) { h.Len = n }

func setDefinedWhole(h headerPointer, o sliceHeader) { *h = o }

func setEmbedded(e embedded, n int) { e.Len = n }

func (e *embedded) trimEmbedded(n int) { e.Len = n }

func copyNum(dst, src *reflect.SliceHeader) { *dst = *src }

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
	try("whole, defined pointer", func() any { var b []byte; h := headerPointer(header(&b)); *h = from; return string(b) })
	try("whole, defined parameter", func() any { var b []byte; setDefinedWhole(header(&b), from); return string(b) })
	try("whole, defined pair", func() any {
		var b []byte
		n := 0
		h := headerPointer(header(&b))
		*h, n = from, 1
		return fmt.Sprint(string(b), n)
	})
	try("whole, embedded pointer", func() any { var b []byte; e := embedded{header(&b)}; *e.sliceHeader = from; return string(b) })
	try("whole, unnamed literal", func() any {
		var b []byte
		*header(&b) = struct {
			Data unsafe.Pointer
			Len  int
			Cap  int
		}{unsafe.Pointer(&data[0]), 2, 2}
		return string(b)
	})
	try("whole, unnamed pair", func() any {
		var b, c []byte
		*header(&b), *header(&c) = struct {
			Data unsafe.Pointer
			Len  int
			Cap  int
		}{unsafe.Pointer(&data[0]), 2, 2}, from
		return string(b) + string(c)
	})
	try("whole, through an unnamed struct", func() any {
		var b []byte
		*(*struct {
			Data unsafe.Pointer
			Len  int
			Cap  int
		})(unsafe.Pointer(&b)) = from
		return string(b)
	})
	try("whole, number parameters", func() any {
		var b []byte
		copyNum((*reflect.SliceHeader)(unsafe.Pointer(&b)), (*reflect.SliceHeader)(unsafe.Pointer(&data)))
		return string(b)
	})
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
	try("field, inline slice words", func() any {
		s := []int{1, 2, 3}
		t := []int{7, 8, 9}
		(*sliceHeader)(unsafe.Pointer(&s)).Data = unsafe.Pointer(&t[0])
		(*sliceHeader)(unsafe.Pointer(&s)).Len = 2
		return fmt.Sprint(s, cap(s))
	})
	try("field, inline string words", func() any {
		s, t := "hello", "world"
		(*stringHeader)(unsafe.Pointer(&s)).Data = (*stringHeader)(unsafe.Pointer(&t)).Data
		(*stringHeader)(unsafe.Pointer(&s)).Len = 2
		return s
	})
	try("field, reflect.StringHeader", func() any {
		s := "hello"
		h := (*reflect.StringHeader)(unsafe.Pointer(&s))
		h.Len = 3
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len--
		return s
	})
	try("field, bytes to string inline", func() any {
		b := []byte("abc")
		var s string
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&b)).Data
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = len(b)
		return s
	})
	try("field, inline cap then len", func() any {
		s := []int{1, 2, 3}
		(*sliceHeader)(unsafe.Pointer(&s)).Cap = 2
		(*sliceHeader)(unsafe.Pointer(&s)).Len = 2
		return fmt.Sprint(s, cap(s))
	})
	try("field, inline into a nil slice", func() any {
		t := []int{7, 8, 9}
		var s []int
		(*sliceHeader)(unsafe.Pointer(&s)).Data = unsafe.Pointer(&t[1])
		(*sliceHeader)(unsafe.Pointer(&s)).Len = 1
		(*sliceHeader)(unsafe.Pointer(&s)).Cap = 2
		s[0] = 80
		return fmt.Sprint(s, cap(s), t)
	})
	try("field, string to bytes inline", func() any {
		s := "abcdef"[1:4]
		var b []byte
		(*reflect.SliceHeader)(unsafe.Pointer(&b)).Data = (*reflect.StringHeader)(unsafe.Pointer(&s)).Data
		(*reflect.SliceHeader)(unsafe.Pointer(&b)).Cap = len(s)
		(*reflect.SliceHeader)(unsafe.Pointer(&b)).Len = len(s)
		return fmt.Sprint(string(b), cap(b))
	})
	try("field, two views of one variable", func() any {
		t := []int{7, 8, 9}
		var s []int
		h, g := (*sliceHeader)(unsafe.Pointer(&s)), (*sliceHeader)(unsafe.Pointer(&s))
		h.Data = unsafe.Pointer(&t[0])
		g.Len = 1
		h.Cap = 3
		return fmt.Sprint(s, cap(s), h.Len, g.Cap)
	})
	try("field, inline, two variables in turn", func() any {
		b, c := []byte("abc"), []byte("defg")
		var s, t string
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&b)).Data
		(*reflect.StringHeader)(unsafe.Pointer(&t)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&c)).Data
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = len(b)
		(*reflect.StringHeader)(unsafe.Pointer(&t)).Len = len(c)
		return s + " " + t
	})
	try("field, inline through a struct's fields", func() any {
		var x struct {
			s string
			b []byte
		}
		c := []byte("abc")
		(*stringHeader)(unsafe.Pointer(&x.s)).Data = (*sliceHeader)(unsafe.Pointer(&c)).Data
		(*stringHeader)(unsafe.Pointer(&x.s)).Len = 2
		(*sliceHeader)(unsafe.Pointer(&x.b)).Data = (*sliceHeader)(unsafe.Pointer(&c)).Data
		(*sliceHeader)(unsafe.Pointer(&x.b)).Cap = 3
		(*sliceHeader)(unsafe.Pointer(&x.b)).Len = 3
		return x.s + " " + string(x.b)
	})
	try("field, inline, collected between", func() any {
		b := []byte("abc")
		var s string
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&b)).Data
		runtime.GC()
		runtime.Gosched()
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = len(b)
		return s
	})
	try("field, assigned between", func() any {
		s := []int{1, 2, 3}
		(*sliceHeader)(unsafe.Pointer(&s)).Cap = 2
		s = []int{4, 5, 6, 7}
		(*sliceHeader)(unsafe.Pointer(&s)).Len = 3
		return fmt.Sprint(s, cap(s))
	})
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
	try("field, pointer to pointer", func() any { b := []byte("abc"); h := header(&b); setThrough(&h, 2); return string(b) })
	try("field, local pointer to pointer", func() any {
		b := []byte("abc")
		h := header(&b)
		p := &h
		(*p).Len = 2
		(**p).Len--
		return string(b)
	})
	try("field, defined pointer", func() any {
		b := []byte("abc")
		h := headerPointer(header(&b))
		h.Len--
		(*h).Cap = 2
		return fmt.Sprint(string(b), cap(b))
	})
	try("field, defined cast", func() any { b := []byte("abc"); headerPointer(unsafe.Pointer(&b)).Len = 2; return string(b) })
	try("field, defined parameter", func() any { b := []byte("abc"); setDefined(header(&b), 2); return string(b) })
	try("field, defined no view", func() any { h := numPointer(&numHeader{}); h.Len = 2; h.Len++; return *h })
	try("field, embedded pointer", func() any { b := []byte("abc"); e := embedded{header(&b)}; e.Len = 2; return string(b) })
	try("field, pointer to embedded", func() any { b := []byte("abc"); e := &embedded{header(&b)}; e.Len--; return string(b) })
	try("field, embedded twice", func() any {
		b := []byte("abc")
		e := nested{embedded{header(&b)}}
		e.Len, e.Cap = 1, 2
		return string(b)
	})
	try("field, embedded parameter", func() any { b := []byte("abc"); setEmbedded(embedded{header(&b)}, 2); return string(b) })
	try("field, embedded receiver", func() any { b := []byte("abc"); e := embedded{header(&b)}; e.trimEmbedded(2); return string(b) })
	try("field, unnamed struct", func() any {
		b := []byte("abc")
		(*struct {
			p    unsafe.Pointer
			n, c int
		})(unsafe.Pointer(&b)).n = 2
		return string(b)
	})
	try("field, data stored last", func() any {
		var b []byte
		sh, bh := (*reflect.StringHeader)(unsafe.Pointer(&greeting)), (*reflect.SliceHeader)(unsafe.Pointer(&b))
		bh.Len = sh.Len
		runtime.GC()
		bh.Data = sh.Data
		runtime.GC()
		bh.Cap = len(greeting)
		return string(b)
	})
	try("field of a viewed struct", func() any {
		r := record{7, []byte("hello"), 9}
		(*recordView)(unsafe.Pointer(&r)).h.Len = 4
		v := (*recordView)(unsafe.Pointer(&r))
		v.h.Len--
		v.h.Cap = 3
		v.id++
		v.n--
		return fmt.Sprint(r.id, string(r.b), cap(r.b), r.n, v.h.Len)
	})
	try("field of a viewed struct, whole", func() any {
		r := record{7, []byte("hello"), 9}
		v := (*recordView)(unsafe.Pointer(&r))
		v.h = sliceHeader{unsafe.Pointer(&r.b[1]), 3, 4}
		runtime.GC()
		return fmt.Sprint(r.id, string(r.b), cap(r.b), r.n)
	})
	try("field of a viewed struct, append", func() any {
		var r record
		v := (*recordView)(unsafe.Pointer(&r))
		for i := range 3 {
			next := make([]byte, i+1)
			copy(next, r.b)
			next[i] = byte('a' + i)
			v.h = *header(&next)
		}
		return string(r.b)
	})
	// Data points into an array of another element type: the file name fsnotify v1.5 to v1.9 reads on Windows, UTF-16 in
	// the []byte the system filled, and the bytes of an []int32.
	try("field, uint16s in bytes", func() any {
		buffer := []byte{0xff, 0xff, 'a', 'a', '.', '.', 't', 't'}
		var name []uint16
		sh := (*reflect.SliceHeader)(unsafe.Pointer(&name))
		sh.Data = uintptr(unsafe.Pointer(&buffer[2]))
		sh.Len = 3
		sh.Cap = 3
		runtime.GC()
		before := fmt.Sprintf("%x", name)
		name[0] = 0x6262
		buffer[4], buffer[5] = '-', '-'
		runtime.KeepAlive(buffer)
		return fmt.Sprintf("%s %x %s %d %d", before, name, buffer[2:], len(name), cap(name))
	})
	try("field, a struct over the buffer", func() any {
		type info struct {
			Next, Action, Length uint32
			Name                 uint16
		}
		var array [32]byte
		texts := ""
		for _, buffer := range [][]byte{make([]byte, 32), array[:]} {
			copy(buffer[20:], "aabbcc")
			raw := (*info)(unsafe.Pointer(&buffer[8]))
			var name []uint16
			sh := (*reflect.SliceHeader)(unsafe.Pointer(&name))
			sh.Data = uintptr(unsafe.Pointer(&raw.Name))
			sh.Len, sh.Cap = 3, 3
			runtime.GC()
			texts += fmt.Sprintf("%x ", name)
			name[1], raw.Name = 0x2d2d, 0x2e2e
			texts += fmt.Sprintf("%s ", buffer[20:26])
		}
		return texts
	})
	try("field, int32s as bytes", func() any {
		numbers := []int32{0x01010101, 0x02020202, 0x03030303}
		var b []byte
		from, to := (*reflect.SliceHeader)(unsafe.Pointer(&numbers)), (*reflect.SliceHeader)(unsafe.Pointer(&b))
		to.Data, to.Len, to.Cap = from.Data, from.Len*4, from.Cap*4
		b[4], b[5], b[6], b[7] = 9, 9, 9, 9
		numbers[2] = 0
		to.Len--
		return fmt.Sprintf("%x %x %d %d", numbers, b, len(b), cap(b))
	})
	try("field, bytes in the middle of int32s", func() any {
		numbers := []int32{0x01010101, 0x02020202, 0x03030303}
		var b []byte
		h := header(&b)
		h.Data = unsafe.Pointer(&numbers[1])
		h.Len, h.Cap = 4, 8
		b = append(b, 7, 7, 7, 7)
		return fmt.Sprintf("%x %x", numbers, b)
	})
	try("field, no view", func() any { h := &numHeader{}; p := &h.Len; *p = 4; h.Cap++; return *h })
}

func main() {
	data := []byte("hi there")
	wholeStores(data)
	fieldStores(data)
}
