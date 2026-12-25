package store

import (
	"cmp"
	"iter"
	"maps"
	"slices"
)

type Keyer[K cmp.Ordered] interface{ Key() K }
type Store[K cmp.Ordered, V Keyer[K]] struct {
	items map[K]V
	Hook  func(op string, k K)
	Stats
}
type Stats struct{ Puts, Dels int }

func (s Stats) Total() int { return s.Puts + s.Dels }

type Option[K cmp.Ordered, V Keyer[K]] func(*Store[K, V])

func WithHook[K cmp.Ordered, V Keyer[K]](f func(string, K)) Option[K, V] {
	return func(s *Store[K, V]) { s.Hook = f }
}
func New[K cmp.Ordered, V Keyer[K]](opts ...Option[K, V]) *Store[K, V] {
	s := &Store[K, V]{items: map[K]V{}, Hook: func(string, K) {}}
	for _, o := range opts {
		o(s)
	}
	return s
}
func (s *Store[K, V]) Put(vs ...V) *Store[K, V] {
	for _, v := range vs {
		s.items[v.Key()] = v
		s.Puts++
		s.Hook("put", v.Key())
	}
	return s
}
func (s *Store[K, V]) Delete(k K) (old V, ok bool) {
	if old, ok = s.items[k]; ok {
		delete(s.items, k)
		s.Dels++
	}
	s.Hook("del", k)
	return
}
func (s *Store[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range slices.Sorted(maps.Keys(s.items)) {
			if !yield(k, s.items[k]) {
				return
			}
		}
	}
}
func Map[K cmp.Ordered, V Keyer[K], R any](s *Store[K, V], f func(V) R) (out []R) {
	for _, v := range s.All() {
		out = append(out, f(v))
	}
	return
}
