package index

import "ForwarderWitnessUsing/tree"

type scored interface {
	Rank() int
	Next() bool
}

// Top hands T to a generic of package tree under a constraint of package loser, which this file does not import.
type Top[T scored] struct {
	r *tree.Ranks[T]
}

func NewTop[T scored](p []T) *Top[T] { return &Top[T]{r: tree.NewRanks(p)} }

func (t *Top[T]) Best() int { return t.r.Best() }
