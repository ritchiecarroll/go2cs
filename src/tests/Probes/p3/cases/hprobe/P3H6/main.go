package main

// The fold's new surface: a defined pointer type in each position, deeper pointers, embeds at two levels, and
// stores through several inline views with an ordinary assignment between them.

import (
	"fmt"
	"reflect"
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

type hp *sliceHeader

type shp *stringHeader

type rhp *reflect.SliceHeader

type span struct {
	p unsafe.Pointer
	n int
}

type sp *span

type holder struct {
	tag string
	p   hp
}

type inner struct{ *sliceHeader }

type outer struct {
	inner
	tag string
}

type outerPtr struct {
	*inner
}

type numbered struct{ *reflect.SliceHeader }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func header(b *[]byte) *sliceHeader { return (*sliceHeader)(unsafe.Pointer(b)) }

func setHP(p hp, n int) { p.Len = n }

func setHPWhole(p hp, o sliceHeader) { *p = o }

func setHPPtr(pp *hp, n int) { (*pp).Len = n }

func retHP(b *[]byte) hp { return hp(header(b)) }

func set3(ppp ***sliceHeader, n int) { (**ppp).Len = n }

func whole2(pp **sliceHeader, o sliceHeader) { **pp = o }

func (o *outer) shrink() { o.Len-- }

func (o outer) shrinkValue() { o.Len-- }

func definedPointers(data []byte) {
	from := *header(&data)

	try("defined local", func() any {
		b := []byte("abcd")
		var p hp = hp(header(&b))
		p.Len = 2
		return string(b)
	})
	try("defined inline", func() any {
		b := []byte("abcd")
		hp(header(&b)).Len = 2
		return string(b)
	})
	try("defined from unsafe", func() any {
		b := []byte("abcd")
		p := hp(unsafe.Pointer(&b))
		p.Len = 3
		p.Len--
		return string(b)
	})
	try("defined parameter", func() any {
		b := []byte("abcd")
		setHP(hp(header(&b)), 2)
		return string(b)
	})
	try("defined parameter whole", func() any {
		var b []byte
		setHPWhole(retHP(&b), sliceHeader{from.Data, 2, 2})
		return string(b)
	})
	try("defined whole local", func() any {
		var b []byte
		p := retHP(&b)
		*p = from
		return fmt.Sprint(string(b), cap(b) == cap(data))
	})
	try("defined whole from pointer", func() any {
		var b []byte
		p, q := retHP(&b), retHP(&data)
		*p = *q
		return string(b)
	})
	try("defined through pointer", func() any {
		b := []byte("abcd")
		p := retHP(&b)
		setHPPtr(&p, 2)
		return string(b)
	})
	try("defined in struct", func() any {
		b := []byte("abcd")
		x := holder{"t", retHP(&b)}
		x.p.Len = 3
		px := &x
		px.p.Len--
		return string(b)
	})
	try("defined in slice and map", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		ps := []hp{retHP(&b)}
		m := map[int]hp{1: retHP(&c)}
		ps[0].Len = 2
		m[1].Len = 1
		return string(b) + string(c)
	})
	try("defined tuple and compound", func() any {
		b := []byte("abcd")
		p := retHP(&b)
		p.Len, p.Cap = 3, 3
		p.Len -= 1
		p.Len++
		p.Len--
		return fmt.Sprint(string(b), cap(b))
	})
	try("defined string header", func() any {
		s := "abcd"
		p := shp(unsafe.Pointer(&s))
		p.Len = 2
		return s
	})
	try("defined number header", func() any {
		b := []byte("abcd")
		p := rhp(unsafe.Pointer(&b))
		p.Len = 2
		return string(b)
	})
	try("defined over a plain struct", func() any {
		s := span{nil, 5}
		var q sp = &s
		q.n = 2
		q.n++
		return s.n
	})
	try("defined read", func() any {
		b := []byte("abcd")
		p := retHP(&b)
		return fmt.Sprint(p.Len, p.Cap, p.Data == unsafe.Pointer(&b[0]))
	})
}

