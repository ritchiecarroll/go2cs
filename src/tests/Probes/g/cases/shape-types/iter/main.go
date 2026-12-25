package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(m map[Key]Loc) iter.Seq2[Key, Loc]
}

type impl struct{ calls int }

func (*impl) M(m map[Key]Loc) iter.Seq2[Key, Loc] { return maps.All(m) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(len(slices.Collect(maps.Keys(maps.Collect(h.v.M(map[Key]Loc{"a": {1}, "b": {2}})))))) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
