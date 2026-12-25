package main

import (
	"fmt"
	. "time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(Duration) Month, m map[Month]Duration) string
}

type impl struct{ calls int }

func (*impl) M(fn func(Duration) Month, m map[Month]Duration) string { return fmt.Sprint(fn(Second), m[May]) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(d Duration) Month { return May }, map[Month]Duration{May: Second})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
