// Review probe: a slice or string stored through a pointer converted from a header, where the store is not in sight of the conversion.
package main

import (
	"fmt"
	"reflect"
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

type keeper struct{ p *[]byte }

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
func setText(p *string, v string) { *p = v }

//go:noinline
func grow(p *[]byte) { *p = append(*p, '!') }

//go:noinline
func asSlice(h *sliceHeader) *[]byte { return (*[]byte)(unsafe.Pointer(h)) }

func main() {
	show("01 a callee stores, pointer-first header", func() any {
		var h sliceHeader
		set((*[]byte)(unsafe.Pointer(&h)), src[:5])
		return fmt.Sprint(h.len, " ", h.cap, " ", h.data == unsafe.Pointer(&src[0]))
	})
	show("02 a callee stores, reflect.SliceHeader", func() any {
		var h reflect.SliceHeader
		set((*[]byte)(unsafe.Pointer(&h)), src[:5])
		return fmt.Sprint(h.Len, " ", h.Cap, " ", h.Data == uintptr(unsafe.Pointer(&src[0])))
	})
	show("03 a callee stores a string", func() any {
		var h stringHeader
		setText((*string)(unsafe.Pointer(&h)), "stored text")
		return fmt.Sprint(h.len, " ", h.data != nil)
	})
	show("04 a callee appends", func() any {
		buf := make([]byte, 3, 8)
		copy(buf, "abc")
		h := sliceHeader{unsafe.Pointer(&buf[0]), 3, 8}
		grow((*[]byte)(unsafe.Pointer(&h)))
		return fmt.Sprint(h.len, " ", string(buf[:4]))
	})
	show("05 the pointer returned by a function, stored through", func() any {
		var h sliceHeader
		p := asSlice(&h)
		*p = src[:4]
		return fmt.Sprint(h.len, " ", h.cap)
	})
	show("06 the pointer kept in a struct, stored through", func() any {
		var h sliceHeader
		k := keeper{(*[]byte)(unsafe.Pointer(&h))}
		*k.p = src[:3]
		return fmt.Sprint(h.len, " ", h.cap)
	})
	show("07 a store, then the header changes, then a read", func() any {
		h := sliceHeader{unsafe.Pointer(&src[0]), 5, 11}
		p := (*[]byte)(unsafe.Pointer(&h))
		set(p, src[6:])
		first := string(*p)
		h.len = 2
		return first + " " + string(*p) + " " + fmt.Sprint(h.len)
	})
	show("08 a callee reads only", func() any {
		h := sliceHeader{unsafe.Pointer(&src[0]), 5, 11}
		return fmt.Sprint(len(*asSlice(&h)), " ", string(*asSlice(&h)))
	})
}
