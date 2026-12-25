package main

import "fmt"

type node struct{ v int }

type Cmp interface{ comparable }

// Exact pointer terms beside an element that adds no term.
func exactAny[T interface {
	*int
	any
}](p T) int {
	if p == nil {
		return -1
	}
	*p += 1
	return *p
}

func exactCmp[T interface {
	*node
	Cmp
}](p T) int {
	if p == nil {
		return -1
	}
	(*p).v *= 2
	return (*p).v
}

type cell[P interface {
	*node
	any
}] struct{ p P }

func (c cell[P]) get() int {
	if c.p == nil {
		return 0
	}
	return (*c.p).v
}

func swap[T interface {
	*int
	Cmp
}](a, b T) (T, T) {
	if a == nil || b == nil {
		return a, b
	}
	*a, *b = *b, *a
	return b, a
}

func main() {
	x, y := 4, 9
	fmt.Println(exactAny(&x), x, exactAny[*int](nil))
	n := &node{v: 5}
	fmt.Println(exactCmp(n), n.v, exactCmp[*node](nil))
	fmt.Println(cell[*node]{p: n}.get(), cell[*node]{}.get())
	a, b := swap(&x, &y)
	fmt.Println(x, y, *a, *b)
	c, d := swap[*int](nil, &x)
	fmt.Println(c == nil, *d)
}
