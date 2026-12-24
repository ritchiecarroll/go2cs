package index

import "ForwarderWitnessUsing/tree"

// Counted hands T to a generic of package tree, whose constraint is package loser's.
type Counted[T Postings] struct {
	t *tree.Tree[uint64, T]
}

func NewCounted[T Postings](p []T) *Counted[T] { return &Counted[T]{t: tree.New[uint64](p)} }

func (c *Counted[T]) Count() int { return c.t.Count() }
