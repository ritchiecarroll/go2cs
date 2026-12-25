// Package hub calls lib's generics from a library, with its own type parameters and with a value type of time.
package hub

import (
	"fmt"
	"time"

	"go2cs/P3X3/lib"
)

func Size[S fmt.Stringer](s S) string { return "hub " + lib.Size(s) }

func Shown[S fmt.Stringer](s S) string { return "hub " + lib.Shown(s) }

func Pair[A, B fmt.Stringer](a A, b B) string { return "hub " + lib.Pair(a, b) }

func KeySize[K lib.Keyed](a, b K) string { return "hub " + lib.KeySize(a, b) }

func Second() string {
	return lib.Size(time.Second) + " " + lib.KeySize(time.Second, time.Minute) + " " + lib.Shown(time.March) + " " + lib.Bytes(time.Duration(258))
}
