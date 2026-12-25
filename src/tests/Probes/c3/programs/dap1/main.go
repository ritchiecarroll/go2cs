package main

import "fmt"

type Slice []int
type Int4 [4]int
type PInt4 *[4]int
type PN *Int4
type Bytes *[2]byte

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, r)
		}
	}()
	f()
}

func conv[T interface{ ~*[4]int }](s []int) T { return T(s) }
func named[T interface{ ~*Int4 }](s Slice) (t T) {
	if len(s) >= len(t) {
		t = T(s[:len(t)])
	}
	return
}
func exact[T interface{ *[4]int }](s []int) T { return T(s) }
func set[T interface{ ~*[4]int }](p T)       { *p = [4]int{6, 6, 6} }
func setExact[T interface{ *[4]int }](p T)   { *p = [4]int{7, 7} }
func elem[T ~*[4]int](p T, s []int) bool     { return &p[1] == &s[1] }

type holder struct {
	p  PInt4
	ps []PInt4
}

func give(s []int) PInt4 { return PInt4(s) }

func main() {
	s := Slice{1, 2, 3, 4, 5}
	p := PInt4(s)
	p[0] = 10
	fmt.Println(s, &p[0] == &s[0], len(p), cap(p), p[3])
	for i, v := range p {
		fmt.Print(i, v, " ")
	}
	fmt.Println()
	q := PN(s[1:])
	q[1]++
	fmt.Println(s, *q, q[1:3], p[:2])
	a := [4]int{7, 8}
	p = &a
	p[2] = 9
	fmt.Println(a, *p)
	p2 := PInt4(&a)
	fmt.Println(p == p2, p2 == nil, (*[4]int)(p2) == &a)
	*p = [4]int{1}
	fmt.Println(a)
	b := Bytes([]byte("hey"))
	fmt.Println(*b, len(b))
	var n []int
	try("nil", func() { fmt.Println(PInt4(n)) })
	try("short", func() { fmt.Println(PInt4(s[:2])) })
	var z PInt4
	fmt.Println(z == nil, len(z))
	try("deref", func() { fmt.Println(z[1]) })
	type Z *[0]int
	fmt.Println(Z(n) == nil, Z(s[:0]) == nil)
	for i := range PInt4(s) {
		fmt.Print(i)
	}
	fmt.Println(PInt4(s)[1], (*PInt4(s))[2], fmt.Sprintf("%T %v", p2, *p2))
	t := []int{1, 2, 3, 4, 5, 6}
	c := conv[PInt4](t)
	c[1] = 20
	d := conv[*[4]int](t)
	d[2] = 30
	e := named[PN](t)
	e[3] = 40
	f := exact(t)
	f[0] = 50
	fmt.Println(t, *c, *d, *e, *f, elem(c, t), elem(d, t[1:]))
	set(c)
	fmt.Println(t)
	setExact(d)
	fmt.Println(t)
	try("conv short", func() { fmt.Println(conv[PInt4](t[:3])) })
	h := holder{p: PInt4(t[1:]), ps: []PInt4{PInt4(t), PInt4(t[2:])}}
	*h.p = [4]int{3, 1, 4, 1}
	*h.ps[1] = [4]int{5, 9, 2, 6}
	fmt.Println(t, *h.p, *h.ps[0], *give(t), h.p == PInt4(t[1:]), &h.p[1] == &t[2], &h.ps[1][0] != &t[2])
	x, y := *h.p, 1
	*h.p, y = [4]int{}, 2
	fmt.Println(t, x, y)
	for _, *h.p = range [][4]int{{1}, {2}} {
	}
	ch := make(chan [4]int, 1)
	ch <- [4]int{8}
	select {
	case *h.p = <-ch:
	}
	fmt.Println(t)
	var i any = PInt4(t)
	_, ok := i.(PInt4)
	_, ok2 := i.(*[4]int)
	fmt.Println(ok, ok2)
	n1 := 0
	for i := range h.p {
		n1 += i
	}
	for i := range give(t) {
		n1 += i
	}
	for range give(t) {
		n1++
	}
	for i, v := range give(t) {
		n1 += i * v
	}
	for i := range z {
		n1 += i
	}
	for i := range PInt4(t[:1]) {
		n1 += i
	}
	for i := range func() PN { fmt.Println("called"); return PN(t) }() {
		n1 += i
	}
	fmt.Println(n1, len(PInt4(t[:1])), rng(PInt4(t)), rng(nil), rngv(PInt4(t)), sum(PInt4(t)), sum(&a), sumCall(func() PInt4 { return give(t) }), sumCall(func() *[4]int { return &a }), sum[PInt4](nil), len(give(t)), cap(give(t)))
	copy(give(t)[1:], []int{9, 9})
	fmt.Println(give(t)[1:], *give(t))
	give(t)[3]++
	fmt.Println(t)
}

func rng(p PInt4) (n int) {
	for i := range p {
		n += i
	}
	return
}
func rngv(p PInt4) (n int) {
	for i, v := range p {
		n += i * v
	}
	return
}
func sum[T interface{ ~*[4]int }](p T) (n int) {
	for i := range p {
		n += i
	}
	return n + len(p)
}

func sumCall[T interface{ ~*[4]int }](f func() T) (n int) {
	for i := range f() {
		n += i
	}
	for i, v := range f() {
		n += i * v
	}
	return
}
