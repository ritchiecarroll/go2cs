package lib

import "fmt"

type Item[T any] interface {
	Hash() int
	Equals(T) bool
}

type Comparator[T any] interface {
	Hash1(T) int
	Equals2(a, b T) bool
}

// Equal is antlr's ObjEqComparator: self-constrained, no field names T.
type Equal[T Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

// Keeps has a field that names T.
type Keeps[T Item[T]] struct {
	Last T
	n    int
}

func (e *Keeps[T]) Hash1(o T) int       { e.Last = o; e.n++; return o.Hash() }
func (e *Keeps[T]) Equals2(a, b T) bool { e.Last = b; e.n++; return a.Equals(b) }

type Store[T any, C Comparator[T]] struct {
	cmp C
	m   map[int][]T
	N   int
}

func NewStore[T any, C Comparator[T]](c C) *Store[T, C] {
	return &Store[T, C]{cmp: c, m: map[int][]T{}}
}

func (s *Store[T, C]) Put(v T) (T, bool) {
	h := s.cmp.Hash1(v)
	for _, x := range s.m[h] {
		if s.cmp.Equals2(x, v) {
			return x, true
		}
	}
	s.m[h] = append(s.m[h], v)
	s.N++
	return v, false
}

func (s *Store[T, C]) Cmp() C { return s.cmp }

// Outer hands its own parameter into both.
type Outer[T Item[T]] struct {
	S *Store[T, *Equal[T]]
	E Equal[T]
}

func NewOuter[T Item[T]]() *Outer[T] {
	o := &Outer[T]{}
	o.S = NewStore[T, *Equal[T]](&o.E)
	return o
}

func (o *Outer[T]) Put(v T) bool { _, had := o.S.Put(v); return had }

type Word struct{ S string }

func (w *Word) Hash() int           { return len(w.S) }
func (w *Word) Equals(o *Word) bool { return w.S == o.S }

type Val struct{ N int }

func (v Val) Hash() int         { return v.N % 3 }
func (v Val) Equals(o Val) bool { return v == o }

// Made is a store the library itself instantiates, as an any.
func Made() any { return NewStore[*Word, *Equal[*Word]](&Equal[*Word]{}) }

func MadeVal() any { return NewStore[Val, *Equal[Val]](&Equal[Val]{}) }

func Generic[T Item[T]](xs ...T) any {
	s := NewStore[T, *Equal[T]](new(Equal[T]))
	for _, x := range xs {
		s.Put(x)
	}
	return s
}

func Name(a any) string {
	switch a.(type) {
	case *Store[*Word, *Equal[*Word]]:
		return "store of *Word"
	case *Store[Val, *Equal[Val]]:
		return "store of Val"
	case *Store[*Word, *Keeps[*Word]]:
		return "keeping store of *Word"
	}
	return fmt.Sprintf("other %T", a)
}

// Sizer and Sum: a constraint without a type parameter, over a witnessed type.
type Sizer interface{ Size() int }

type Box[S Sizer] struct{ In S }

func (b *Box[S]) Size() int { return b.In.Size() + 1 }

func Total[S Sizer](s ...S) (n int) {
	for _, x := range s {
		n += x.Size()
	}
	return n
}

type Nest[S Sizer] struct{ H Box[*Box[S]] }
