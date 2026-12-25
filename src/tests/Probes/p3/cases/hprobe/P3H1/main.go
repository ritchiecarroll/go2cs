package main

// A pointer PARAMETER or RECEIVER a header is stored through, which the function also passes on, returns, compares,
// saves, captures, reassigns or converts. And the same functions over a header that views nothing.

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

type holder struct{ h *sliceHeader }

type outer struct {
	n  int
	in sliceHeader
}

type trimmer interface{ trim(int) }

var saved *sliceHeader
var plain sliceHeader

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func header(b *[]byte) *sliceHeader { return (*sliceHeader)(unsafe.Pointer(b)) }

func setLen(h *sliceHeader, n int) { h.Len = n }

func storeThenPass(h *sliceHeader, n int) { h.Len = n + 1; setLen(h, n) }

func passThenStore(h *sliceHeader, n int) { setLen(h, n+1); h.Len = n }

func storeAndReturn(h *sliceHeader, n int) *sliceHeader { h.Len = n; return h }

func storeIfNotNil(h *sliceHeader, n int) bool {
	if h == nil {
		return false
	}
	h.Len = n
	return h != nil
}

func storeIfSame(h, g *sliceHeader, n int) bool {
	if h == g {
		h.Len = n
		return true
	}
	g.Len = n
	return false
}

func storeAndSave(h *sliceHeader, n int) { h.Len = n; saved = h }

func storeAndHold(h *sliceHeader, n int) holder { h.Len = n; return holder{h} }

func storeAndCapture(h *sliceHeader, n int) int {
	h.Len = n
	f := func() int { return h.Len }
	return f()
}

func storeInGoroutine(h *sliceHeader, n int) {
	done := make(chan bool)
	go func() { h.Len = n; done <- true }()
	<-done
}

func captureThenStore(h *sliceHeader, n int) func() int {
	f := func() int { return h.Len }
	h.Len = n
	return f
}

func reassign(h, g *sliceHeader, n int) {
	h.Len = n
	h = g
	h.Len = n - 1
}

func storeAndConvert(h *sliceHeader, n int) int {
	h.Len = n
	return (*sliceHeader)(unsafe.Pointer(h)).Len
}

func storeAndAddress(h, g *sliceHeader, n int) {
	h.Len = n
	p := &h
	*p = g
	h.Len = n - 1
}

func shadowOnly(h *sliceHeader, n int) int {
	{
		h := new(sliceHeader)
		h.Len = n
		_ = h
	}
	return h.Len
}

func bump(h *sliceHeader) { h.Len -= 1; h.Len++; h.Len-- }

func setG[T any](h *sliceHeader, v T, n int) T { h.Len = n; return v }

func setAll(n int, hs ...*sliceHeader) {
	for _, h := range hs {
		h.Len = n
	}
}

func copyLen(dst, src *sliceHeader) { dst.Len = src.Len }

func copyWhole(dst, src *sliceHeader) { *dst = *src }

func copyNum(dst, src *reflect.SliceHeader) { *dst = *src }

func copyBack(dst, src *sliceHeader) {
	*dst = *src
	src.Len = 1
}

func deferred(h *sliceHeader, n int) {
	defer setLen(h, n)
	h.Len = n + 1
}

func loop(h *sliceHeader, n int) {
	for i := 0; i < n; i++ {
		h.Len = i + 1
	}
}

func printed(h *sliceHeader, n int) string {
	h.Len = n
	return fmt.Sprint(h.Len, h.Cap, *h == *h, h == h)
}

func (h *sliceHeader) trim(n int) { h.Len = n }

func (h *sliceHeader) trimSelf(n int) *sliceHeader { h.Len = n; return h }

func (h *sliceHeader) trimNil(n int) bool {
	if h == nil {
		return false
	}
	h.Len = n
	return true
}

func (h *sliceHeader) trimVia(n int) { h.trim(n + 1); h.Len = n }

func (h *sliceHeader) trimIn(n int) { func() { h.Len = n }() }

func (h *sliceHeader) lenNow() int { return h.Len }

