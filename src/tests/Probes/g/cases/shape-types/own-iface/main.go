package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type Shower interface{ Show() string }
func (l Loc) Show() string { return fmt.Sprint("loc", l.N) }

type I interface {
	M(fn func(Shower) string, m map[Shower]int) string
}

type impl struct{ calls int }

func (*impl) M(fn func(Shower) string, m map[Shower]int) string { return fn(Loc{1}) + fmt.Sprint(m[Loc{2}]) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(s Shower) string { return s.Show() }, map[Shower]int{Loc{2}: 9})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
