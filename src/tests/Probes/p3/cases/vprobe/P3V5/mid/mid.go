// Package mid makes the same calls as the program with its own type and with another package's.
package mid

import (
	"fmt"
	"time"

	"go2cs/P3V5/lib"
)

type Level int

func (l Level) String() string { return fmt.Sprint("L", int(l)) }

func Gather() string { return lib.Gather(Level(1)) + lib.Gather(time.Second) }
func Positions() int {
	return lib.Positions(Level(1), Level(2), Level(1)) + lib.Positions(time.Second, time.Minute)
}
func Pass[S fmt.Stringer](s S) string {
	return lib.Gather(s) + lib.Shown(s) + lib.Queued(s) + lib.Own(s)
}
