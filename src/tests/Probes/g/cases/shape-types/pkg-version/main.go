package main

import (
	"fmt"
	"example.test/pkgversion/api/v2"
	meta "example.test/pkgversion/meta/v1"
)


type I interface {
	M(fn func(api.T, *meta.T) map[api.K]meta.K) string
}

type impl struct{ calls int }

func (*impl) M(fn func(api.T, *meta.T) map[api.K]meta.K) string { return string(fn(api.T{}, &meta.T{N: 2})["x"]) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(a api.T, b *meta.T) map[api.K]meta.K { return map[api.K]meta.K{"x": meta.K(fmt.Sprint(b.N))} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
