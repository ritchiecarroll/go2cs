package main

// Stores to a slice or string header that are not a plain `h.F = v` or `*h = v` in the function that made the view.
// In Go every line shows the store in the variable.

import (
	"fmt"
	"reflect"
	"unsafe"
)

type hdr struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

func (h *hdr) setLen(n int) { h.Len = n }
func (h *hdr) setAll(o hdr) { *h = o }
func (h *hdr) grow()        { h.Len++ }

type shdr struct {
	Data unsafe.Pointer
	Len  int
}

func (h *shdr) setLen(n int) { h.Len = n }

type lenSetter interface{ setLen(int) }

type outer struct {
	s []byte
	x int
}

type outerH struct {
	h hdr
	x int
}

func derefSet[P ~*hdr](p P, n int) { (*p).Len = n }
func derefAll[P ~*hdr](p P, o hdr) { *p = o }
func derefCopy[P ~*hdr](p, q P)    { *p = *q }
func anySet[T any](p *T, v T)      { *p = v }
func swap[T any](p, q *T)          { *p, *q = *q, *p }

func view(b *[]byte) *hdr { return (*hdr)(unsafe.Pointer(b)) }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("a1 method", func() string {
		b := []byte("abcdef")
		h := view(&b)
		h.setLen(2)
		return string(b)
	})
	try("a2 method on an inline view", func() string {
		b := []byte("abcdef")
		(*hdr)(unsafe.Pointer(&b)).setLen(2)
		return string(b)
	})
	try("a3 method whole", func() string {
		b := []byte("abcdef")
		h := view(&b)
		h.setAll(hdr{h.Data, 3, 3})
		return fmt.Sprint(string(b), cap(b))
	})
	try("a4 method ++", func() string {
		b := []byte("abcdef")[:2]
		view(&b).grow()
		return string(b)
	})
	try("a5 method value", func() string {
		b := []byte("abcdef")
		f := view(&b).setLen
		f(2)
		return string(b)
	})
	try("a6 method expression", func() string {
		b := []byte("abcdef")
		(*hdr).setLen(view(&b), 2)
		return string(b)
	})
	try("a7 interface method", func() string {
		b := []byte("abcdef")
		var i lenSetter = view(&b)
		i.setLen(2)
		return string(b)
	})
	try("a8 string header method", func() string {
		s := "abcdef"
		(*shdr)(unsafe.Pointer(&s)).setLen(2)
		return s
	})
	try("b1 closure", func() string {
		b := []byte("abcdef")
		h := view(&b)
		f := func() { h.Len = 2 }
		f()
		return string(b)
	})
	try("b2 defer", func() string {
		b := []byte("abcdef")
		func() {
			h := view(&b)
			defer func() { h.Len = 2 }()
		}()
		return string(b)
	})
	try("b3 go", func() string {
		b := []byte("abcdef")
		h := view(&b)
		done := make(chan bool)
		go func() {
			h.Len = 2
			done <- true
		}()
		<-done
		return string(b)
	})
	try("b4 two fields", func() string {
		b := []byte("abcdef")
		h := view(&b)
		h.Len, h.Cap = 2, 4
		return fmt.Sprint(string(b), cap(b))
	})
	try("c1 deref of a type parameter", func() string {
		b := []byte("abcdef")
		derefSet(view(&b), 2)
		return string(b)
	})
	try("c2 whole through a type parameter", func() string {
		b := []byte("abcdef")
		h := view(&b)
		derefAll(h, hdr{h.Data, 3, 3})
		return fmt.Sprint(string(b), cap(b))
	})
	try("c3 copy through a type parameter", func() string {
		b := []byte("abcdef")
		o := []byte("xyz")
		derefCopy(view(&b), view(&o))
		return string(b)
	})
	try("c4 generic store", func() string {
		b := []byte("abcdef")
		h := view(&b)
		anySet(h, hdr{h.Data, 3, 3})
		return fmt.Sprint(string(b), cap(b))
	})
	try("c5 generic store, view read again", func() string {
		b := []byte("abcdef")
		h := view(&b)
		anySet(h, hdr{h.Data, 3, 3})
		return fmt.Sprint(string(b), cap(b), h.Len)
	})
	try("c6 generic swap", func() string {
		a := []byte("abc")
		c := []byte("xyz12")
		swap(view(&a), view(&c))
		return string(a) + " " + string(c)
	})
	try("d1 reflect field", func() string {
		b := []byte("abcdef")
		reflect.ValueOf(view(&b)).Elem().Field(1).SetInt(2)
		return string(b)
	})
	try("d2 reflect whole", func() string {
		b := []byte("abcdef")
		h := view(&b)
		reflect.ValueOf(h).Elem().Set(reflect.ValueOf(hdr{h.Data, 3, 3}))
		return fmt.Sprint(string(b), cap(b))
	})
	try("e1 array view", func() string {
		b := []byte("abcdef")
		(*[3]uintptr)(unsafe.Pointer(&b))[1] = 2
		return string(b)
	})
	try("e2 offset", func() string {
		b := []byte("abcdef")
		h := view(&b)
		*(*int)(unsafe.Add(unsafe.Pointer(h), unsafe.Offsetof(h.Len))) = 2
		return string(b)
	})
	try("e3 unsafe.Slice", func() string {
		b := []byte("abcdef")
		unsafe.Slice(view(&b), 1)[0].Len = 2
		return string(b)
	})
	try("e4 header inside a viewed struct", func() string {
		o := outer{s: []byte("abcdef"), x: 7}
		(*outerH)(unsafe.Pointer(&o)).h.Len = 2
		return fmt.Sprint(string(o.s), o.x)
	})
	try("e5 whole header inside a viewed struct", func() string {
		o := outer{s: []byte("abcdef"), x: 7}
		oh := (*outerH)(unsafe.Pointer(&o))
		oh.h = hdr{oh.h.Data, 3, 3}
		return fmt.Sprint(string(o.s), cap(o.s), o.x)
	})
	try("e6 slice of headers", func() string {
		ss := [][]byte{[]byte("abcdef")}
		hs := *(*[]hdr)(unsafe.Pointer(&ss))
		hs[0].Len = 2
		return string(ss[0])
	})
	try("e7 pointer to the header inside a viewed struct", func() string {
		o := outer{s: []byte("abcdef"), x: 7}
		ph := &(*outerH)(unsafe.Pointer(&o)).h
		ph.Len = 2
		return fmt.Sprint(string(o.s), o.x)
	})
}
