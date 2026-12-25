// Package mid declares value types it never hands to lib, and keeps lib's generics as values.
package mid

import (
	"fmt"
	"time"

	"go2cs/P3V4/lib"
)

type G float64

func (g G) String() string { return fmt.Sprint("G", float64(g)) }

type Arr [2]int

func (a Arr) String() string { return fmt.Sprint("A", a[0], a[1]) }

type St struct {
	N    int
	Tags [2]string
}

func (s St) String() string { return fmt.Sprint("S", s.N, s.Tags[0]) }

var ShowDur = lib.Show[time.Duration]

func Shower() func(time.Duration) string { return lib.Show[time.Duration] }

func ApplyDur(f func(time.Duration) string, d time.Duration) string { return f(d) }

func AllDur() func(...time.Duration) []time.Duration { return lib.All[time.Duration] }
