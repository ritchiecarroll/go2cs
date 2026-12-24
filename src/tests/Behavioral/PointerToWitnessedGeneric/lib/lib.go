// Package lib declares a store over a comparator that is generic over an item with a method of its own.
package lib

type Item[T any] interface {
	Hash() int
	Equals(other T) bool
}

type Comparator[T any] interface {
	Hash1(o T) int
	Equals2(a, b T) bool
}

type Equal[T Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

type Store[T any, C Comparator[T]] struct {
	by  map[int][]T
	cmp C
}

func NewStore[T any, C Comparator[T]](cmp C) *Store[T, C] {
	return &Store[T, C]{by: map[int][]T{}, cmp: cmp}
}

func (s *Store[T, C]) Put(v T) (T, bool) {
	h := s.cmp.Hash1(v)
	for _, have := range s.by[h] {
		if s.cmp.Equals2(have, v) {
			return have, true
		}
	}
	s.by[h] = append(s.by[h], v)
	return v, false
}

func (s *Store[T, C]) Comparator() C { return s.cmp }

type Word struct{ S string }

func (w *Word) Hash() int               { return len(w.S) }
func (w *Word) Equals(other *Word) bool { return w.S == other.S }

// Words holds the instantiation in a field, as another package names it.
type Words struct {
	Store *Store[*Word, *Equal[*Word]]
}

func NewWords() *Words {
	return &Words{NewStore[*Word, *Equal[*Word]](&Equal[*Word]{})}
}
