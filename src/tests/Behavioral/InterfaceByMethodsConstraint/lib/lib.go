// Package lib declares generics that another package instantiates at its own interfaces.
package lib

type Collectable[T any] interface {
	Hash() int
	Equals(other Collectable[T]) bool
}

type Comparator[T any] interface {
	Hash1(o T) int
	Equals2(T, T) bool
}

type Eq[T Collectable[T]] struct{}

func (c *Eq[T]) Equals2(a, b T) bool { return a.Equals(b) }
func (c *Eq[T]) Hash1(o T) int       { return o.Hash() }

type Store[T any, C Comparator[T]] struct {
	cmp   Comparator[T]
	items map[int][]T
}

func NewStore[T any, C Comparator[T]](cmp Comparator[T]) *Store[T, C] {
	return &Store[T, C]{cmp: cmp, items: map[int][]T{}}
}

func (s *Store[T, C]) Put(v T) (T, bool) {
	h := s.cmp.Hash1(v)
	for _, x := range s.items[h] {
		if s.cmp.Equals2(x, v) {
			return x, true
		}
	}
	s.items[h] = append(s.items[h], v)
	return v, false
}

func Size[T interface{ Len() int }](x T) int { return x.Len() }

type Lener interface{ Len() int }

func Largest[T Lener](xs []T) (best T) {
	for i, x := range xs {
		if i == 0 || x.Len() > best.Len() {
			best = x
		}
	}
	return
}
