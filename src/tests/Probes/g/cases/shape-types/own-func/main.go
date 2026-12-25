package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(Loc) error) error
}

type impl struct{ calls int }

func (*impl) M(fn func(Loc) error) error { return fn(Loc{3}) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(l Loc) error { return fmt.Errorf("n %d", l.N) })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
