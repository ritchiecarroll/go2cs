package other

import "ForeignPairStructConversion/lib"

// Part holds the struct with no name that lib.Holder holds. This package imports lib and uses lib's type for it.
type Part struct {
	In struct{ A, B int }
	N  int
}

func Sum(h lib.Holder) int { v := h.In; v.B = 5; return v.A + v.B }

type Watch struct {
	Done chan struct{}
	Set  map[string]struct{}
	N    [2]int
}