func views(data []byte) {
	try("pass after", func() any { b := []byte("abcd"); storeThenPass(header(&b), 2); return string(b) })
	try("pass before", func() any { b := []byte("abcd"); passThenStore(header(&b), 2); return string(b) })
	try("return", func() any {
		b := []byte("abcd")
		h := header(&b)
		g := storeAndReturn(h, 2)
		g.Len = 1
		return fmt.Sprint(string(b), g == h)
	})
	try("nil check", func() any {
		b := []byte("abcd")
		return fmt.Sprint(storeIfNotNil(header(&b), 2), string(b), storeIfNotNil(nil, 2))
	})
	try("same", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		h, g := header(&b), header(&c)
		return fmt.Sprint(storeIfSame(h, h, 3), storeIfSame(h, g, 2), string(b), string(c))
	})
	try("save", func() any {
		b := []byte("abcd")
		storeAndSave(header(&b), 3)
		saved.Len = 2
		return string(b)
	})
	try("hold", func() any {
		b := []byte("abcd")
		v := storeAndHold(header(&b), 3)
		v.h.Len--
		return string(b)
	})
	try("capture", func() any { b := []byte("abcd"); return fmt.Sprint(storeAndCapture(header(&b), 2), string(b)) })
	try("goroutine", func() any { b := []byte("abcd"); storeInGoroutine(header(&b), 2); return string(b) })
	try("capture first", func() any {
		b := []byte("abcd")
		f := captureThenStore(header(&b), 2)
		return fmt.Sprint(f(), string(b))
	})
	try("reassign", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		reassign(header(&b), header(&c), 3)
		return string(b) + string(c)
	})
	try("convert", func() any { b := []byte("abcd"); return fmt.Sprint(storeAndConvert(header(&b), 2), string(b)) })
	try("address", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		storeAndAddress(header(&b), header(&c), 3)
		return string(b) + string(c)
	})
	try("shadow", func() any { b := []byte("abcd"); return fmt.Sprint(shadowOnly(header(&b), 2), string(b)) })
	try("bump", func() any { b := []byte("abcd"); bump(header(&b)); return string(b) })
	try("generic", func() any { b := []byte("abcd"); return fmt.Sprint(setG(header(&b), "g", 2), string(b)) })
	try("variadic", func() any {
		b, c := []byte("abcd"), []byte("wxyz")
		setAll(2, header(&b), header(&c))
		return string(b) + string(c)
	})
	try("copy len", func() any {
		b, c := []byte("abcd"), []byte("wx")
		copyLen(header(&b), header(&c))
		return string(b)
	})
	try("copy whole", func() any {
		var b []byte
		copyWhole(header(&b), header(&data))
		return string(b)
	})
	try("copy number", func() any {
		var b []byte
		copyNum((*reflect.SliceHeader)(unsafe.Pointer(&b)), (*reflect.SliceHeader)(unsafe.Pointer(&data)))
		runtime.GC()
		return string(b)
	})
	try("copy back", func() any {
		var b []byte
		c := []byte("wxyz")
		copyBack(header(&b), header(&c))
		return string(b) + string(c)
	})
	try("deferred", func() any { b := []byte("abcd"); deferred(header(&b), 2); return string(b) })
	try("loop", func() any { b := []byte("abcd"); h := header(&b); h.Len = 0; loop(h, 3); return string(b) })
	try("printed", func() any { b := []byte("abcd"); return printed(header(&b), 2) + string(b) })
	try("receiver self", func() any {
		b := []byte("abcd")
		h := header(&b)
		same := h.trimSelf(2) == h
		first := string(b)
		n := h.trimSelf(3).lenNow()
		return fmt.Sprint(same, first, n, string(b))
	})
	try("receiver nil", func() any {
		b := []byte("abcd")
		var none *sliceHeader
		return fmt.Sprint(header(&b).trimNil(2), string(b), none.trimNil(1))
	})
	try("receiver via", func() any { b := []byte("abcd"); header(&b).trimVia(2); return string(b) })
	try("receiver literal", func() any { b := []byte("abcd"); header(&b).trimIn(2); return string(b) })
	try("interface", func() any {
		b := []byte("abcd")
		var t trimmer = header(&b)
		t.trim(2)
		return string(b)
	})
	try("method value", func() any {
		b := []byte("abcd")
		f := header(&b).trim
		f(2)
		return string(b)
	})
	try("method expression", func() any {
		b := []byte("abcd")
		(*sliceHeader).trim(header(&b), 2)
		return string(b)
	})
	try("deferred method", func() any {
		b := []byte("abcd")
		func() { defer header(&b).trim(2) }()
		return string(b)
	})
}

// The same functions and methods over headers that view nothing: each store must reach the struct it names.
func controls() {
	try("plain local", func() any {
		var hv sliceHeader
		hv.Cap = 9
		setLen(&hv, 2)
		storeThenPass(&hv, 3)
		return hv.Len
	})
	try("plain receiver", func() any {
		var hv sliceHeader
		hv.trim(4)
		n := hv.Len
		hv.trimVia(5)
		return fmt.Sprint(n, hv.Len, hv.lenNow())
	})
	try("plain package", func() any {
		plain.trim(6)
		n := plain.Len
		setLen(&plain, 7)
		return fmt.Sprint(n, plain.Len)
	})
	try("plain slice element", func() any {
		hs := make([]sliceHeader, 2)
		hs[1].trim(8)
		setLen(&hs[0], 9)
		return fmt.Sprint(hs[0].Len, hs[1].Len)
	})
	try("plain array element", func() any {
		var arr [2]sliceHeader
		arr[1].trim(10)
		setLen(&arr[0], 11)
		return fmt.Sprint(arr[0].Len, arr[1].Len)
	})
	try("plain field", func() any {
		var o outer
		o.in.trim(12)
		n := o.in.Len
		setLen(&o.in, 13)
		return fmt.Sprint(n, o.in.Len)
	})
	try("plain field of pointer", func() any {
		po := &outer{}
		po.in.trim(14)
		n := po.in.Len
		setLen(&po.in, 15)
		return fmt.Sprint(n, po.in.Len)
	})
	try("plain new", func() any {
		h := new(sliceHeader)
		h.trim(16)
		n := h.Len
		setLen(h, 17)
		h.Len++
		m := h.Len
		same := h.trimSelf(19) == h
		return fmt.Sprint(n, m, same, h.Len)
	})
	try("plain interface", func() any {
		var hv sliceHeader
		var t trimmer = &hv
		t.trim(20)
		return hv.Len
	})
	try("plain map", func() any {
		m := map[string]*sliceHeader{"a": {}}
		m["a"].trim(21)
		n := m["a"].Len
		m["a"].Len = 22
		return fmt.Sprint(n, m["a"].Len)
	})
	try("plain whole", func() any {
		var hv, hw sliceHeader
		hw.Len = 23
		copyWhole(&hv, &hw)
		hs := []sliceHeader{{}, {}}
		copyWhole(&hs[1], &hv)
		return fmt.Sprint(hv.Len, hs[1].Len)
	})
}

func main() {
	views([]byte("hi there"))
	controls()
}
