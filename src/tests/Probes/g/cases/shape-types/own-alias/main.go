package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type A = Loc
type MA = map[Key]Loc
type FA = func(A) MA

type I interface {
	M(fn FA, m MA) int
}

type impl struct{ calls int }

func (*impl) M(fn FA, m MA) int { return fn(A{2})["z"].N + len(m) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(a A) MA { return MA{"z": a} }, MA{"q": {}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
