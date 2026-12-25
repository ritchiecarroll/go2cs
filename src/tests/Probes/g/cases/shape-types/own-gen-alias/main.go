package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type GA[T any] = map[Key]T

type I interface {
	M(fn func(GA[Loc]) int) int
}

type impl struct{ calls int }

func (*impl) M(fn func(GA[Loc]) int) int { return fn(GA[Loc]{"k": {7}}) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(g GA[Loc]) int { return g["k"].N })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
