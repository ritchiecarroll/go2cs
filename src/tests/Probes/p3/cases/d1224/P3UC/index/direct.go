package index

import lz "P3UC/loser"

// Direct names loser's constraint itself, under another import name.
type Direct[T lz.Ranked] struct{ all []T }

func NewDirect[T lz.Ranked](all []T) *Direct[T] { return &Direct[T]{all: all} }

func (d *Direct[T]) Worst() (worst int) {
	worst = 1 << 30
	for _, x := range d.all {
		worst = min(worst, x.Rank())
	}
	return worst
}

// Seq hands loser's own generic constraint on.
type Seq[T lz.Sequence[uint64]] struct{ t *lz.Tree[uint64, T] }

func NewSeq[T lz.Sequence[uint64]](p []T) *Seq[T] { return &Seq[T]{t: lz.New[uint64](p)} }

func (s *Seq[T]) Sum() uint64 { return s.t.Sum() }
