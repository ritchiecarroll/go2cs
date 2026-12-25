// One word of an interface's header stored at a time: a Data word under a Type that is not its own, the same word
// stored again, the Type word stored second, and what the interface shows when the memory at the word changes.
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
type I64 int64
type U32 uint32
type Str string
type S struct {
	A int
	B string
}
type S2 S
type W struct {
	A I64
	B Str
}
type W2 W
type T1 struct{ A int }
type P *S
type Fs []float64
type LValue interface{ String() string }

func (n N) String() string { return fmt.Sprint("N:", float64(n)) }

func hdr(v *any) *eface           { return (*eface)(unsafe.Pointer(v)) }
func typeOf(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).typ }
func d(v any) string              { return fmt.Sprintf("%T(%v) ", v, v) }

func line(n int, name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s: panic\n", n, name)
		}
	}()
	fmt.Printf("%02d %s: %s\n", n, name, f())
}

func main() {
	line(1, "scratch header, one Data store a value", func() string {
		page := []float64{1.5, 2.5, 144, 2584}
		var v any = N(0)
		h := hdr(&v)
		var out []any
		for i := range page {
			h.data = unsafe.Pointer(&page[i])
			out = append(out, v)
		}
		return d(out[0]) + d(out[1]) + d(out[2]) + d(out[3]) + d(v)
	})
	line(2, "scratch through an interface with methods", func() string {
		page := []float64{1.5, 2.5, 144}
		var lv LValue = N(0)
		h := (*eface)(unsafe.Pointer(&lv))
		var out []LValue
		for i := range page {
			h.data = unsafe.Pointer(&page[i])
			out = append(out, lv)
		}
		n, ok := out[2].(N)
		return out[0].String() + " " + out[1].String() + " " + lv.String() + " " + fmt.Sprint(n, ok, out[0] == LValue(N(1.5)))
	})
	line(3, "a fresh view for each store", func() string {
		page := []float64{1.5, 2.5}
		var v any = N(0)
		hdr(&v).data = unsafe.Pointer(&page[0])
		a := v
		hdr(&v).data = unsafe.Pointer(&page[1])
		return d(a) + d(v)
	})
	line(4, "the page changes after the store", func() string {
		page := []float64{1.5, 2.5}
		var v any = N(0)
		hdr(&v).data = unsafe.Pointer(&page[0])
		a := v
		page[0] = 9.5
		return d(a) + d(v)
	})
	line(5, "a write through the Data word", func() string {
		page := []float64{1.5, 2.5}
		var v any = N(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&page[1])
		*(*float64)(h.data) = 7.5
		return fmt.Sprint(page[1], " ") + d(v)
	})
	line(6, "a Data word of the Type itself", func() string {
		x := N(3)
		var v any = N(0)
		hdr(&v).data = unsafe.Pointer(&x)
		a := d(v)
		x = 4
		return a + d(v)
	})
	line(7, "int64 bits under float64", func() string {
		bits := []int64{0x3FF8000000000000, 0x4004000000000000}
		var v any = float64(0)
		h := hdr(&v)
		h.data = unsafe.Pointer(&bits[0])
		a := d(v)
		h.data = unsafe.Pointer(&bits[1])
		return a + d(v)
	})
	line(8, "int64 bits under a defined float64", func() string {
		bits := []int64{0x3FF8000000000000}
		var v any = N(0)
		hdr(&v).data = unsafe.Pointer(&bits[0])
		return d(v)
	})
	line(9, "uint64 under a defined int64, float32 under a defined uint32, float64 under int64", func() string {
		u, f, g := []uint64{1<<63 + 5}, []float32{1.5}, []float64{1.5}
		var a, b, c any = I64(0), U32(0), int64(0)
		hdr(&a).data = unsafe.Pointer(&u[0])
		hdr(&b).data = unsafe.Pointer(&f[0])
		hdr(&c).data = unsafe.Pointer(&g[0])
		return d(a) + d(b) + d(c)
	})
	line(10, "two int32 under float64", func() string {
		p := [2]int32{0, 0x3FF80000}
		var v any = float64(0)
		hdr(&v).data = unsafe.Pointer(&p[0])
		return d(v)
	})
	line(11, "a uint8 under bool", func() string {
		b := []uint8{1}
		var v any = false
		hdr(&v).data = unsafe.Pointer(&b[0])
		return d(v)
	})
	line(12, "string under a defined string", func() string {
		s := []string{"hi", "there"}
		var v any = Str("")
		h := hdr(&v)
		h.data = unsafe.Pointer(&s[0])
		a := d(v)
		h.data = unsafe.Pointer(&s[1])
		return a + d(v)
	})
	line(13, "struct under a defined struct", func() string {
		s, w := S{1, "a"}, W{7, "w"}
		var a, b any = S2{}, W2{}
		hdr(&a).data = unsafe.Pointer(&s)
		hdr(&b).data = unsafe.Pointer(&w)
		return d(a) + d(b)
	})
	line(14, "struct under the struct of its first field", func() string {
		s := S{5, "x"}
		var v any = T1{}
		hdr(&v).data = unsafe.Pointer(&s)
		return d(v)
	})
	line(15, "slice under a defined slice", func() string {
		fs := []float64{1, 2}
		var v any = Fs(nil)
		hdr(&v).data = unsafe.Pointer(&fs)
		return d(v)
	})
	line(16, "pointer under its own and a defined pointer type", func() string {
		ps := &S{2, "p"}
		var a, b any = (*S)(nil), P(nil)
		hdr(&a).data = unsafe.Pointer(ps)
		hdr(&b).data = unsafe.Pointer(ps)
		return fmt.Sprint(a.(*S).B, (*S)(b.(P)).A, a.(*S) == ps)
	})
	line(17, "Type word second, over a held value of its kind", func() string {
		fl := 4.5
		var v any = N(1)
		h := hdr(&v)
		h.data = unsafe.Pointer(&fl)
		a := d(v)
		h.typ = typeOf(float64(0))
		return a + d(v)
	})
	line(18, "Type word first", func() string {
		fl := 4.5
		var v any = N(1)
		h := hdr(&v)
		h.typ = typeOf(float64(0))
		a := d(v)
		h.data = unsafe.Pointer(&fl)
		return a + d(v)
	})
	line(19, "Data then Type over another kind", func() string {
		fl := 4.5
		var v any = "str"
		h := hdr(&v)
		h.data = unsafe.Pointer(&fl)
		h.typ = typeOf(float64(0))
		return d(v)
	})
	line(20, "Data twice, then Type", func() string {
		f1, f2 := 1.5, 2.5
		var v any = "str"
		h := hdr(&v)
		h.data = unsafe.Pointer(&f1)
		h.data = unsafe.Pointer(&f2)
		h.typ = typeOf(float64(0))
		return d(v)
	})
	line(21, "Type twice, then Data", func() string {
		fl := 4.5
		var v any = "str"
		h := hdr(&v)
		h.typ = typeOf(N(0))
		h.typ = typeOf(float64(0))
		h.data = unsafe.Pointer(&fl)
		return d(v)
	})
	line(22, "Data twice through two views, then Type", func() string {
		f1, f2 := 1.5, 2.5
		var v any = "str"
		hdr(&v).data = unsafe.Pointer(&f1)
		hdr(&v).data = unsafe.Pointer(&f2)
		hdr(&v).typ = typeOf(float64(0))
		return d(v)
	})
	line(23, "two interfaces over one element, as keys", func() string {
		page := []float64{1.5, 1.5, 2.5}
		var a, b any = N(0), N(0)
		hdr(&a).data = unsafe.Pointer(&page[0])
		hdr(&b).data = unsafe.Pointer(&page[0])
		m := map[any]int{}
		var v any = N(0)
		h := hdr(&v)
		for i := range page {
			h.data = unsafe.Pointer(&page[i])
			m[v]++
		}
		n, ok := v.(N)
		_, isF := v.(float64)
		return fmt.Sprint(a == b, len(m), m[N(1.5)], m[N(2.5)], n, ok, isF)
	})
	line(24, "pair stores for each value, both orders", func() string {
		f, s := []float64{1.5, 2.5}, []string{"a", "b"}
		var v any
		h := hdr(&v)
		out := ""
		for i := range f {
			h.typ = typeOf(float64(0))
			h.data = unsafe.Pointer(&f[i])
			out += d(v)
			h.data = unsafe.Pointer(&s[i])
			h.typ = typeOf("")
			out += d(v)
		}
		return out
	})
}
