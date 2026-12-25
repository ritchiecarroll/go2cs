package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type Box[T any] struct{ V T }

type I interface {
	M(fn func(Box[Loc]) Box[map[Key]int]) int
}

type impl struct{ calls int }

func (*impl) M(fn func(Box[Loc]) Box[map[Key]int]) int { return fn(Box[Loc]{Loc{2}}).V["k"] }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(b Box[Loc]) Box[map[Key]int] { return Box[map[Key]int]{map[Key]int{"k": b.V.N}} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
