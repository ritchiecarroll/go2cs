// The first word of an interface, in a field, a nested field, an array, a slice element and a local, for every kind of
// value an interface can hold; the word after the interface changes; the second word.
package main

import (
	"errors"
	"fmt"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) IsNil() bool             { return p.p == nil }
func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }

type part interface{ mark() }
type A struct{ n int }
type B struct{ s string }
type C int
type D [2]int
type E func()
type F map[string]int

func (*A) mark() {}
func (B) mark()  {}
func (C) mark()  {}
func (D) mark()  {}
func (E) mark()  {}
func (F) mark()  {}

type myErr struct{}

func (*myErr) Error() string { return "my" }

type inner struct {
	pad int8
	i   part
}

type holder struct {
	pre  string
	i    part
	e    any
	err  error
	in   inner
	arr  [3]part
	sl   []any
	tail int64
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	h := &holder{}
	p := pointer{unsafe.Pointer(h)}
	wi := func() pointer { return p.Apply(unsafe.Offsetof(h.i)).Elem() }
	we := func() pointer { return p.Apply(unsafe.Offsetof(h.e)).Elem() }
	try("01 every kind in a named interface", func() {
		vals := []part{nil, &A{1}, (*A)(nil), B{"b"}, C(0), C(5), D{1, 2}, E(nil), E(func() {}), F(nil), F{"k": 1}}
		var seen []pointer
		for _, v := range vals {
			h.i = v
			seen = append(seen, wi())
		}
		out := ""
		for _, s := range seen {
			out += fmt.Sprint(s.IsNil(), " ")
		}
		fmt.Println("01", out)
		fmt.Println("01", seen[1] == seen[2], seen[4] == seen[5], seen[7] == seen[8], seen[9] == seen[10], seen[1] == seen[3], seen[3] == seen[4], seen[6] == seen[7])
	})
	try("02 every kind in an empty interface", func() {
		vals := []any{nil, 1, int64(1), "s", 1.5, true, []int(nil), []int{1}, map[string]int(nil), (*int)(nil), new(int), struct{}{}, [0]int{}, make(chan int), func() {}, errors.New("e"), &myErr{}, C(1), unsafe.Pointer(nil), uintptr(0), 'r', byte(1), 2i}
		var seen []pointer
		for _, v := range vals {
			h.e = v
			seen = append(seen, we())
		}
		out := ""
		for _, s := range seen {
			out += fmt.Sprint(s.IsNil(), " ")
		}
		fmt.Println("02", out)
		same := 0
		for i := range seen {
			for j := range seen {
				if i < j && seen[i] == seen[j] {
					same++
					fmt.Println("02 equal words", i, j)
				}
			}
		}
		fmt.Println("02", same)
	})
	try("03 error, nested, array and slice elements, tail", func() {
		h.err = errors.New("x")
		h.in.i = C(1)
		h.arr[1] = &A{}
		h.sl = []any{nil, 1, nil}
		h.tail = 77
		fmt.Println("03", p.Apply(unsafe.Offsetof(h.err)).Elem().IsNil(), p.Apply(unsafe.Offsetof(h.in)+unsafe.Offsetof(h.in.i)).Elem().IsNil())
		for i := range h.arr {
			fmt.Println("03 arr", i, p.Apply(unsafe.Offsetof(h.arr)+uintptr(i)*unsafe.Sizeof(h.arr[0])).Elem().IsNil())
		}
		for i := range h.sl {
			fmt.Println("03 sl", i, pointer{unsafe.Pointer(&h.sl[i])}.Elem().IsNil())
		}
		fmt.Println("03", *(*int64)(p.Apply(unsafe.Offsetof(h.tail)).p), unsafe.Sizeof(h.i), unsafe.Offsetof(h.e)-unsafe.Offsetof(h.i))
		h.err = nil
		var err error = (*myErr)(nil)
		h.err = err
		fmt.Println("03", p.Apply(unsafe.Offsetof(h.err)).Elem().IsNil(), h.err == nil)
	})
	try("04 a value, not a pointer, and locals", func() {
		var v holder
		q := pointer{unsafe.Pointer(&v)}
		fmt.Println("04", q.Apply(unsafe.Offsetof(v.i)).Elem().IsNil())
		v.i = C(2)
		fmt.Println("04", q.Apply(unsafe.Offsetof(v.i)).Elem().IsNil())
		c := v
		c.i = nil
		fmt.Println("04", q.Apply(unsafe.Offsetof(v.i)).Elem().IsNil(), pointer{unsafe.Pointer(&c)}.Apply(unsafe.Offsetof(c.i)).Elem().IsNil())
		var l part
		lp := pointer{unsafe.Pointer(&l)}
		before := lp.Elem()
		l = B{}
		after := lp.Elem()
		l = &A{}
		third := lp.Elem()
		fmt.Println("04", before.IsNil(), after.IsNil(), third.IsNil(), after == third, after == lp.Elem(), third == lp.Elem())
	})
	try("05 the word kept, the same type put back", func() {
		h.i = &A{1}
		w1 := wi()
		h.i = B{}
		w2 := wi()
		h.i = &A{2}
		w3 := wi()
		h.e = &A{3}
		fmt.Println("05", w1 == w2, w1 == w3, w1 == we(), w1.p == w3.p, uintptr(w1.p) == uintptr(w3.p), uintptr(w1.p) != 0)
		m := map[unsafe.Pointer]string{w1.p: "A", w2.p: "B"}
		fmt.Println("05", m[wi().p], len(m))
	})
	try("06 reading through the word", func() {
		h.i = C(9)
		w := wi()
		fmt.Println("06", *(*int64)(w.p) != 0)
	})
	try("07 the second word", func() {
		a := &A{7}
		h.i = a
		d := p.Apply(unsafe.Offsetof(h.i) + unsafe.Sizeof(uintptr(0))).Elem()
		fmt.Println("07", d.IsNil(), d.p == unsafe.Pointer(a), (*A)(d.p).n)
	})
	try("08 storing the word", func() {
		h.i = C(9)
		*(*unsafe.Pointer)(p.Apply(unsafe.Offsetof(h.i)).p) = nil
		fmt.Println("08", h.i == nil)
	})
}
