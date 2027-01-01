// The pointer to an array's first element is the pointer to the array, and to each struct that begins with it: Go's
// `(*holder)(unsafe.Pointer(&h.a[0])) == h`. go2cs keeps an array in storage of its own, so the element's pointer has to
// know the struct. Before, the conversion read the struct out of the array's elements: the pointer was not h, a field after
// the array read as 0 and a write to it was lost, in silence.
package main

import (
	"fmt"
	"unsafe"
)

type only struct{ a [4]byte }
type two struct{ a [2]int64 }
type more struct {
	a [2]int64
	n int
}
type nest struct {
	m more
	s string
}
type onlyNest struct{ o only }
type elems struct{ a [2]pt }
type pt struct{ x, y int32 }
type refs struct {
	a [2]string
	n int
}
type onlyRefs struct{ a [2]*int }
type key [4]byte
type keyed struct{ k key }
type gen[T any] struct{ a [3]T }
type arr2 struct{ a [2][2]int16 }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func ptr(p unsafe.Pointer) unsafe.Pointer { return p }

func main() {
	one()
	through()
	arrays()
	inline()
}

func one() {
	try("only", func() {
		t := &only{[4]byte{1, 2, 3, 4}}
		u := (*only)(unsafe.Pointer(&t.a[0]))
		fmt.Println("only", u == t, u.a[1], (*only)(unsafe.Pointer(&t.a)) == t, (*only)(ptr(unsafe.Pointer(&t.a[0]))) == t)
		u.a[2] = 9
		fmt.Println(t.a[2], map[*only]int{t: 5}[u])
	})
	try("two", func() {
		t := &two{[2]int64{1, 2}}
		u := (*two)(unsafe.Pointer(&t.a[0]))
		fmt.Println("two", u == t, u.a[1], (*two)(unsafe.Pointer(&t.a)) == t)
		u.a[1] = 9
		*(*two)(unsafe.Pointer(&t.a[0])) = two{[2]int64{7, 8}}
		fmt.Println(t.a)
	})
	try("more", func() {
		t := &more{[2]int64{1, 2}, 3}
		u := (*more)(unsafe.Pointer(&t.a[0]))
		fmt.Println("more", u == t, u.n, (*more)(unsafe.Pointer(&t.a)) == t)
		u.n = 8
		fmt.Println(t.n)
	})
	try("nest", func() {
		t := &nest{more{[2]int64{1, 2}, 3}, "s"}
		u := (*nest)(unsafe.Pointer(&t.m.a[0]))
		fmt.Println("nest", u == t, u.s, (*more)(unsafe.Pointer(&t.m.a[0])) == &t.m, (*nest)(unsafe.Pointer(&t.m.a)) == t)
		u.s = "z"
		fmt.Println(t.s)
	})
	try("onlyNest", func() {
		t := &onlyNest{only{[4]byte{1, 2, 3, 4}}}
		fmt.Println("onlyNest", (*onlyNest)(unsafe.Pointer(&t.o.a[0])) == t, (*only)(unsafe.Pointer(&t.o.a[0])) == &t.o, (*onlyNest)(unsafe.Pointer(&t.o.a)) == t)
	})
	try("elems", func() {
		t := &elems{[2]pt{{1, 2}, {3, 4}}}
		fmt.Println("elems", (*elems)(unsafe.Pointer(&t.a[0])) == t, (*elems)(unsafe.Pointer(&t.a[0].x)) == t, (*pt)(unsafe.Pointer(&t.a[0].x)) == &t.a[0])
		u := (*elems)(unsafe.Pointer(&t.a[0].x))
		u.a[1].y = 40
		fmt.Println(t.a)
	})
	try("refs", func() {
		t := &refs{[2]string{"a", "b"}, 2}
		u := (*refs)(unsafe.Pointer(&t.a[0]))
		fmt.Println("refs", u == t, u.a[1], u.n)
		v := &onlyRefs{}
		w := (*onlyRefs)(unsafe.Pointer(&v.a[0]))
		w.a[1] = new(int)
		fmt.Println(w == v, v.a[1] != nil)
	})
	try("keyed", func() {
		t := &keyed{key{1, 2}}
		fmt.Println("keyed", (*keyed)(unsafe.Pointer(&t.k[0])) == t, (*keyed)(unsafe.Pointer(&t.k)) == t, (*key)(unsafe.Pointer(t)) == &t.k)
	})
	try("gen", func() {
		t := &gen[uint32]{[3]uint32{1, 2, 3}}
		u := (*gen[uint32])(unsafe.Pointer(&t.a[0]))
		u.a[2] = 30
		fmt.Println("gen", u == t, t.a)
		v := &arr2{}
		x := (*arr2)(unsafe.Pointer(&v.a[0][0]))
		x.a[1][1] = 5
		fmt.Println(x == v, (*arr2)(unsafe.Pointer(&v.a[0])) == v, v.a)
	})
	try("slice", func() {
		s := make([]only, 3)
		fmt.Println("slice", (*only)(unsafe.Pointer(&s[1].a[0])) == &s[1], (*only)(unsafe.Pointer(&s[1].a[0])) == &s[0], (*only)(unsafe.Pointer(&s[1].a)) == &s[1])
		m := make([]more, 2)
		fmt.Println((*more)(unsafe.Pointer(&m[1].a[0])) == &m[1])
		b := make([]byte, 8)
		o := (*only)(unsafe.Pointer(&b[4]))
		o.a[1] = 3
		fmt.Println(b, o == (*only)(unsafe.Pointer(&b[4])), (*byte)(unsafe.Pointer(o)) == &b[4])
	})
	try("fields", func() {
		t := &struct {
			n int32
			o only
		}{}
		u := (*only)(unsafe.Pointer(&t.o.a[0]))
		u.a[3] = 6
		fmt.Println("fields", u == &t.o, t.o.a)
		var g only
		v := (*only)(unsafe.Pointer(&g.a[0]))
		v.a[0] = 2
		fmt.Println(v == &g, g.a, unsafe.Pointer(v) == unsafe.Pointer(&g))
	})
}
