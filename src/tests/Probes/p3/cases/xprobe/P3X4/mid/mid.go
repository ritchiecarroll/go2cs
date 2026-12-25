// Package mid hands one type parameter to both of lib's generics.
package mid

import (
	"fmt"

	"go2cs/P3X4/lib"
)

type Level int8

func (l Level) String() string { return fmt.Sprint("level", int(l)) }

func Report[S fmt.Stringer](s S) string { return lib.Size(s) + " " + lib.Name(s) }

func Levels() string { return Report(Level(3)) }
