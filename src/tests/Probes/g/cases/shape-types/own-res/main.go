package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M() func(k Key) (l Loc, err error)
}

type impl struct{ calls int }

func (*impl) M() func(k Key) (l Loc, err error) { return func(k Key) (Loc, error) { return Loc{len(k)}, nil } }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(fmt.Sprint(h.v.M()("abc"))) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
