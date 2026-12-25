package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func([2]Loc) [3][]Loc, m map[[2]int]Loc) int
}

type impl struct{ calls int }

func (*impl) M(fn func([2]Loc) [3][]Loc, m map[[2]int]Loc) int { return fn([2]Loc{{1}, {2}})[1][0].N + m[[2]int{1, 2}].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(a [2]Loc) (r [3][]Loc) { r[1] = a[1:]; return }, map[[2]int]Loc{{1, 2}: {40}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
