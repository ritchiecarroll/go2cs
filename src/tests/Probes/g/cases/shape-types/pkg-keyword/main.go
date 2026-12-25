package main

import (
	"fmt"
	"example.test/pkgkeyword/base"
	"example.test/pkgkeyword/internal/event"
)


type I interface {
	M(fn func(base.T, event.T) map[event.K]base.AL) int
}

type impl struct{ calls int }

func (*impl) M(fn func(base.T, event.T) map[event.K]base.AL) int { return fn(base.T{N: 4}, event.T{N: 5})["e"].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(b base.T, e event.T) map[event.K]base.AL { return map[event.K]base.AL{"e": {N: b.N * e.N}} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
