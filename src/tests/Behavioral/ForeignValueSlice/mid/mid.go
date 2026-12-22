// Package mid instantiates lib's generics with types of its own and of a third package.
package mid

import (
	"ForeignValueSlice/lib"
	"time"
)

type Name func() string

func (n Name) String() string { return "n:" + n() }

func Of(s string) string { return lib.Names(Name(func() string { return s })) + lib.Names(time.Second) }

func Pass[S interface{ String() string }](s S) string { return lib.Names(s) }

func Value() func(time.Duration) string { return lib.Names[time.Duration] }
