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
	f := func() Nm {
		if n > 5 { return cS + "x" }; return "a" + "b"
	}
	if n > 2 { f = func() Nm { return "z" } }
	fmt.Printf("%T %v %T\n", f(), f(), f)
}
