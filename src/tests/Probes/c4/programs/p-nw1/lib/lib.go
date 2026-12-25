package lib

import "unsafe"

type LA struct{ A, B uint32 }
type Tokens struct {
	Count uint32
	Arr   [1]LA
}

func (t *Tokens) All() []LA { return unsafe.Slice(&t.Arr[0], int(t.Count)) }
