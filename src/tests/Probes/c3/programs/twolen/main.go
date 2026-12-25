package main

import "fmt"

type in struct{ n int }
type out struct {
	in in
	v  [2]int
}

func addr[T ~[4]int | ~[5]int](x T) (*int, T) {
	p := &x[1]
	*p = 77
	x[2]++
	return p, x
}

func deep[T ~[2]out | ~[3]out | ~[]out](x T) (int, T) {
	p := &x[1].in.n
	*p = 5
	q := &x[0].v[1]
	*q = 6
	r := &x[1]
	r.v[0] = 7
	x[0].v[0]++
	return *p + *q, x
}

type hold[T ~[2]int | ~[3]int] struct{ v T }

func (h *hold[T]) at(i int) *int { return &h.v[i] }

func viaPointer[T ~[2]int | ~[3]int | ~[]int](p *T) *int {
	(*p)[0]++
	return &(*p)[1]
}

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	p, b := addr(a)
	*p = 9
	fmt.Println(*p, a, b)
	c := [2]out{}
	n, d := deep(c)
	fmt.Println(n, c, d)
	s := make([]out, 2)
	n, e := deep(s)
	fmt.Println(n, s, e)
	h := hold[[3]int]{[3]int{1, 2, 3}}
	*h.at(1) = 8
	fmt.Println(h)
	f := [2]int{1, 2}
	*viaPointer(&f) = 11
	g := []int{1, 2}
	*viaPointer(&g) = 12
	fmt.Println(f, g)
}
