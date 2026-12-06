package dteflib

// Pair is a plain struct; Swapped is a defined type over it, which has Pair's fields and none of its methods.
type Pair struct{ A, B int }

func (p Pair) Sum() int { return p.A + p.B }

type Swapped Pair

func (s *Swapped) Swap() { s.A, s.B = s.B, s.A }
