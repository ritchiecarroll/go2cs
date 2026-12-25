package def

import (
	. "time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(Duration) Month, m map[Month]Duration) string
}
