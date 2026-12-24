package tree

import "ForwarderWitnessUsing/loser"

type Ranks[R loser.Ranked] struct {
	all []R
}

func NewRanks[R loser.Ranked](all []R) *Ranks[R] { return &Ranks[R]{all: all} }

func (r *Ranks[R]) Best() (best int) {
	for _, x := range r.all {
		best = max(best, x.Rank())
	}
	return best
}
