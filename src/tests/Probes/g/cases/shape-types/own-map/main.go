package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(m map[Key]Loc) int
}

type impl struct{ calls int }

func (*impl) M(m map[Key]Loc) int { return m["a"].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(map[Key]Loc{"a": {4}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
