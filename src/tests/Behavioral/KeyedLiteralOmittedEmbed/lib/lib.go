// Package lib holds a struct with a fixed-size array that another package embeds and leaves out of a keyed literal.
package lib

type Inner struct {
	V [2]int
}

// Outer embeds Inner; a keyed literal in another package leaves it out.
type Outer struct {
	Inner
	N int
}

type hidden struct {
	W [3]int
}

// Sealed embeds an unexported struct, which another package reaches only through Sealed's methods.
type Sealed struct {
	hidden
	N int
}

func (s Sealed) Len() int { return len(s.W) }

func (s *Sealed) Set(i, v int) { s.W[i] = v }

func (s Sealed) Array() [3]int { return s.W }
