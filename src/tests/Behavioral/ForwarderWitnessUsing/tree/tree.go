// Package tree declares a generic under another package's constraint.
package tree

import "ForwarderWitnessUsing/loser"

type Tree[E int | uint64, S loser.Sequence[E]] struct {
	items []S
}

func New[E int | uint64, S loser.Sequence[E]](items []S) *Tree[E, S] {
	return &Tree[E, S]{items: items}
}

// Count drains the sequences and counts what they held.
func (t *Tree[E, S]) Count() (n int) {
	for _, s := range t.items {
		for s.Next() {
			n++
		}
	}
	return n
}
