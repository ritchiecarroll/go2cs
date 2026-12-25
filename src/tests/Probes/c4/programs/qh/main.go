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
		return vNm
	}
	fmt.Printf("%T %v\n", f(), f())
	if n > 2 { f = func() Nm { for i := range 3 { if i == 0 { return "p" } }; return vNm } }; fmt.Println(f())
}
