// The Data word of an interface's header read back after a store, and the same word stored twice.
package main

import (
	"fmt"
	"unsafe"
)

type eface struct {
	typ  unsafe.Pointer
	data unsafe.Pointer
}

type N float64

func hdr(v *any) *eface           { return (*eface)(unsafe.Pointer(v)) }
func typeOf(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).typ }
func d(v any) string              { return fmt.Sprintf("%T(%v) ", v, v) }

func line(n int, name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s: panic %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s: %s\n", n, name, f())
}

func main() {
	line(1, "the Data word read back is the pointer stored", func() string {
		page := []float64{1.5, 2.5}
		var v any = N(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&page[1])
		return fmt.Sprint(h.data == unsafe.Pointer(&page[1]), *(*float64)(h.data), (*float64)(h.data) == &page[1], h.typ == typeOf(N(0)))
	})
	line(2, "the same under the Type's own kind", func() string {
		page := []N{1.5, 2.5}
		var v any = N(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&page[1])
		*(*N)(h.data) = 7.5
		return fmt.Sprint(h.data == unsafe.Pointer(&page[1]), page[1], " ") + d(v)
	})
	line(3, "words copied from one header to another", func() string {
		page := []float64{1.5, 2.5}
		var v, w any = N(0), "w"
		h, g := hdr(&v), hdr(&w)
		h.data = unsafe.Pointer(&page[0])
		g.typ = h.typ
		g.data = h.data
		a := d(w)
		h.data = unsafe.Pointer(&page[1])
		g.data = h.data
		return a + d(w) + d(v)
	})
	line(4, "a scratch header over numbers of another size, twice", func() string {
		page := []float32{1.5, 2.5, 3.5, 4.5}
		var v any = N(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&page[0])
		a := d(v)
		h.data = unsafe.Pointer(&page[2])
		return a + d(v)
	})
	line(5, "Data, then Data again if a condition holds, then Type", func() string {
		f, s := 1.5, "s"
		var v any = 1
		h := hdr(&v)
		h.data = unsafe.Pointer(&s)
		if f > 1 {
			h.data = unsafe.Pointer(&f)
		}
		h.typ = typeOf(float64(0))
		return d(v)
	})
	line(6, "a Data store that changes nothing, then one that does", func() string {
		page := []float64{1.5, 2.5}
		var v any = N(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&page[0])
		h.data = unsafe.Pointer(&page[0])
		a := d(v)
		h.data = unsafe.Pointer(&page[1])
		return a + d(v)
	})
}
