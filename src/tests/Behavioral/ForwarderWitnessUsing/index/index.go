// Package index hands its type parameter to a generic of package loser, which it names in no signature.
package index

import "ForwarderWitnessUsing/loser"

type Postings interface {
	Next() bool
	At() uint64
}

type Merged[T Postings] struct {
	p []T
	h *loser.Tree[uint64, T]
	n uint64
}

func New[T Postings](p []T) *Merged[T] { return &Merged[T]{p: p, h: loser.New[uint64](p)} }

func (m *Merged[T]) Sum() uint64 {
	m.n = m.h.Sum()
	return m.n
}

func (m Merged[T]) Err() error { return nil }
