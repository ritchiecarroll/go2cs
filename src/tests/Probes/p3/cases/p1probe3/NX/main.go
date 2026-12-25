package main

import "fmt"

type node struct{ v int }

type Cmp interface{ comparable }

// Exact pointer terms beside an element that adds no term: nil comparisons only.
func exactAny[T interface {
	*int
	any
}](p T) bool {
	return p == nil
}

func exactCmp[T interface {
	*node
	Cmp
}](p T) bool {
	return nil != p
}

func exactUnion[T interface {
	*int | *node
	interface{}
}](p T) bool {
	return p == nil
}

type cell[P interface {
	*node
	any
}] struct{ p P }

func (c cell[P]) empty() bool { return c.p == nil }

func main() {
	x := 4
	n := &node{v: 5}
	fmt.Println(exactAny(&x), exactAny[*int](nil), exactCmp(n), exactCmp[*node](nil))
	fmt.Println(exactUnion(&x), exactUnion[*node](nil), cell[*node]{p: n}.empty(), cell[*node]{}.empty())
}