func deeper(data []byte) {
	from := *header(&data)

	try("three stars parameter", func() any {
		b := []byte("abcd")
		h := header(&b)
		pp := &h
		set3(&pp, 2)
		return string(b)
	})
	try("three stars local", func() any {
		b := []byte("abcd")
		h := header(&b)
		pp := &h
		ppp := &pp
		(**ppp).Len = 2
		(*(*ppp)).Len--
		return string(b)
	})
	try("whole through two", func() any {
		var b []byte
		h := header(&b)
		whole2(&h, sliceHeader{from.Data, 3, 3})
		return string(b)
	})
	try("whole through two local", func() any {
		var b []byte
		h := header(&b)
		pp := &h
		**pp = from
		(*pp).Len = 1
		return string(b)
	})
	try("pointer to pointer in struct", func() any {
		b := []byte("abcd")
		h := header(&b)
		x := struct{ pp **sliceHeader }{&h}
		(*x.pp).Len = 2
		return string(b)
	})
	try("pointer swapped under the pointer", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		h := header(&b)
		pp := &h
		(*pp).Len = 2
		*pp = header(&c)
		(*pp).Len = 1
		return string(b) + string(c)
	})
}

func embedded(data []byte) {
	try("embed in embed", func() any {
		b := []byte("abcd")
		o := outer{inner{header(&b)}, "t"}
		o.Len = 3
		o.inner.Len--
		return string(b)
	})
	try("embed in embed through pointer", func() any {
		b := []byte("abcd")
		o := &outer{inner{header(&b)}, "t"}
		o.Len = 3
		o.sliceHeader.Len--
		o.Len++
		o.Len -= 2
		return string(b)
	})
	try("embedded pointer to embed", func() any {
		b := []byte("abcd")
		o := outerPtr{&inner{header(&b)}}
		o.Len = 2
		return string(b)
	})
	try("embed method pointer receiver", func() any {
		b := []byte("abcd")
		o := outer{inner{header(&b)}, "t"}
		o.shrink()
		return string(b)
	})
	try("embed method value receiver", func() any {
		b := []byte("abcd")
		o := outer{inner{header(&b)}, "t"}
		o.shrinkValue()
		return string(b)
	})
	try("embed whole", func() any {
		var b []byte
		o := outer{inner{header(&b)}, "t"}
		*o.sliceHeader = sliceHeader{unsafe.Pointer(&data[0]), 2, 2}
		return string(b)
	})
	try("embedded number header", func() any {
		b := []byte("abcd")
		w := numbered{(*reflect.SliceHeader)(unsafe.Pointer(&b))}
		w.Len = 2
		return string(b)
	})
	try("embed in slice element", func() any {
		b := []byte("abcd")
		os := []outer{{inner{header(&b)}, "t"}}
		os[0].Len = 2
		return string(b)
	})
	try("embed read", func() any {
		b := []byte("abcd")
		o := outer{inner{header(&b)}, "t"}
		return fmt.Sprint(o.Len, o.Cap)
	})
}

