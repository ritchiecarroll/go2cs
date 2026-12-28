package main

import "fmt"

// The same constraint over types of this package, one of them a struct.
type meters int32
type span struct{ from, to int64 }

type units interface{ meters | span }

type sum[T units] interface {
	Add(T) T
	Sign() int
}

func (m meters) Add(o meters) meters { return m + o }
func (s span) Add(o span) span       { return span{s.from + o.from, s.to + o.to} }
func (m meters) Sign() int           { return int(m) }
func (s span) Sign() int             { return int(s.to - s.from) }

type head struct{ n int }

func (h *head) Len() int { return h.n }

type base[T interface {
	units
	sum[T]
}] struct {
	head
	values []T
}

func newBase[T interface {
	units
	sum[T]
}](v ...T) *base[T] {
	a := &base[T]{values: v}
	a.n = len(v)
	return a
}

func (a *base[T]) Value(i int) T { return a.values[i] }

func (a *base[T]) Sum() (s T) {
	for i := 0; i < a.Len(); i++ {
		s = s.Add(a.Value(i))
	}
	return s
}

func equal[T interface {
	units
	sum[T]
}](l, r *base[T]) bool {
	for i := 0; i < l.Len(); i++ {
		if l.Value(i) != r.Value(i) {
			return false
		}
	}
	return true
}

type meterBase = base[meters]

func local() {
	var a, b *meterBase = newBase(meters(1), 2, 3), newBase(meters(1), 2, 4)
	c := newBase(span{5, 6}, span{1, 3})
	fmt.Println(equal(a, a), equal(a, b), equal(c, c))
	fmt.Println(a.Sum(), b.Sum(), c.Sum(), a.Sum().Sign(), c.Sum().Sign())
}
