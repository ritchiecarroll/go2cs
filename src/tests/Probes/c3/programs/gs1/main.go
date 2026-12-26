package main

import (
	"fmt"
	"slices"
)

type Box[T any] struct {
	V T
	N int
}
type S struct {
	K [2]int
	N int
}
type D [2]int

func set[T any](p *T, v T)           { *p = v }
func swapp[T any](p, q *T)           { *p, *q = *q, *p }
func zero[T any](p *T)               { var z T; *p = z }
func at[T any](s []T, i int, v T)    { s[i] = v }
func swaps[T any](s []T, i, j int)   { s[i], s[j] = s[j], s[i] }
func field[T any](b *Box[T], v T)    { b.V = v }
func (b *Box[T]) Set(v T)            { b.V = v }
func mapset[T any](m map[int]T, v T) { m[1] = v }
func rng[T any](p *T, s []T) {
	for _, *p = range s {
	}
}
func call[T any](p *T, f func() T)     { *p = f() }
func whole[T any](b *Box[T], c Box[T]) { *b = c }
func local[T any](v, w T) (T, *T)      { x := v; p := &x; x = w; return x, p }
func three[T any](a, b, c *T)          { *a, *b, *c = *b, *c, *a }

func main() {
	a := [2]int{1, 2}
	s := a[:]
	set(&a, [2]int{8, 9})
	fmt.Println("set", a, s)
	b := [2]int{3, 4}
	t := b[:]
	swapp(&a, &b)
	fmt.Println("swapp", a, b, s, t)
	zero(&a)
	fmt.Println("zero", a, s)
	r := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	r0, r1 := r[0][:], r[1][:]
	at(r, 0, [2]int{7, 7})
	fmt.Println("at", r, r0)
	swaps(r, 0, 1)
	fmt.Println("swaps", r, r0, r1)
	slices.Reverse(r)
	fmt.Println("reverse", r, r0, r1)
	slices.SortFunc(r, func(x, y [2]int) int { return x[0] - y[0] })
	fmt.Println("sort", r, r0, r1)
	x := Box[[2]int]{V: [2]int{1, 1}}
	xs := x.V[:]
	field(&x, [2]int{2, 2})
	fmt.Println("field", x, xs)
	x.Set([2]int{3, 3})
	fmt.Println("method", x, xs)
	whole(&x, Box[[2]int]{V: [2]int{4, 4}})
	fmt.Println("whole", x, xs)
	q := S{K: [2]int{1, 2}}
	qs := q.K[:]
	set(&q, S{K: [2]int{5, 5}})
	fmt.Println("struct", q, qs)
	d := D{1, 2}
	ds := d[:]
	set(&d, D{6, 6})
	fmt.Println("defined", d, ds)
	n := [2][2]int{{1, 2}, {3, 4}}
	ns := n[1][:]
	set(&n, [2][2]int{{5, 6}, {7, 8}})
	fmt.Println("nested", n, ns)
	rng(&a, r)
	fmt.Println("range", a, s)
	call(&a, func() [2]int { return b })
	b[0] = 99
	fmt.Println("call", a, s, b)
	v1, v2 := local(a, b)
	fmt.Println("local", v1, *v2)
	three(&r[0], &r[1], &r[2])
	fmt.Println("three", r, r0, r1)
	m := map[int][2]int{}
	mapset(m, a)
	a[1] = 55
	fmt.Println("map", m, a)
	var i any = a
	a[0] = 77
	fmt.Println("any", i, a)
}
