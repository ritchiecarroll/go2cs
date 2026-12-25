package def

import (
	str "strings"
	tm "time"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(*str.Builder) tm.Duration, m map[tm.Duration]*str.Reader) string
}
