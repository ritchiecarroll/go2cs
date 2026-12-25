package main

import (
	"fmt"
)

type event struct{ N int }
type object struct{ N int }
type params map[object]event

type I interface {
	M(fn func(object, event) params) int
}

type impl struct{ calls int }

func (*impl) M(fn func(object, event) params) int { return fn(object{1}, event{2})[object{1}].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(o object, e event) params { return params{o: e} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
