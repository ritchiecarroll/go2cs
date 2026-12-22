// Package mid instantiates lib's generics with types of its own and of a third package.
package mid

import (
	"ForeignValueSlice/lib"
	"fmt"
	"time"
)

type Name func() string

func (n Name) String() string { return "n:" + n() }

func Of(s string) string { return lib.Names(Name(func() string { return s })) + lib.Names(time.Second) }

func Pass[S interface{ String() string }](s S) string { return lib.Names(s) }

func Value() func(time.Duration) string { return lib.Names[time.Duration] }

var ShowDur = lib.Show[time.Duration]

var ShowLevel func(Level) string = lib.Show[Level]

var Table = map[string]func(time.Duration) string{"show": lib.Show[time.Duration], "print": lib.Printed[time.Duration]}

type Level int

func (l Level) String() string { return fmt.Sprint("L", int(l)) }

func Twice[S fmt.Stringer](s S) string { return s.String() + fmt.Sprintf(" %T", lib.Wrap(s)) }
