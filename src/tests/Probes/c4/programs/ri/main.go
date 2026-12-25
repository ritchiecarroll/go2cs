package main

import "fmt"

type (
	Nm string
	Fg bool
)

const (
	cS = "c"
	cB = true
)

var (
	n, m = 3, 4
	vNm  = Nm("v")
	vFg  = Fg(true)
	vs   = "w"
)

func main() {
	f := func() Fg {
		if n > 5 { return !cB }; return vFg
	}
	if n > 2 { f = func() Fg { return false } }
	fmt.Printf("%T %v %T\n", f(), f(), f)
}
