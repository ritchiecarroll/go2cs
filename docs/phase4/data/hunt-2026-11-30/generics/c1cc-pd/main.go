package main

import (
	"fmt"

	"go2cs/probe/lib"
)

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

// a constraint declared here that embeds the library's
type Named interface {
	lib.Stringer
	Name() string
}

func (m Mode) Name() string { return "n" }

func both[T Named](t T) string { return t.Name() + lib.Show(t) }

func main() {
	fmt.Println(lib.Show(Mode("x")), lib.Show(lib.Kind("k")), lib.Own(), both(Mode("b")))
}
