package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(struct{ A Loc }) int, m map[Key]struct{}) int
}

type impl struct{ calls int }

func (*impl) M(fn func(struct{ A Loc }) int, m map[Key]struct{}) int { return fn(struct{ A Loc }{Loc{3}}) + len(m) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(s struct{ A Loc }) int { return s.A.N }, map[Key]struct{}{"a": {}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
