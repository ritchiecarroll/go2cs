// Review probe: more ways a pointer converted from a header leaves the sight of its conversion.
package main

import (
	"fmt"
	"unsafe"
)

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

type wrap struct {
	id  int
	hdr sliceHeader
}

type setter interface{ put(p *[]byte, v []byte) }
type plain struct{}

func (plain) put(p *[]byte, v []byte) { *p = v }

var src = []byte("hello world")

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

//go:noinline
func set(p *[]byte, v []byte) { *p = v }

//go:noinline
func setAll(v []byte, ps ...*[]byte) {
	for _, p := range ps {
		*p = v
	}
}

//go:noinline
func store[T any](p *T, v T) { *p = v }

//go:noinline
func viaHeader(h *sliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }

//go:noinline
func viaRaw(u unsafe.Pointer, v []byte) { *(*[]byte)(u) = v }

func rep(h *sliceHeader) string { return fmt.Sprint(h.len, " ", h.cap) }

func main() {
	show("01 deferred call", func() any {
		var h sliceHeader
		func() { defer set((*[]byte)(unsafe.Pointer(&h)), src[:5]) }()
		return rep(&h)
	})
	show("02 goroutine", func() any {
		var h sliceHeader
		done := make(chan bool)
		go func(p *[]byte) { *p = src[:4]; done <- true }((*[]byte)(unsafe.Pointer(&h)))
		<-done
		return rep(&h)
	})
	show("03 variadic", func() any {
		var h, g sliceHeader
		setAll(src[:3], (*[]byte)(unsafe.Pointer(&h)), (*[]byte)(unsafe.Pointer(&g)))
		return rep(&h) + " " + rep(&g)
	})
	show("04 generic callee", func() any {
		var h sliceHeader
		store((*[]byte)(unsafe.Pointer(&h)), src[:6])
		return rep(&h)
	})
	show("05 func value", func() any {
		var h sliceHeader
		f := set
		f((*[]byte)(unsafe.Pointer(&h)), src[:7])
		return rep(&h)
	})
	show("06 interface method", func() any {
		var h sliceHeader
		var s setter = plain{}
		s.put((*[]byte)(unsafe.Pointer(&h)), src[:8])
		return rep(&h)
	})
	show("07 closure captures the local", func() any {
		var h sliceHeader
		p := (*[]byte)(unsafe.Pointer(&h))
		f := func() { *p = src[:2] }
		f()
		return rep(&h)
	})
	show("08 two steps through unsafe.Pointer", func() any {
		var h sliceHeader
		u := unsafe.Pointer(&h)
		p := (*[]byte)(u)
		set(p, src[:9])
		return rep(&h)
	})
	show("09 the header passed on as a pointer", func() any {
		var h sliceHeader
		viaHeader(&h, src[:5])
		return rep(&h)
	})
	show("10 the header passed on as unsafe.Pointer", func() any {
		var h sliceHeader
		viaRaw(unsafe.Pointer(&h), src[:6])
		return rep(&h)
	})
	show("11 a header that is a field", func() any {
		w := wrap{id: 1}
		set((*[]byte)(unsafe.Pointer(&w.hdr)), src[:7])
		return rep(&w.hdr)
	})
	show("12 a header that is an element", func() any {
		hs := make([]sliceHeader, 2)
		set((*[]byte)(unsafe.Pointer(&hs[1])), src[:8])
		return rep(&hs[1])
	})
	show("13 chosen by a condition", func() any {
		var h sliceHeader
		var other []byte
		p := &other
		if len(src) > 3 {
			p = (*[]byte)(unsafe.Pointer(&h))
		}
		*p = src[:4]
		return rep(&h)
	})
	show("14 in a map and a slice", func() any {
		var h, g sliceHeader
		m := map[string]*[]byte{"h": (*[]byte)(unsafe.Pointer(&h))}
		l := []*[]byte{(*[]byte)(unsafe.Pointer(&g))}
		*m["h"] = src[:5]
		*l[0] = src[:6]
		return rep(&h) + " " + rep(&g)
	})
	show("15 a func literal kept in a variable, called with the header", func() any {
		var h sliceHeader
		f := func(hp *sliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(hp)) = v }
		f(&h, src[:3])
		return rep(&h)
	})
	show("16 read only: no warning owed", func() any {
		h := sliceHeader{unsafe.Pointer(&src[0]), 5, 11}
		return fmt.Sprint(len(*(*[]byte)(unsafe.Pointer(&h))), " ", string(*(*[]byte)(unsafe.Pointer(&h))))
	})
}
