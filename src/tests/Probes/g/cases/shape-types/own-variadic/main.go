package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(...Loc) int) int
}

type impl struct{ calls int }

func (*impl) M(fn func(...Loc) int) int { return fn(Loc{1}, Loc{2}) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(l ...Loc) int { return len(l) + l[1].N })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
