// Review probe: more forms for the lost header store warning (GO2CS2029). W = should warn, N = should not, K = Known issues says no warning.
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

type stringHeader struct {
	data unsafe.Pointer
	len  int
}

func (h *sliceHeader) set(v []byte)   { *(*[]byte)(unsafe.Pointer(h)) = v }
func (h *sliceHeader) length() int    { return len(*(*[]byte)(unsafe.Pointer(h))) }
func (h *sliceHeader) again(v []byte) { h.set(v) }

func viaHeader(h *sliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }
func harmless(h *sliceHeader, v []byte)  { _ = len(*(*[]byte)(unsafe.Pointer(h))) + len(v) }
func setG[T any](h *sliceHeader, v []T)  { *(*[]T)(unsafe.Pointer(h)) = v }
func store(p *[]byte, b []byte)          { *p = b }
func apply(f func(*sliceHeader, []byte), h *sliceHeader, v []byte) { f(h, v) }
func variadic(v []byte, hs ...*sliceHeader) {
	for _, h := range hs {
		*(*[]byte)(unsafe.Pointer(h)) = v
	}
}
func mk() func(*sliceHeader, []byte) { return viaHeader }

type holder struct{ f func(*sliceHeader, []byte) }

type setterOf interface{ set(v []byte) }

type embeds struct{ *sliceHeader }

type fnType func(*sliceHeader, []byte)

var src = []byte("hello world")

func rep(h *sliceHeader) string { return fmt.Sprint(h.len, " ", h.cap) }

func main() {
	up := len(src) > 3
	{ // W01: another address first, the header's under an if
		var h sliceHeader
		var other []byte
		p := &other
		if up {
			p = (*[]byte)(unsafe.Pointer(&h))
		}
		*p = src[:1]
		fmt.Println("W01", rep(&h))
	}
	{ // W02: the same pointer passed on
		var h sliceHeader
		var other []byte
		p := &other
		if up {
			p = (*[]byte)(unsafe.Pointer(&h))
		}
		store(p, src[:2])
		fmt.Println("W02", rep(&h))
	}
	{ // W03: a method expression
		var h sliceHeader
		(*sliceHeader).set(&h, src[:3])
		fmt.Println("W03", rep(&h))
	}
	{ // W04: a method expression kept in a variable
		var h sliceHeader
		f := (*sliceHeader).set
		f(&h, src[:4])
		fmt.Println("W04", rep(&h))
	}
	{ // W05: a variable given two functions
		var h sliceHeader
		f := harmless
		if up {
			f = viaHeader
		}
		f(&h, src[:5])
		fmt.Println("W05", rep(&h))
	}
	{ // W06: a generic function, called and kept
		var h, h2 sliceHeader
		setG[byte](&h, src[:6])
		g := setG[byte]
		g(&h2, src[:6])
		fmt.Println("W06", rep(&h), rep(&h2))
	}
	{ // W07: a literal that calls itself through its variable
		var h sliceHeader
		var rec func(hp *sliceHeader, n int)
		rec = func(hp *sliceHeader, n int) {
			if n > 0 {
				rec(hp, n-1)
				return
			}
			*(*[]byte)(unsafe.Pointer(hp)) = src[:7]
		}
		rec(&h, 2)
		fmt.Println("W07", rep(&h))
	}
	{ // W08: a literal inside a literal, and a deferred literal
		var h, h2 sliceHeader
		func() {
			func(hp *sliceHeader) { *(*[]byte)(unsafe.Pointer(hp)) = src[:8] }(&h)
		}()
		func() {
			defer func(hp *sliceHeader) { *(*[]byte)(unsafe.Pointer(hp)) = src[:8] }(&h2)
		}()
		fmt.Println("W08", rep(&h), rep(&h2))
	}
	{ // W09: a method that calls the storing method, as a value, and through a pointer variable
		var h, h2 sliceHeader
		f := h.again
		f(src[:9])
		hp := &h2
		g := hp.set
		g(src[:9])
		fmt.Println("W09", rep(&h), rep(&h2))
	}
	{ // W10: a string header and a literal
		var sh stringHeader
		func(hp *stringHeader) { *(*string)(unsafe.Pointer(hp)) = "ten" }(&sh)
		fmt.Println("W10", sh.len)
	}
	{ // W11: parenthesized, variadic, self-assigned variable, promoted method value
		var h, h2, h3, h4 sliceHeader
		(viaHeader)(&h, src[:1])
		variadic(src[:2], &h2)
		f := viaHeader
		f = f
		f(&h3, src[:3])
		e := embeds{&h4}
		g := e.set
		g(src[:4])
		fmt.Println("W11", rep(&h), rep(&h2), rep(&h3), rep(&h4))
	}
	{ // N01: read only, through a literal, a method value and a variable
		var h sliceHeader
		n := func(hp *sliceHeader) int { return len(*(*[]byte)(unsafe.Pointer(hp))) }(&h)
		f := h.length
		g := harmless
		g(&h, src)
		fmt.Println("N01", n, f(), rep(&h))
	}
	{ // N02: a literal that takes the header and stores somewhere else
		var h sliceHeader
		var other []byte
		func(hp *sliceHeader, p *[]byte) { *p = src[:2]; _ = hp.len }(&h, &other)
		fmt.Println("N02", rep(&h), len(other))
	}
	{ // N03: no header at all
		var other []byte
		p := &other
		q := p
		*q = src[:3]
		f := store
		f(p, src[:4])
		fmt.Println("N03", len(other))
	}
	{ // N04: given the header's address, then another, and only then stored (Go keeps h; a warning here is a caution only)
		var h sliceHeader
		var other []byte
		p := (*[]byte)(unsafe.Pointer(&h))
		n := len(*p)
		p = &other
		*p = src[:4]
		fmt.Println("N04", n, rep(&h), len(other))
	}
	{ // K01: through a parameter, a field, an interface's method, a call's result, a conversion
		var h, h2, h3, h4, h5 sliceHeader
		apply(viaHeader, &h, src[:1])
		s := holder{viaHeader}
		s.f(&h2, src[:2])
		var i setterOf = &h3
		i.set(src[:3])
		mk()(&h4, src[:4])
		fnType(viaHeader)(&h5, src[:5])
		fmt.Println("K01", rep(&h), rep(&h2), rep(&h3), rep(&h4), rep(&h5))
	}
}
