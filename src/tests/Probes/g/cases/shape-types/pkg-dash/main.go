package main

import (
	"fmt"
	"example.test/pkgdash/my-lib.go"
)


type I interface {
	M(fn func(...*lib.T) map[lib.K]lib.E) int
}

type impl struct{ calls int }

func (*impl) M(fn func(...*lib.T) map[lib.K]lib.E) int { return len(fn(&lib.T{}, nil)) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(t ...*lib.T) map[lib.K]lib.E { return map[lib.K]lib.E{"a": nil} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
