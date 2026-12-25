package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
func (l Loc) Show(k Key) string { return fmt.Sprint(k, l.N) }

type I interface {
	M(fn func(interface{ Show(Key) string }) string) string
}

type impl struct{ calls int }

func (*impl) M(fn func(interface{ Show(Key) string }) string) string { return fn(Loc{3}) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(s interface{ Show(Key) string }) string { return s.Show("k") })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
