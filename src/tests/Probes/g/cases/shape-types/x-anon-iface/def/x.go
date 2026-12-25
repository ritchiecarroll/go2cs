package def

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

func (l Loc) Show(k Key) string { return fmt.Sprint(k, l.N) }

type I interface {
	M(fn func(interface{ Show(Key) string }) string) string
}
