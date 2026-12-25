package def

import (
	"iter"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(m map[Key]Loc) iter.Seq2[Key, Loc]
}
