package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type F func(Loc) F
type MF map[Key]F

type I interface {
	M(fn func(F, MF) F) bool
}

type impl struct{ calls int }

func (*impl) M(fn func(F, MF) F) bool { return fn(nil, nil) == nil }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(f F, m MF) F { return m["x"] })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
