// Interfaces of two packages that share a method.
package mid

import (
	"fmt"

	"td11/lib"
)

type Extra interface {
	A() string
	E() int
}

type Cross interface {
	lib.One
	Extra
}

type Cross3 interface {
	lib.One
	lib.Two
	Extra
}

func CallCross[S Cross](s S) string { return s.A() + fmt.Sprint(s.B(), s.E()) + lib.CallOne(s) }
func CallCross3[S Cross3](s S) string {
	return s.A() + fmt.Sprint(s.C(), s.E()) + lib.CallA(s)
}