func inlineViews(data []byte) {
	type hdr struct {
		p    unsafe.Pointer
		n, c int
	}

	try("inline: data, len, cap", func() any {
		var s []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		(*hdr)(unsafe.Pointer(&s)).n = 2
		(*hdr)(unsafe.Pointer(&s)).c = 4
		return fmt.Sprint(string(s), cap(s))
	})
	try("inline: assigned between data and len", func() any {
		var s []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		s = []byte("xyz")
		(*hdr)(unsafe.Pointer(&s)).n = 1
		return fmt.Sprint(string(s), cap(s))
	})
	try("inline: nil between data and len", func() any {
		var s []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		s = nil
		(*hdr)(unsafe.Pointer(&s)).n = 0
		return fmt.Sprint(s == nil, len(s))
	})
	try("inline: assigned between len and cap", func() any {
		var s []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		(*hdr)(unsafe.Pointer(&s)).n = 2
		s = []byte("xyz")
		(*hdr)(unsafe.Pointer(&s)).c = 2
		(*hdr)(unsafe.Pointer(&s)).n = 2
		return fmt.Sprint(string(s), cap(s))
	})
	try("inline: two variables interleaved", func() any {
		var s, t []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		(*hdr)(unsafe.Pointer(&t)).p = unsafe.Pointer(&data[2])
		(*hdr)(unsafe.Pointer(&s)).n = 2
		(*hdr)(unsafe.Pointer(&t)).n = 3
		(*hdr)(unsafe.Pointer(&t)).c = 3
		(*hdr)(unsafe.Pointer(&s)).c = 2
		return string(s) + "|" + string(t)
	})
	try("inline: twenty variables interleaved", func() any {
		var ss [20][]byte
		for i := range ss {
			(*hdr)(unsafe.Pointer(&ss[i])).p = unsafe.Pointer(&data[i%4])
		}
		for i := range ss {
			(*hdr)(unsafe.Pointer(&ss[i])).n = 2
		}
		for i := range ss {
			(*hdr)(unsafe.Pointer(&ss[i])).c = 2
		}
		good := 0
		for i := range ss {
			if len(ss[i]) == 2 && &ss[i][0] == &data[i%4] {
				good++
			}
		}
		return good
	})
	try("inline: twenty in turn", func() any {
		var ss [20][]byte
		good := 0
		for i := range ss {
			(*hdr)(unsafe.Pointer(&ss[i])).p = unsafe.Pointer(&data[i%4])
			(*hdr)(unsafe.Pointer(&ss[i])).n = 2
			(*hdr)(unsafe.Pointer(&ss[i])).c = 2
			if len(ss[i]) == 2 && &ss[i][0] == &data[i%4] {
				good++
			}
		}
		return good
	})
	try("inline: other goroutine finishes", func() any {
		var s []byte
		(*hdr)(unsafe.Pointer(&s)).p = unsafe.Pointer(&data[0])
		done := make(chan bool)
		go func() {
			(*hdr)(unsafe.Pointer(&s)).n = 2
			(*hdr)(unsafe.Pointer(&s)).c = 2
			done <- true
		}()
		<-done
		return string(s)
	})
	try("inline: named view then inline", func() any {
		var s []byte
		h := (*hdr)(unsafe.Pointer(&s))
		h.p = unsafe.Pointer(&data[0])
		(*hdr)(unsafe.Pointer(&s)).n = 2
		h.c = 3
		return fmt.Sprint(string(s), cap(s), h.n, h.c)
	})
	try("inline: string data then len", func() any {
		var s string
		(*stringHeader)(unsafe.Pointer(&s)).Data = unsafe.Pointer(&data[0])
		(*stringHeader)(unsafe.Pointer(&s)).Len = 3
		return s
	})
	try("inline: string assigned between", func() any {
		var s string
		(*stringHeader)(unsafe.Pointer(&s)).Data = unsafe.Pointer(&data[0])
		s = "xyz"
		(*stringHeader)(unsafe.Pointer(&s)).Len = 1
		return s
	})
	try("inline: number data, len, cap", func() any {
		var s []byte
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Data = uintptr(unsafe.Pointer(&data[1]))
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Len = 2
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Cap = 2
		return string(s)
	})
	try("inline: number from another header", func() any {
		var s []byte
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Len = (*reflect.SliceHeader)(unsafe.Pointer(&data)).Len
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Cap = (*reflect.SliceHeader)(unsafe.Pointer(&data)).Cap
		return fmt.Sprint(string(s), &s[0] == &data[0])
	})
	try("inline: bytes to string", func() any {
		var s string
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = (*reflect.SliceHeader)(unsafe.Pointer(&data)).Len
		return s
	})
}

func main() {
	data := []byte("hello, world")
	definedPointers(data)
	deeper(data)
	embedded(data)
	inlineViews(data)
}
