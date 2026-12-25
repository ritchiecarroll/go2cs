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
	f := func() string {
		return vs
	}
	if n > 2 { f = func() string { defer func() { n++ }(); return "c" + "d" } }
	fmt.Printf("%T %v %T\n", f(), f(), f)
}
