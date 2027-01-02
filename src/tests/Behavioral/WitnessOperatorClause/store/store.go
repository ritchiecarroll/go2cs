// Package store keeps values by the ordered key each of them reports.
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
	Puts  int
}

func New[K cmp.Ordered, V Keyer[K]]() *Store[K, V] { return &Store[K, V]{items: map[K]V{}} }

func (s *Store[K, V]) Put(vs ...V) *Store[K, V] {
	for _, v := range vs {
		s.items[v.Key()] = v
		s.Puts++
	}
	return s
}

func (s *Store[K, V]) Delete(k K) (old V, ok bool) {
	if old, ok = s.items[k]; ok {
		delete(s.items, k)
	}
	return
}

func (s *Store[K, V]) Keys() []K { return slices.Sorted(maps.Keys(s.items)) }

func (s *Store[K, V]) Max() (k K) {
	for _, v := range s.items {
		k = max(k, v.Key())
	}
	return
}

func (s *Store[K, V]) All() iter.Seq2[K, V] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(K, V) bool) {
		for _, k := range s.Keys() {
			if !yield(k, s.items[k]) {
				return
			}
		}
	}
	return walk
}

func Map[K cmp.Ordered, V Keyer[K], R any](s *Store[K, V], f func(V) R) (out []R) {
	for _, v := range s.All() {
		out = append(out, f(v))
	}
	return
}

type Number interface {
	~int | ~float64
}

type Measured[N Number] interface {
	Size() N
	Scale(by N) N
}

type Total[N Number, M Measured[N]] struct {
	Items []M
	Sum   N
}

func (t *Total[N, M]) Add(ms ...M) *Total[N, M] {
	for _, m := range ms {
		t.Items = append(t.Items, m)
		t.Sum += m.Size() + m.Scale(2)
	}
	return t
}
