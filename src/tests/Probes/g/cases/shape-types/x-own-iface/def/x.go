package def

import (
	"fmt"
)

type Loc struct{ N int }
type Key string
type Shower interface{ Show() string }

func (l Loc) Show() string { return fmt.Sprint("loc", l.N) }

type I interface {
	M(fn func(Shower) string, m map[Shower]int) string
}
