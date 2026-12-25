package main

// Header stores in the shapes the row does not name: a func literal's own parameter, a pointer to a pointer, an
// embedded header pointer, an unnamed header struct, a defined pointer type, other store statements, and a number
// header built in each order.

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

type uintHeader struct {
	p unsafe.Pointer
	l uint
}

type aliasHeader = sliceHeader

type wrapped sliceHeader

type embeds struct{ *sliceHeader }

type named struct {
	tag string
	hdr *sliceHeader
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

func number(b *[]byte) *reflect.SliceHeader { return (*reflect.SliceHeader)(unsafe.Pointer(b)) }

func setThrough(pp **sliceHeader, n int) { (*pp).Len = n }

func setDouble(pp **sliceHeader, n int) { (**pp).Len = n }

func shapes(data []byte) {
	from := *header(&data)

	try("literal parameter", func() any {
		b := []byte("abcd")
		set := func(h *sliceHeader, n int) { h.Len = n }
		set(header(&b), 2)
		return string(b)
	})
	try("literal parameter whole", func() any {
		var b []byte
		set := func(h *sliceHeader) { *h = from }
		set(header(&b))
		return string(b)
	})
	try("literal parameter called at once", func() any {
		b := []byte("abcd")
		func(h *sliceHeader) { h.Len-- }(header(&b))
		return string(b)
	})
	try("literal parameter in goroutine", func() any {
		b := []byte("abcd")
		done := make(chan bool)
		go func(h *sliceHeader) { h.Len = 2; done <- true }(header(&b))
		<-done
		return string(b)
	})
	try("pointer to pointer field", func() any {
		b := []byte("abcd")
		h := header(&b)
		setThrough(&h, 2)
		return string(b)
	})
	try("pointer to pointer field, twice dereferenced", func() any {
		b := []byte("abcd")
		h := header(&b)
		setDouble(&h, 2)
		return string(b)
	})
	try("pointer to pointer local", func() any {
		b := []byte("abcd")
		h := header(&b)
		pp := &h
		(*pp).Len = 2
		return string(b)
	})
	try("embedded pointer", func() any {
		b := []byte("abcd")
		w := embeds{header(&b)}
		w.Len = 2
		return string(b)
	})
	try("embedded pointer through pointer", func() any {
		b := []byte("abcd")
		w := &embeds{header(&b)}
		w.Len = 2
		w.sliceHeader.Len--
		return string(b)
	})
	try("unnamed struct field", func() any {
		b := []byte("abcd")
		(*struct {
			p    unsafe.Pointer
			n, c int
		})(unsafe.Pointer(&b)).n = 2
		return string(b)
	})
	try("unnamed struct whole", func() any {
		var b []byte
		*(*struct {
			p    unsafe.Pointer
			n, c int
		})(unsafe.Pointer(&b)) = struct {
			p    unsafe.Pointer
			n, c int
		}{from.Data, 2, 2}
		return string(b)
	})
	try("whole from unnamed literal", func() any {
		var b []byte
		*header(&b) = struct {
			Data unsafe.Pointer
			Len  int
			Cap  int
		}{from.Data, 2, 2}
		return string(b)
	})
	try("local type", func() any {
		type localHeader struct {
			Data unsafe.Pointer
			Len  int
			Cap  int
		}
		b := []byte("abcd")
		h := (*localHeader)(unsafe.Pointer(&b))
		h.Len = 2
		return string(b)
	})
	try("alias", func() any {
		b := []byte("abcd")
		h := (*aliasHeader)(unsafe.Pointer(&b))
		h.Len = 2
		return string(b)
	})
	try("defined over the header", func() any {
		b := []byte("abcd")
		h := (*wrapped)(unsafe.Pointer(&b))
		h.Len = 2
		return string(b)
	})
	try("uint length", func() any {
		s := "abcd"
		h := (*uintHeader)(unsafe.Pointer(&s))
		h.l = 2
		h.l--
		return s
	})
	try("string field", func() any {
		s := "abcd"
		(*stringHeader)(unsafe.Pointer(&s)).Len = 2
		return s
	})
	try("struct field of struct", func() any {
		b := []byte("abcd")
		v := named{"t", header(&b)}
		pv := &v
		pv.hdr.Len = 3
		v.hdr.Len--
		return string(b)
	})
	try("slice of pointers", func() any {
		b := []byte("abcd")
		hs := []*sliceHeader{header(&b)}
		hs[0].Len = 2
		return string(b)
	})
	try("map of pointers", func() any {
		b := []byte("abcd")
		m := map[string]*sliceHeader{"a": header(&b)}
		m["a"].Len = 2
		return string(b)
	})
	try("call result", func() any { b := []byte("abcd"); header(&b).Len = 2; return string(b) })
	try("assertion", func() any {
		b := []byte("abcd")
		var x any = header(&b)
		x.(*sliceHeader).Len = 2
		return string(b)
	})
	try("received", func() any {
		b := []byte("abcd")
		ch := make(chan *sliceHeader, 1)
		ch <- header(&b)
		(<-ch).Len = 2
		return string(b)
	})
	try("comma ok target", func() any {
		b := []byte("abcd")
		h := header(&b)
		m := map[string]int{"a": 2}
		var ok bool
		h.Len, ok = m["a"]
		return fmt.Sprint(string(b), ok)
	})
	try("two fields swapped", func() any {
		b, c := []byte("abcd"), []byte("wx")
		h, g := header(&b), header(&c)
		h.Len, g.Len = g.Len, 1
		return string(b) + string(c)
	})
	try("call results", func() any {
		b := []byte("abcd")
		h := header(&b)
		two := func() (int, int) { return 2, 3 }
		h.Len, h.Cap = two()
		return fmt.Sprint(string(b), cap(b))
	})
	try("append after", func() any {
		d := []byte("hi there")
		var b []byte
		h := header(&b)
		*h = sliceHeader{unsafe.Pointer(&d[0]), 2, 4}
		b = append(b, 'Z')
		h.Len++
		return string(b) + string(d)
	})
}

func numbers(data []byte) {
	word := uintptr(unsafe.Pointer(&data[0]))

	try("number: data, len, cap", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		h.Len = 2
		h.Cap = 3
		return fmt.Sprint(string(b), cap(b))
	})
	try("number: data, cap, len", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		h.Cap = 3
		h.Len = 2
		return fmt.Sprint(string(b), cap(b))
	})
	try("number: cap, len, data", func() any {
		var b []byte
		h := number(&b)
		h.Cap = 3
		h.Len = 2
		h.Data = word
		return fmt.Sprint(string(b), cap(b))
	})
	try("number: len, cap, data", func() any {
		var b []byte
		h := number(&b)
		h.Len = 2
		h.Cap = 3
		h.Data = word
		return fmt.Sprint(string(b), cap(b))
	})
	try("number: read back", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		same := h.Data == word
		h.Len, h.Cap = 2, 2
		return fmt.Sprint(same, h.Data == word, h.Len, h.Cap, string(b))
	})
	try("number: interior", func() any {
		var b []byte
		h := number(&b)
		h.Data = uintptr(unsafe.Pointer(&data[3]))
		h.Len = 2
		h.Cap = 2
		return string(b)
	})
	try("number: collected between", func() any {
		var b []byte
		h := number(&b)
		h.Data = number(&data).Data
		runtime.GC()
		h.Len = 2
		runtime.GC()
		h.Cap = 2
		runtime.GC()
		return string(b)
	})
	try("number: variable replaced", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		h.Len, h.Cap = 2, 2
		b = []byte("xyz")
		h.Len = 1
		return fmt.Sprint(string(b), h.Data == word)
	})
	try("number: variable replaced before the lengths", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		b = []byte("xyz")
		h.Len = 1
		return fmt.Sprint(string(b), h.Data == word, cap(b))
	})
	try("number: data twice", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		h.Data = uintptr(unsafe.Pointer(&data[1]))
		h.Len, h.Cap = 2, 2
		return string(b)
	})
	try("number: to nil", func() any {
		b := []byte("abc")
		h := number(&b)
		h.Len = 0
		h.Cap = 0
		h.Data = 0
		return fmt.Sprint(b == nil, len(b), h.Data)
	})
	try("number: data to nil first", func() any {
		b := []byte("abc")
		h := number(&b)
		h.Data = 0
		h.Len = 0
		h.Cap = 0
		return fmt.Sprint(b == nil, len(b), h.Data)
	})
	try("number: shrink then grow", func() any {
		b := []byte("abcd")
		h := number(&b)
		h.Len = 1
		h.Len = 3
		return string(b)
	})
	try("number: rebuilt twice", func() any {
		var b []byte
		h := number(&b)
		h.Data = word
		h.Len = 2
		h.Cap = 2
		first := string(b)
		other := []byte("wxyz")
		h.Data = uintptr(unsafe.Pointer(&other[0]))
		h.Len = 3
		h.Cap = 4
		return first + string(b)
	})
	try("number: string from bytes", func() any {
		var s string
		h := (*reflect.StringHeader)(unsafe.Pointer(&s))
		h.Data = word
		runtime.GC()
		h.Len = 2
		return s
	})
	try("number: string length first", func() any {
		var s string
		h := (*reflect.StringHeader)(unsafe.Pointer(&s))
		h.Len = 2
		h.Data = word
		return s
	})
	try("number: writes share", func() any {
		d := []byte("hi there")
		var b []byte
		h := number(&b)
		h.Data = uintptr(unsafe.Pointer(&d[0]))
		h.Len = 2
		h.Cap = 2
		b[0] = 'H'
		return string(d)
	})
}

func main() {
	data := []byte("hi there")
	shapes(data)
	numbers(data)
}
