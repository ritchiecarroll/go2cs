// Package top wraps index's generic types and names neither loser nor tree.
package top

import "P3UA/index"

type Outer[T index.Postings] struct {
	m *index.Merged[T]
	c *index.Counted[T]
}

func NewOuter[T index.Postings](p, q []T) *Outer[T] {
	return &Outer[T]{m: index.New(p), c: index.NewCounted(q)}
}

func (o *Outer[T]) Sum() uint64 { return o.m.Sum() }

func (o Outer[T]) Count() int { return o.c.Count() }

type Emb[T index.Postings] struct {
	*index.Merged[T]
	extra uint64
}

func NewEmb[T index.Postings](p []T, extra uint64) Emb[T] { return Emb[T]{Merged: index.New(p), extra: extra} }

func (e Emb[T]) Total() uint64 { return e.Sum() + e.extra }
