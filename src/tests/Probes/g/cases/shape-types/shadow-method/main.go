package main

import (
	"fmt"
)

type Data struct{ N int }
func (d Data) M() int { return d.N }
type Name struct{ Data }

type I interface {
	M(fn func(Name) Data, m map[Data]Name) int
}

type impl struct{ calls int }

func (*impl) M(fn func(Name) Data, m map[Data]Name) int { return fn(Name{Data{3}}).M() + m[Data{1}].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(n Name) Data { return n.Data }, map[Data]Name{{1}: {Data{8}}})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
