package main

import (
	"fmt"

	"go2cs/probe/lib"
)

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

func main() {
	fmt.Println(lib.Show(Mode("x")), lib.Show(lib.Kind("k")), lib.Own())
}
