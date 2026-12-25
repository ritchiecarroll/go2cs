package main

import (
	"fmt"
	"example.test/pkgtypelikepkg/store"
)

type Store struct{ N int }

type I interface {
	M(fn func(store.Store) map[Store]store.Store) int
}

type impl struct{ calls int }

func (*impl) M(fn func(store.Store) map[Store]store.Store) int { return fn(store.Store{N: 3})[Store{1}].N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(s store.Store) map[Store]store.Store { return map[Store]store.Store{{1}: s} })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
