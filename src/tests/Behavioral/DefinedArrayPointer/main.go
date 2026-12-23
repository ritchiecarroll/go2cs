// A defined type over a pointer to an array, `type P *[4]int`: a slice converted to it shares the slice's storage, and it
// is indexed, sliced, ranged, compared and assigned through as the pointer is. So is a type parameter that stands for one.
package main

import "fmt"

type Slice []int
type Int4 [4]int
type Ptr *[4]int
type NamedPtr *Int4
type Bytes *[2]byte
type Empty *[0]int

type holder struct {
	p  Ptr
	ps []Ptr
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+":", r)
		}
	}()
	f()
}

func core[T interface{ ~*[4]int }](s []int) T { return T(s) }
func exact[T interface{ *[4]int }](s []int) T { return T(s) }
func set[T interface{ ~*[4]int }](p T)        { *p = [4]int{6, 6, 6} }
func setExact[T interface{ *[4]int }](p T)    { *p = [4]int{7, 7} }
func isSecond[T ~*[4]int](p T, s []int) bool  { return &p[1] == &s[1] }

func take[T interface{ ~*Int4 }](s Slice) (t T) {
	if len(s) >= len(t) {
		t = T(s[:len(t)])
	}
	return
}

func give(s []int) Ptr { return Ptr(s) }

func indexes(p Ptr) (n int) {
	for i := range p {
		n += i
	}
	return
}

func products(p Ptr) (n int) {
	for i, v := range p {
		n += i * v
	}
	return
}

func coreIndexes[T interface{ ~*[4]int }](p T, f func() T) (n int) {
	for i := range p {
		n += i
	}
	for i := range f() {
		n += 10 * i
	}
	return n + 100*len(p)
}

func conversions() {
	s := Slice{1, 2, 3, 4, 5}
	p := Ptr(s)
	p[0] = 10
	fmt.Println(s, &p[0] == &s[0], &p[1] != &s[1], len(p), cap(p), p[3])
	q := NamedPtr(s[1:])
	q[1]++
	fmt.Println(s, *q, q[1:3], p[:2])
	b := Bytes([]byte("hey"))
	fmt.Println(*b, len(b))
	fmt.Println(Ptr(s)[1], (*Ptr(s))[2], *give(s))

	var none []int
	fmt.Println(Empty(none) == nil, Empty(s[:0]) == nil)
	try("nil", func() { fmt.Println(Ptr(none)) })
	try("short", func() { fmt.Println(Ptr(s[:2])) })

	var v any = p
	_, isPtr := v.(Ptr)
	_, isPlain := v.(*[4]int)
	fmt.Println(isPtr, isPlain)
}

func assignments() {
	a := [4]int{7, 8}
	alias := a[:]
	p := Ptr(&a)
	*p = [4]int{1}
	fmt.Println(a, alias)

	t := []int{1, 2, 3, 4, 5, 6}
	h := holder{p: Ptr(t[1:]), ps: []Ptr{Ptr(t), Ptr(t[2:])}}
	*h.p = [4]int{3, 1, 4, 1}
	*h.ps[1] = [4]int{5, 9, 2, 6}
	fmt.Println(t, *h.p, *h.ps[0], &h.p[1] == &t[2], &h.ps[1][0] != &t[2])
	x, y := *h.p, 1
	*h.p, y = [4]int{}, 2
	fmt.Println(t, x, y)
	for _, *h.p = range [][4]int{{1}, {2}} {
	}
	fmt.Println(t)
	ch := make(chan [4]int, 1)
	ch <- [4]int{8}
	select {
	case *h.p = <-ch:
	}
	fmt.Println(t)
}

func typeParameters() {
	t := []int{1, 2, 3, 4, 5, 6}
	c := core[Ptr](t)
	c[1] = 20
	d := core[*[4]int](t)
	d[2] = 30
	e := take[NamedPtr](t)
	e[3] = 40
	f := exact(t)
	f[0] = 50
	fmt.Println(t, *c, *d, *e, *f, isSecond(c, t), isSecond(d, t[1:]))
	set(c)
	fmt.Println(t)
	setExact(d)
	fmt.Println(t)
	try("short", func() { fmt.Println(core[Ptr](t[:3])) })
	fmt.Println(coreIndexes(c, func() Ptr { return give(t) }), coreIndexes(d, func() *[4]int { return nil }))
}

func ranges() {
	t := []int{3, 1, 4, 1, 5}
	var none Ptr
	n := 0
	for i := range none {
		n += i
	}
	for i := range Ptr(t[:1]) {
		n += i
	}
	for range give(t) {
		n++
	}
	for i := range func() NamedPtr { fmt.Println("called"); return NamedPtr(t) }() {
		n += i
	}
	fmt.Println(n, len(Ptr(t[:1])), indexes(none), indexes(give(t)), products(give(t)))
	try("range", func() { fmt.Println(products(none)) })
}

func main() {
	conversions()
	assignments()
	typeParameters()
	ranges()
}
